package cli_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

type opsScripted struct {
	scriptedOrch
	report domain.Operations
	err    error
	asked  string
}

func (o *opsScripted) GetOperations(_ context.Context, p string) (domain.Operations, error) {
	o.asked = p
	return o.report, o.err
}

func readyReport() domain.Operations {
	return domain.Operations{
		Ready:    true,
		Services: []domain.ServiceReadiness{{Name: "store", Ready: true}, {Name: "providers", Detail: "no provider can take work"}},
		Backlog:  map[string]int{"QUEUED": 2},
		Errors:   domain.ErrorSummary{Failed: 1, Recent: []domain.RecentFailure{{TaskID: "t9", Reason: "boom"}}},
		Routing:  domain.RoutingSummary{Providers: 2, Active: 1, Unavailable: []string{"x"}},
		Cost:     domain.CostSummary{WindowHours: 24, Calls: 3, CostUSD: 0.5},
	}
}

func TestOpsCmd_PrintsTheReport(t *testing.T) {
	o := &opsScripted{report: readyReport()}
	o.report.Ingestion = &domain.BrainStatus{ProjectPath: "/p", Initialized: true, EntryCount: 4}
	out, err := execute(o, nil, "ops", "--project", "/p")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"READY", "store", "DOWN: no provider can take work", "QUEUED:2", "Failed tasks: 1", "t9  boom", "2 providers, 1 ready", "$0.5000", "Ingestion (/p)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if o.asked != "/p" {
		t.Errorf("project = %q", o.asked)
	}
}

func TestOpsCmd_JSONAndExitCode(t *testing.T) {
	o := &opsScripted{report: readyReport()}
	out, err := execute(o, nil, "ops", "--json")
	if err != nil || !strings.Contains(out, `"ready": true`) {
		t.Fatalf("%v\n%s", err, out)
	}
	o.report.Ready = false
	out, err = execute(o, nil, "ops")
	if err == nil || !strings.Contains(err.Error(), "not ready") || !strings.Contains(out, "NOT READY") {
		t.Errorf("a monitor gates on the exit code: %v\n%s", err, out)
	}
}

func TestOpsCmd_Errors(t *testing.T) {
	if _, err := execute(&opsScripted{err: errors.New("down")}, nil, "ops"); err == nil || !strings.Contains(err.Error(), "down") {
		t.Errorf("reporter error: %v", err)
	}
	if _, err := execute(&scriptedOrch{}, nil, "ops"); err == nil || !strings.Contains(err.Error(), "cannot report") {
		t.Errorf("an orchestrator without a reporter: %v", err)
	}
}
