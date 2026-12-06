package services_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

// flakyPolicy delegates to a real workspace policy but lets a test fail single operations.
type flakyPolicy struct {
	ports.WorkspacePolicy
	validate func(project, path string) error
	open     func(project string) (*os.Root, error)
}

func (f flakyPolicy) ValidateChild(project, path string) error {
	if f.validate != nil {
		return f.validate(project, path)
	}
	return f.WorkspacePolicy.ValidateChild(project, path)
}

func (f flakyPolicy) OpenProject(project string) (*os.Root, error) {
	if f.open != nil {
		return f.open(project)
	}
	return f.WorkspacePolicy.OpenProject(project)
}

func TestWorkspaceIngestReportsEachFailingStep(t *testing.T) {
	b, _, root, _ := workspaceBrain(t)
	writeFiles(t, root, map[string]string{"ok.md": "## Ok\nThis section body is long enough to be stored as knowledge."})
	real := b.WorkspacesForTest()
	emptyDir, dirAsFile := t.TempDir(), t.TempDir()
	writeFiles(t, dirAsFile, map[string]string{"ok.md/keep": "x"})
	openDir := func(dir string) func(string) (*os.Root, error) {
		return func(string) (*os.Root, error) { return os.OpenRoot(dir) }
	}
	cases := []struct {
		name   string
		policy flakyPolicy
		want   string
	}{
		{"validation refuses the file", flakyPolicy{validate: func(string, string) error { return errInjected }}, "validate workspace file"},
		{"project cannot be opened", flakyPolicy{open: func(string) (*os.Root, error) { return nil, errInjected }}, "open workspace project"},
		{"file vanished", flakyPolicy{open: openDir(emptyDir)}, "open workspace file"},
		{"file became a directory", flakyPolicy{open: openDir(dirAsFile)}, "read workspace file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.policy.WorkspacePolicy = real
			b.SetWorkspaces(tc.policy)
			_, err := b.IngestFromFile(context.Background(), root, "ok.md")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestEventReplayNeedsADurableStore(t *testing.T) {
	orch, _, _ := newFaultyOrch(t)
	if _, err := orch.ReplayTaskEvents(context.Background(), 0); err == nil {
		t.Error("replay without a durable store succeeded")
	}
	if _, err := orch.LatestTaskEventID(context.Background()); err == nil {
		t.Error("latest event ID without a durable store succeeded")
	}
}

func TestQueuedTaskOutsideTheWorkspaceFailsWithoutRunning(t *testing.T) {
	for _, statusFails := range []bool{false, true} {
		name := "status updated"
		if statusFails {
			name = "status update fails"
		}
		t.Run(name, func(t *testing.T) {
			_, root, outside := workspacePolicyOrch(t)
			repo := newFaultyRepo()
			policy := workspaceFor(t, root)
			orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
				services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
			t.Cleanup(orch.Stop)
			seedOutside := domain.Task{ID: "t", ProjectPath: outside, Instruction: "i", Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now()}
			if err := repo.memRepo.Save(context.Background(), seedOutside); err != nil {
				t.Fatal(err)
			}
			repo.set("UpdateStatus", statusFails)
			if !orch.ProcessNext() {
				t.Fatal("the queued task was not picked up")
			}
			got, _ := repo.memRepo.GetByID(context.Background(), "t")
			if !strings.Contains(got.Logs, "not started") {
				t.Errorf("logs = %q", got.Logs)
			}
			if !statusFails && got.Status != domain.StatusFailed {
				t.Errorf("status = %s, want FAILED", got.Status)
			}
		})
	}
}

func TestClaimAndPlanScanRejectProjectsOutsideTheWorkspace(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy := workspaceFor(t, root)
	repo := newFaultyRepo()
	sessions := newMemAISessionRepo()
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	orch.SetAISessionRepo(sessions)
	orch.SetAgentScanner(&stubAgentScanner{})
	t.Cleanup(orch.Stop)
	if err := sessions.SaveAISession(context.Background(), domain.AISession{ID: "s", Status: domain.SessionStatusActive}); err != nil {
		t.Fatal(err)
	}
	seedOutside := domain.Task{ID: "t", ProjectPath: outside, Instruction: "i", Status: domain.StatusQueued}
	if err := repo.memRepo.Save(context.Background(), seedOutside); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.ClaimTask(context.Background(), "t", "s"); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("claim outside the workspace: %v", err)
	}
	if _, err := orch.GetDiscoveredPlanFiles(context.Background(), outside); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("plan scan outside the workspace: %v", err)
	}
}

func TestUpdateTaskUsesTheEventWritingStore(t *testing.T) {
	repo := &eventWritingRepo{faultyRepo: newFaultyRepo()}
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil, services.WithDisableBackgroundWorkers())
	t.Cleanup(orch.Stop)
	seedTask(t, repo.faultyRepo, "t", domain.StatusDraft)
	if _, err := orch.UpdateTask("t", domain.Task{Instruction: "new"}); err != nil || repo.writes != 1 {
		t.Fatalf("update: err=%v writes=%d", err, repo.writes)
	}
	repo.err = errInjected
	if _, err := orch.UpdateTask("t", domain.Task{Instruction: "newer"}); !errors.Is(err, errInjected) {
		t.Fatalf("update with failing store: %v", err)
	}
}

type eventWritingRepo struct {
	*faultyRepo
	writes int
	err    error
}

func (r *eventWritingRepo) UpdateWithStatusEvent(ctx context.Context, task domain.Task) error {
	if r.err != nil {
		return r.err
	}
	r.writes++
	return r.memRepo.Update(ctx, task)
}

// statusWritingRepo adds the atomic status transition capability to a faulty store.
type statusWritingRepo struct {
	*faultyRepo
	changed bool
	err     error
}

func (r *statusWritingRepo) UpdateStatusIfDifferent(context.Context, string, domain.TaskStatus) (bool, error) {
	return r.changed, r.err
}

func TestCompletionStopsWhenTheStatusTransitionIsNotRecorded(t *testing.T) {
	for name, repo := range map[string]*statusWritingRepo{
		"store fails":     {faultyRepo: newFaultyRepo(), err: errInjected},
		"already settled": {faultyRepo: newFaultyRepo()},
	} {
		t.Run(name, func(t *testing.T) {
			orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil, services.WithDisableBackgroundWorkers())
			t.Cleanup(orch.Stop)
			task := domain.Task{ID: "t", Status: domain.StatusProcessing}
			if err := repo.memRepo.Save(context.Background(), task); err != nil {
				t.Fatal(err)
			}
			if orch.MarkCompleted(task, "done", "line") {
				t.Fatal("completion reported although no transition was recorded")
			}
		})
	}
}

func TestIdempotencyRetentionOption(t *testing.T) {
	for name, tc := range map[string]struct {
		retention time.Duration
		want      time.Duration
	}{
		"custom":                  {time.Hour, time.Hour},
		"non-positive is ignored": {0, services.DefaultIdempotencyRetention},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &scriptedIdemRepo{faultyRepo: newFaultyRepo()}
			orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
				services.WithDisableBackgroundWorkers(), services.WithIdempotencyRetention(tc.retention))
			t.Cleanup(orch.Stop)
			before := time.Now()
			task := domain.Task{ProjectPath: t.TempDir(), TargetFile: "a.go", Instruction: "i"}
			if _, _, err := orch.SubmitTaskWithIdempotency(task, "key-1"); err != nil {
				t.Fatal(err)
			}
			if got := repo.lastExpiry.Sub(before); got < tc.want || got > tc.want+time.Minute {
				t.Fatalf("expiry in %v, want about %v", got, tc.want)
			}
		})
	}
}

func TestPlanScanSkipsHiddenOversizedAndDeepEntriesInConfinedProjects(t *testing.T) {
	big := "# Plan big\n" + strings.Repeat("x", 300<<10)
	dir := planProject(t, map[string]string{
		"docs/PLAN-1.md":            "# Plan one\n",
		"docs/PLAN-big.md":          big,
		".hidden/PLAN-2.md":         "# Hidden\n",
		"node_modules/x/PLAN-3.md":  "# Dependency\n",
		"a/b/c/d/e/f/g/h/PLAN-4.md": "# Too deep\n",
	})
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	scan := services.ScanPlanFilesConfined(dir, nil, root)
	for _, p := range scan.Plans {
		if strings.Contains(p.Title, "Hidden") || strings.Contains(p.Title, "Dependency") || strings.Contains(p.Title, "deep") || strings.Contains(p.Title, "big") {
			t.Errorf("scanned an entry that must be skipped: %+v", p.PlanFile)
		}
	}
	if len(scan.Plans) != 1 {
		t.Errorf("found %d plans, want only PLAN-1", len(scan.Plans))
	}
	defer services.SetMaxPlanWalkEntries(2)()
	if limited := services.ScanPlanFilesConfined(dir, nil, root); len(limited.Plans) > len(scan.Plans) {
		t.Errorf("entry limit was not applied: %d plans", len(limited.Plans))
	}
	configured := &domain.PlanFilesPolicy{Plans: []string{"docs"}}
	if got := services.ScanPlanFilesConfined(dir, configured, root); len(got.Plans) != 1 {
		t.Errorf("configured folder found %d plans, want 1 (the oversized file is not a plan)", len(got.Plans))
	}
}

// workspaceFor builds a real workspace policy that admits only root.
func workspaceFor(t *testing.T, root string) ports.WorkspacePolicy {
	t.Helper()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	return policy
}

func TestConfinedPlanFolderScanSkipsTooDeepAndUnreadableDirectories(t *testing.T) {
	dir := planProject(t, map[string]string{
		"docs/PLAN-1.md":           "# Plan one\n",
		"docs/a/b/c/d/e/PLAN-2.md": "# Plan too deep\n",
		"locked/PLAN-3.md":         "# Plan locked\n",
	})
	locked := filepath.Join(dir, "locked")
	if os.Geteuid() != 0 {
		if err := os.Chmod(locked, 0); err == nil {
			t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	discoverOff := false
	got := services.ScanPlanFilesConfined(dir, &domain.PlanFilesPolicy{Plans: []string{"docs"}, Discover: &discoverOff}, root)
	if len(got.Plans) != 1 || got.Plans[0].Title != "Plan one" {
		t.Errorf("configured folder scan = %+v, want only the shallow plan", got.Plans)
	}
	if all := services.ScanPlanFilesConfined(dir, nil, root); len(all.Plans) == 0 {
		t.Error("whole-project scan found nothing")
	}
}
