package services

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type stubAutoBrain struct {
	ports.BrainService
	mu          sync.Mutex
	initialized bool
	initCalls   int
	sections    []domain.ContextSection
	ctxErr      error
	ingested    int
}

func (b *stubAutoBrain) IngestKnowledge(_ context.Context, _ domain.ProjectKnowledge) (domain.ProjectKnowledge, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ingested++
	return domain.ProjectKnowledge{ID: "k1"}, nil
}

func (b *stubAutoBrain) IngestFromFile(_ context.Context, projectPath, filePath string) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ingested++
	return 1, nil
}
func (b *stubAutoBrain) GetContext(_ context.Context, q domain.ContextQuery) (domain.ContextResponse, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ctxErr != nil {
		return domain.ContextResponse{}, b.ctxErr
	}
	return domain.ContextResponse{ProjectPath: q.ProjectPath, Sections: b.sections}, nil
}
func (b *stubAutoBrain) GetFocusedContext(ctx context.Context, q domain.ContextQuery) (domain.ContextResponse, error) {
	return b.GetContext(ctx, q)
}
func (b *stubAutoBrain) SearchKnowledge(context.Context, string, string, int) ([]domain.ContextSection, error) {
	return nil, nil
}
func (b *stubAutoBrain) GetStatus(_ context.Context, projectPath string) (domain.BrainStatus, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return domain.BrainStatus{ProjectPath: projectPath, Initialized: b.initialized}, nil
}
func (b *stubAutoBrain) InitProject(_ context.Context, projectPath, _ string) (domain.BrainStatus, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.initialized = true
	b.initCalls++
	return domain.BrainStatus{ProjectPath: projectPath, Initialized: true}, nil
}
func (b *stubAutoBrain) ListKnowledge(context.Context, string, string) ([]domain.ProjectKnowledge, error) {
	return nil, nil
}
func (b *stubAutoBrain) DeleteKnowledge(context.Context, string) error { return nil }
func (b *stubAutoBrain) GetFileMap(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (b *stubAutoBrain) IngestSection(_ context.Context, _ domain.ProjectKnowledge) (domain.ProjectKnowledge, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ingested++
	return domain.ProjectKnowledge{ID: "k1"}, nil
}
func (b *stubAutoBrain) GetOnboardingContext(context.Context, string, int) (string, error) {
	return "", nil
}

type stubFailRepo struct {
	ports.TaskRepository
	getPendingErr   error
	getPendingTasks []domain.Task
	updateIfCurrOK  bool
	updateIfCurrErr error
	saveErr         error
	backlogErr      error
	backlogTasks    []domain.Task
	getByIDErr      error
}

func (r *stubFailRepo) GetPending(ctx context.Context) ([]domain.Task, error) {
	if r.getPendingErr != nil {
		return nil, r.getPendingErr
	}
	if r.getPendingTasks != nil {
		return r.getPendingTasks, nil
	}
	return r.TaskRepository.GetPending(ctx)
}
func (r *stubFailRepo) UpdateStatusIfCurrent(ctx context.Context, id string, expected, next domain.TaskStatus) (bool, error) {
	if r.updateIfCurrErr != nil || !r.updateIfCurrOK {
		return r.updateIfCurrOK, r.updateIfCurrErr
	}
	return r.TaskRepository.UpdateStatusIfCurrent(ctx, id, expected, next)
}
func (r *stubFailRepo) Save(ctx context.Context, t domain.Task) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.TaskRepository.Save(ctx, t)
}
func (r *stubFailRepo) GetByProjectPathAndStatus(ctx context.Context, projectPath string, statuses ...domain.TaskStatus) ([]domain.Task, error) {
	if r.backlogErr != nil {
		return nil, r.backlogErr
	}
	if r.backlogTasks != nil {
		return r.backlogTasks, nil
	}
	return r.TaskRepository.GetByProjectPathAndStatus(ctx, projectPath, statuses...)
}
func (r *stubFailRepo) GetByID(ctx context.Context, id string) (domain.Task, error) {
	if r.getByIDErr != nil {
		return domain.Task{}, r.getByIDErr
	}
	return r.TaskRepository.GetByID(ctx, id)
}

type autoTestLLM struct {
	mu      sync.Mutex
	replies []string
	idx     int
	err     error
}

func (l *autoTestLLM) Ping(context.Context) bool { return true }
func (l *autoTestLLM) ProviderName() string      { return "AutoMock" }
func (l *autoTestLLM) ActiveModel() string       { return "claude-opus-5-5" }
func (l *autoTestLLM) BaseURL() string           { return "http://mock" }
func (l *autoTestLLM) GetAvailableModels(context.Context) ([]string, error) {
	return []string{"claude-opus-5-5"}, nil
}
func (l *autoTestLLM) ContextLimit(context.Context) int { return 100000 }
func (l *autoTestLLM) GenerateCode(ctx context.Context, p string) (string, error) {
	return l.Chat(ctx, []domain.Message{{Role: domain.RoleUser, Content: p}})
}
func (l *autoTestLLM) Chat(context.Context, []domain.Message) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return "", l.err
	}
	if l.idx >= len(l.replies) {
		return "```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"done\"}\n```", nil
	}
	r := l.replies[l.idx]
	l.idx++
	return r, nil
}

type autoTestWriter struct{ files map[string]string }

func (w *autoTestWriter) WriteCodeToFile(_, target, code string) error {
	w.files[target] = code
	return nil
}
func (w *autoTestWriter) ReadContextFiles(_ string, files []string) (string, error) {
	return w.files[files[0]], nil
}

type autoTestRunner struct {
	mu   sync.Mutex
	errs []error
	outs []string
	idx  int
}

func (r *autoTestRunner) Run(context.Context, string, string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := r.idx
	r.idx++
	out := "ok"
	if i < len(r.outs) {
		out = r.outs[i]
	}
	if i < len(r.errs) {
		return out, r.errs[i]
	}
	return out, nil
}

func waitAutoRun(t *testing.T, orch *OrchestratorService, id string) domain.AutoModeRun {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		run, err := orch.GetAutoModeRun(id)
		if err == nil && run.Phase.IsTerminal() {
			return run
		}
		time.Sleep(15 * time.Millisecond)
	}
	run, _ := orch.GetAutoModeRun(id)
	t.Fatalf("auto run %s did not settle (phase=%s)", id, run.Phase)
	return run
}

func TestAutoMode_GoalDecomposeExecuteVerifyRepairAndLearn(t *testing.T) {
	origPoll := autoPollInterval
	autoPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { autoPollInterval = origPoll })

	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "auto.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	llm := &autoTestLLM{
		replies: []string{
			// 1. Goal decomposition JSON
			"```json\n[{\"instruction\":\"create a.go\",\"targetFile\":\"a.go\",\"role\":\"coder\",\"dependsOn\":[]},{\"instruction\":\"create b.go\",\"targetFile\":\"b.go\",\"role\":\"tester\",\"dependsOn\":[0]}]\n```",
			// 2. Task 1 agent finish
			"```nexus-tool\n{\"tool\":\"write_file\",\"path\":\"a.go\",\"content\":\"package a\"}\n```\n```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"wrote a\"}\n```",
			// 3. Task 2 agent finish
			"```nexus-tool\n{\"tool\":\"write_file\",\"path\":\"b.go\",\"content\":\"package b\"}\n```\n```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"wrote b\"}\n```",
			// 4. Repair task finish
			"```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"repaired\"}\n```",
		},
	}
	runner := &autoTestRunner{
		// Task 1 finish verify (ok), Task 2 finish verify (ok), Final verify #1 (FAIL -> triggers repair),
		// Repair task finish verify (ok), Final verify #2 (ok)
		errs: []error{nil, nil, errors.New("exit 1"), nil, nil},
		outs: []string{"ok", "ok", "\x1b[31mFAIL\x1b[0m", "ok", "ok"},
	}
	orch := NewOrchestrator(NewDiscoveryService(llm), repo, &autoTestWriter{files: map[string]string{}}, nil, WithCommandRunner(runner))
	t.Cleanup(orch.Stop)

	proj := t.TempDir()
	run, err := orch.StartAutoMode(context.Background(), domain.AutoModeRequest{
		ProjectPath:       proj,
		Goal:              "build feature",
		VerifyCommand:     "go test ./...",
		MaxTasks:          5,
		MaxRepairAttempts: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	settled := waitAutoRun(t, orch, run.ID)
	if settled.Phase != domain.AutoPhaseCompleted {
		t.Fatalf("expected completed, got %s (err=%s, summary=%s)", settled.Phase, settled.Error, settled.Summary)
	}
	if settled.ProviderName != "AutoMock" || settled.ModelID != "claude-opus-5-5" {
		t.Fatalf("expected provider/model populated, got provider=%q model=%q", settled.ProviderName, settled.ModelID)
	}
	if len(settled.TaskIDs) != 3 || settled.RepairAttempts != 1 {
		t.Fatalf("expected 3 tasks (2 planned + 1 repair) and 1 repair attempt, got %+v", settled)
	}
	list := orch.ListAutoModeRuns(proj)
	if len(list) != 1 || list[0].ID != run.ID {
		t.Fatalf("ListAutoModeRuns = %+v", list)
	}
	if len(orch.ListAutoModeRuns("/other")) != 0 {
		t.Fatalf("expected 0 runs for /other")
	}
}

func TestAutoMode_BacklogValidationAndStop(t *testing.T) {
	origPoll := autoPollInterval
	autoPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { autoPollInterval = origPoll })

	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "auto2.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	orch := NewOrchestrator(NewDiscoveryService(&autoTestLLM{}), repo, &autoTestWriter{files: map[string]string{}}, nil)
	t.Cleanup(orch.Stop)

	if _, err := orch.StartAutoMode(context.Background(), domain.AutoModeRequest{}); err == nil {
		t.Fatal("expected error for empty projectPath")
	}
	if _, err := orch.GetAutoModeRun("missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := orch.StopAutoMode("missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on StopAutoMode, got %v", err)
	}

	// Empty backlog completes cleanly with informative summary.
	proj := t.TempDir()
	run, err := orch.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: proj, MaxTasks: 99})
	if err != nil {
		t.Fatal(err)
	}
	settled := waitAutoRun(t, orch, run.ID)
	if settled.Phase != domain.AutoPhaseCompleted || !strings.Contains(settled.Summary, "No backlog tasks") {
		t.Fatalf("unexpected empty-backlog run: %+v", settled)
	}

	// Backlog promotion mode
	_, err = orch.CreateDraft(domain.Task{ProjectPath: proj, TargetFile: "x.go", Instruction: "from backlog"})
	if err != nil {
		t.Fatal(err)
	}
	run2, err := orch.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: proj})
	if err != nil {
		t.Fatal(err)
	}
	settled2 := waitAutoRun(t, orch, run2.ID)
	if settled2.Phase != domain.AutoPhaseCompleted || len(settled2.TaskIDs) != 1 {
		t.Fatalf("unexpected backlog run: %+v", settled2)
	}

	// Verify parsePlannedSteps edge cases
	if steps := parsePlannedSteps("not json", 5); len(steps) != 0 {
		t.Fatalf("expected nil on bad json, got %+v", steps)
	}
	if steps := parsePlannedSteps(`[{"instruction":""},{"instruction":"a"},{"instruction":"b"}]`, 1); len(steps) != 1 || steps[0].Instruction != "a" {
		t.Fatalf("expected capped single step, got %+v", steps)
	}
}

type cancelLLM struct {
	autoTestLLM
	cancel context.CancelFunc
}

func (c *cancelLLM) Chat(context.Context, []domain.Message) (string, error) {
	c.cancel()
	return "", context.Canceled
}

type cancelCmdRunner struct {
	cancel context.CancelFunc
}

func (c *cancelCmdRunner) Run(context.Context, string, string) (string, error) {
	c.cancel()
	return "fail", errors.New("cancelled")
}
