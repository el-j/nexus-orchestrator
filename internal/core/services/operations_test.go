package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type opsTasks struct {
	tasks []domain.Task
	err   error
}

func (o opsTasks) GetAllTasks() ([]domain.Task, error) { return o.tasks, o.err }

type opsProviders struct {
	list []ports.ProviderInfo
	err  error
}

func (o opsProviders) GetProviders() ([]ports.ProviderInfo, error) { return o.list, o.err }

type opsUsage struct {
	sums  []domain.UsageSummary
	err   error
	since time.Time
}

func (o *opsUsage) GetUsage(_ context.Context, since time.Time) ([]domain.UsageSummary, error) {
	o.since = since
	return o.sums, o.err
}
func (o *opsUsage) GetUsageForProject(context.Context, time.Time, string) ([]domain.UsageSummary, error) {
	return nil, nil
}

type opsBrain struct {
	ports.BrainService
	err error
}

func (o opsBrain) GetStatus(_ context.Context, p string) (domain.BrainStatus, error) {
	return domain.BrainStatus{ProjectPath: p, Initialized: true, EntryCount: 3}, o.err
}

var opsNow = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func newOps(t opsTasks, p opsProviders, u *opsUsage, b ports.BrainService) *OperationsService {
	s := NewOperationsService(t, p, u, b)
	s.now = func() time.Time { return opsNow }
	return s
}

// guarantee: OB1
func TestOperations_ReportsBacklogErrorsRoutingAndCostWithoutSecrets(t *testing.T) {
	tasks := opsTasks{tasks: []domain.Task{
		{ID: "q1", Status: domain.StatusQueued},
		{ID: "q2", Status: domain.StatusQueued},
		{ID: "p1", Status: domain.StatusProcessing},
		{ID: "f-old", Status: domain.StatusFailed, ProjectPath: "/p", UpdatedAt: opsNow.Add(-2 * time.Hour), Logs: "start\nprovider said: Authorization: Bearer sk-live-ABCDEF1234567890 rejected"},
		{ID: "f-new", Status: domain.StatusFailed, UpdatedAt: opsNow.Add(-time.Minute), Logs: "boom\n" + strings.Repeat("x", 400)},
	}}
	provs := opsProviders{list: []ports.ProviderInfo{
		{Name: "a", Active: true},
		{Name: "b", Active: true, RateLimited: true},
		{Name: "c", Active: false, Error: "down"},
	}}
	usage := &opsUsage{sums: []domain.UsageSummary{{Calls: 2, InputTokens: 10, OutputTokens: 5, CostUSD: 0.5}, {Calls: 1, InputTokens: 1, OutputTokens: 1, CostUSD: 0.25}}}

	got, err := newOps(tasks, provs, usage, opsBrain{}).GetOperations(context.Background(), "/p")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Ready || got.GeneratedAt != opsNow {
		t.Errorf("ready/time: %+v", got)
	}
	if got.Backlog["QUEUED"] != 2 || got.Backlog["PROCESSING"] != 1 || got.Backlog["FAILED"] != 2 {
		t.Errorf("backlog = %v", got.Backlog)
	}
	if got.Errors.Failed != 2 || len(got.Errors.Recent) != 2 || got.Errors.Recent[0].TaskID != "f-new" {
		t.Errorf("errors = %+v", got.Errors)
	}
	if r := got.Errors.Recent[0].Reason; len(r) > 200 {
		t.Errorf("reason not truncated: %d", len(r))
	}
	if r := got.Errors.Recent[1].Reason; strings.Contains(r, "sk-live") {
		t.Errorf("secret in report: %q", r)
	}
	if got.Routing.Providers != 3 || got.Routing.Active != 1 || got.Routing.RateLimited != 1 || len(got.Routing.Unavailable) != 2 {
		t.Errorf("routing = %+v", got.Routing)
	}
	if got.Cost.Calls != 3 || got.Cost.InputTokens != 11 || got.Cost.CostUSD != 0.75 || got.Cost.WindowHours != 24 {
		t.Errorf("cost = %+v", got.Cost)
	}
	if !usage.since.Equal(opsNow.Add(-24 * time.Hour)) {
		t.Errorf("window starts %v", usage.since)
	}
	if got.Ingestion == nil || got.Ingestion.EntryCount != 3 {
		t.Errorf("ingestion = %+v", got.Ingestion)
	}
}

func TestOperations_ReadinessNamesWhatIsWrong(t *testing.T) {
	ok := opsTasks{}
	cases := []struct {
		name   string
		tasks  opsTasks
		provs  opsProviders
		usage  *opsUsage
		brain  ports.BrainService
		want   string
		ingest bool
	}{
		{"store down", opsTasks{err: errors.New("db locked")}, opsProviders{}, &opsUsage{}, nil, "store", false},
		{"no provider", ok, opsProviders{}, &opsUsage{}, nil, "providers", false},
		{"providers unreadable", ok, opsProviders{err: errors.New("x")}, &opsUsage{}, nil, "providers", false},
		{"ledger down", ok, opsProviders{list: []ports.ProviderInfo{{Name: "a", Active: true}}}, &opsUsage{err: errors.New("x")}, nil, "ledger", false},
		{"brain unreadable", ok, opsProviders{list: []ports.ProviderInfo{{Name: "a", Active: true}}}, &opsUsage{}, opsBrain{err: errors.New("x")}, "brain", true},
	}
	for _, c := range cases {
		path := ""
		if c.ingest {
			path = "/p"
		}
		got, err := newOps(c.tasks, c.provs, c.usage, c.brain).GetOperations(context.Background(), path)
		if err != nil {
			t.Fatalf("%s: a failing part is reported, not returned: %v", c.name, err)
		}
		if got.Ready {
			t.Errorf("%s: must not be ready", c.name)
		}
		var found bool
		for _, s := range got.Services {
			if s.Name == c.want && !s.Ready && s.Detail != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no unready %q with a detail in %+v", c.name, c.want, got.Services)
		}
	}
}

func TestOperations_NilPartsAreSkipped(t *testing.T) {
	s := NewOperationsService(opsTasks{}, opsProviders{list: []ports.ProviderInfo{{Name: "a", Active: true}}}, nil, nil)
	got, err := s.GetOperations(context.Background(), "/p")
	if err != nil || !got.Ready || got.Ingestion != nil {
		t.Errorf("got %+v, %v", got, err)
	}
	if got.Backlog == nil || got.Routing.Unavailable == nil || got.Errors.Recent == nil {
		t.Error("collections must encode as empty, not null")
	}
}

func TestOperations_ListsOnlyTheNewestFailures(t *testing.T) {
	var tasks []domain.Task
	for i := 0; i < domain.RecentFailureLimit+3; i++ {
		tasks = append(tasks, domain.Task{ID: string(rune('a' + i)), Status: domain.StatusFailed, UpdatedAt: opsNow.Add(time.Duration(i) * time.Minute), Logs: "x"})
	}
	got, err := newOps(opsTasks{tasks: tasks}, opsProviders{list: []ports.ProviderInfo{{Name: "a", Active: true}}}, &opsUsage{}, nil).GetOperations(context.Background(), "")
	if err != nil || got.Errors.Failed != len(tasks) || len(got.Errors.Recent) != domain.RecentFailureLimit {
		t.Fatalf("%+v %v", got.Errors, err)
	}
	if got.Errors.Recent[0].TaskID != string(rune('a'+len(tasks)-1)) {
		t.Errorf("newest first: %q", got.Errors.Recent[0].TaskID)
	}
}
