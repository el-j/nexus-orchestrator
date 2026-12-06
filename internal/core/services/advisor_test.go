package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

type namedMockLLM struct {
	autoTestLLM
	name  string
	model string
}

func (n *namedMockLLM) ProviderName() string { return n.name }
func (n *namedMockLLM) ActiveModel() string  { return n.model }
func (n *namedMockLLM) GetAvailableModels(context.Context) ([]string, error) {
	return []string{n.model}, nil
}

func initTempGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.email", "test@nexus.local"},
		{"config", "user.name", "Nexus Test"},
	} {
		if out, err := runGit(context.Background(), dir, args...); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runGit(context.Background(), dir, "add", "."); err != nil {
		t.Fatalf("git add: %v (%s)", err, out)
	}
	if out, err := runGit(context.Background(), dir, "commit", "-q", "-m", "init"); err != nil {
		t.Fatalf("git commit: %v (%s)", err, out)
	}
	return dir
}

func TestAdvisor_ScoutMicroForkAdvisorAndWorktreeAudit(t *testing.T) {
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "adv.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	// 1. Cheap tier + keyword extraction + repo scout (both cheap LLM and deterministic fallback).
	if isCheapTier(nil) {
		t.Fatal("nil client must not be cheap tier")
	}
	haiku := &namedMockLLM{name: "vscode-copilot-claude-haiku-5.5", model: "claude-haiku-5.5"}
	opus := &namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5"}
	if !isCheapTier(haiku) || isCheapTier(opus) {
		t.Fatalf("isCheapTier mismatch: haiku=%v opus=%v", isCheapTier(haiku), isCheapTier(opus))
	}
	if kws := extractScoutKeywords("fix my a1 alpha_service alpha_service beta_handler gamma_extra"); len(kws) != 2 {
		t.Fatalf("expected 2 keywords, got %v", kws)
	}

	proj := t.TempDir()
	// Create >8 matching lines so the hit cap (8) in runRepoScout is exercised.
	var sb strings.Builder
	for i := 0; i < 12; i++ {
		sb.WriteString("// alpha_service line\n")
	}
	_ = os.WriteFile(filepath.Join(proj, "svc.go"), []byte(sb.String()), 0o600)

	// Scout with cheap Haiku LLM
	haiku.replies = []string{"Relevant: svc.go (alpha_service)"}
	orchScout := NewOrchestrator(NewDiscoveryService(haiku, opus), repo, fs_writer.New(), nil)
	t.Cleanup(orchScout.Stop)
	brief := orchScout.runRepoScout(context.Background(), domain.Task{ProjectPath: proj, Instruction: "update alpha_service"})
	if !strings.Contains(brief, "svc.go") {
		t.Fatalf("expected haiku scout brief, got %q", brief)
	}

	// Scout fallback to deterministic when cheap LLM fails, and when only frontier is present
	haiku.err = errors.New("haiku down")
	if det := orchScout.runRepoScout(context.Background(), domain.Task{ProjectPath: proj, Instruction: "update alpha_service"}); !strings.Contains(det, "svc.go") {
		t.Fatalf("expected deterministic scout fallback, got %q", det)
	}
	haiku.err = nil

	orchFrontierOnly := NewOrchestrator(NewDiscoveryService(opus), repo, fs_writer.New(), nil)
	t.Cleanup(orchFrontierOnly.Stop)
	if det := orchFrontierOnly.runRepoScout(context.Background(), domain.Task{ProjectPath: proj, Instruction: "update alpha_service"}); !strings.Contains(det, "svc.go") {
		t.Fatalf("expected deterministic scout without cheap tier, got %q", det)
	}

	// Scout skips when targetFile is set or dir is empty/missing
	if got := orchScout.runRepoScout(context.Background(), domain.Task{ProjectPath: proj, TargetFile: "svc.go"}); got != "" {
		t.Fatalf("expected empty scout when TargetFile is set, got %q", got)
	}
	if got := orchScout.runRepoScout(context.Background(), domain.Task{ProjectPath: filepath.Join(proj, "missing")}); got != "" {
		t.Fatalf("expected empty scout on missing dir, got %q", got)
	}

	// 2. consultAdvisor: no provider, error, and success
	orchNone := NewOrchestrator(NewDiscoveryService(), repo, fs_writer.New(), nil)
	t.Cleanup(orchNone.Stop)
	if got := orchNone.consultAdvisor(context.Background(), domain.Task{ProjectPath: proj}, "err", nil, nil); got != "" {
		t.Fatalf("expected empty advice without providers, got %q", got)
	}
	opus.err = errors.New("opus down")
	if got := orchFrontierOnly.consultAdvisor(context.Background(), domain.Task{ProjectPath: proj}, "err", []string{"svc.go"}, []string{"attempt 1"}); got != "" {
		t.Fatalf("expected empty advice on chat error, got %q", got)
	}
	opus.err = nil
	opus.idx = 0
	opus.replies = []string{"Check nil pointer in svc.go"}
	if got := orchFrontierOnly.consultAdvisor(context.Background(), domain.Task{ProjectPath: proj}, "err", []string{"svc.go"}, []string{"attempt 1", "attempt 2"}); !strings.Contains(got, "nil pointer") {
		t.Fatalf("expected advisor guidance, got %q", got)
	}

	// 3. runInThrowawayWorktree: non-git dir fails; unborn-HEAD repo fails worktree add; committed repo succeeds & cleans up.
	if err := runInThrowawayWorktree(context.Background(), proj, func(string) error { return nil }); err == nil {
		t.Fatal("expected error for non-git directory")
	}
	emptyGit := t.TempDir()
	_, _ = runGit(context.Background(), emptyGit, "init", "-q")
	if err := runInThrowawayWorktree(context.Background(), emptyGit, func(string) error { return nil }); err == nil {
		t.Fatal("expected worktree add error for repo without HEAD commit")
	}
	gitDir := initTempGitRepo(t)
	var seenWT string
	if err := runInThrowawayWorktree(context.Background(), gitDir, func(wt string) error {
		seenWT = wt
		if _, err := os.Stat(filepath.Join(wt, "main.go")); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("runInThrowawayWorktree failed: %v", err)
	}
	if _, err := os.Stat(seenWT); !os.IsNotExist(err) {
		t.Fatalf("expected throwaway worktree %s to be cleaned up", seenWT)
	}

	// 4. auditProjectDiff & reviewDiffWithAdvisor
	if _, ok := orchScout.auditProjectDiff(context.Background(), proj, nil); ok {
		t.Fatal("expected hasDiff=false for non-git dir")
	}
	if _, ok := orchScout.auditProjectDiff(context.Background(), gitDir, nil); ok {
		t.Fatal("expected hasDiff=false for clean git dir")
	}
	// Modify main.go so git diff is non-empty
	_ = os.WriteFile(filepath.Join(gitDir, "main.go"), []byte("package main\nfunc hi() {}\n"), 0o600)
	haiku.idx = 0
	haiku.replies = []string{"Added hi() helper in main.go"}
	stAudit := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "a1"}}
	summary, hasDiff := orchScout.auditProjectDiff(context.Background(), gitDir, stAudit)
	if !hasDiff || !strings.Contains(summary, "hi()") || stAudit.snapshot().ActiveRole != "auditor" {
		t.Fatalf("unexpected audit result: hasDiff=%v summary=%q role=%q", hasDiff, summary, stAudit.snapshot().ActiveRole)
	}
	// Auditor error falls back to raw diff; frontier-only falls back to raw diff
	haiku.err = errors.New("audit down")
	if raw, ok := orchScout.auditProjectDiff(context.Background(), gitDir, nil); !ok || !strings.Contains(raw, "main.go") {
		t.Fatalf("expected raw diff fallback on auditor error, got ok=%v raw=%q", ok, raw)
	}
	haiku.err = nil
	if raw, ok := orchFrontierOnly.auditProjectDiff(context.Background(), gitDir, nil); !ok || !strings.Contains(raw, "main.go") {
		t.Fatalf("expected raw diff fallback without cheap auditor, got ok=%v raw=%q", ok, raw)
	}

	// reviewDiffWithAdvisor: no provider, error, APPROVE, REVISE
	if rev := orchNone.reviewDiffWithAdvisor(context.Background(), nil, domain.AutoModeRequest{ProjectPath: gitDir}, summary); rev != "" {
		t.Fatalf("expected empty revise without provider, got %q", rev)
	}
	opus.err = errors.New("reviewer down")
	if rev := orchFrontierOnly.reviewDiffWithAdvisor(context.Background(), stAudit, domain.AutoModeRequest{ProjectPath: gitDir}, summary); rev != "" {
		t.Fatalf("expected empty revise on error, got %q", rev)
	}
	opus.err = nil
	opus.idx = 0
	opus.replies = []string{"APPROVE", "REVISE: add unit test for hi()"}
	if rev := orchFrontierOnly.reviewDiffWithAdvisor(context.Background(), stAudit, domain.AutoModeRequest{ProjectPath: gitDir}, summary); rev != "" {
		t.Fatalf("expected empty revise on APPROVE, got %q", rev)
	}
	if rev := orchFrontierOnly.reviewDiffWithAdvisor(context.Background(), stAudit, domain.AutoModeRequest{ProjectPath: gitDir}, summary); !strings.Contains(rev, "add unit test") {
		t.Fatalf("expected REVISE note, got %q", rev)
	}
}

func TestAgentLoop_MicroForkEscalationAndStop_AndAutoReviewSignOff(t *testing.T) {
	origPoll := autoPollInterval
	autoPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { autoPollInterval = origPoll })

	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "fork.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	// 1. Agent loop triggers 1st fail (retry), 2nd identical fail (Opus advisor consulted), 3rd identical fail (forkStop!).
	sonnet := &namedMockLLM{
		name:  "vscode-copilot-claude-sonnet-5.5",
		model: "claude-sonnet-5.5",
		autoTestLLM: autoTestLLM{replies: []string{
			"```nexus-tool\n{\"tool\":\"verify\"}\n```",
			"```nexus-tool\n{\"tool\":\"verify\"}\n```",
			"```nexus-tool\n{\"tool\":\"verify\"}\n```",
		}},
	}
	opus := &namedMockLLM{
		name:        "vscode-copilot-claude-opus-5.5",
		model:       "claude-opus-5.5",
		autoTestLLM: autoTestLLM{replies: []string{"Root cause: missing import"}},
	}
	alwaysFail := &autoTestRunner{
		errs: []error{errors.New("exit 1"), errors.New("exit 1"), errors.New("exit 1")},
		outs: []string{"main.go:10: undefined: Foo", "main.go:12: undefined: Foo", "main.go:14: undefined: Foo"},
	}
	orch := NewOrchestrator(NewDiscoveryService(sonnet, opus), repo, fs_writer.New(), nil, WithCommandRunner(alwaysFail))
	t.Cleanup(orch.Stop)

	proj := t.TempDir()
	_ = os.WriteFile(filepath.Join(proj, "main.go"), []byte("package main\n"), 0o600)
	id, err := orch.SubmitTask(domain.Task{
		ProjectPath:         proj,
		Instruction:         "fix Foo",
		Agentic:             true,
		MaxAgentTurns:       6,
		VerificationCommand: "go test ./...",
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	var settled domain.Task
	for time.Now().Before(deadline) {
		settled, _ = orch.GetTask(id)
		if settled.Status == domain.StatusFailed || settled.Status == domain.StatusCompleted {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if settled.Status != domain.StatusFailed || !strings.Contains(settled.Logs, "same verification error repeated after advisor intervention") {
		t.Fatalf("expected forkStop failure after advisor intervention, got status=%s logs=%q", settled.Status, settled.Logs)
	}

	// 2. autoReviewAndSignOff: REVISE triggers repair task, exhausted budget returns error, submit error, ctx cancel.
	gitDir := initTempGitRepo(t)
	_ = os.WriteFile(filepath.Join(gitDir, "main.go"), []byte("package main\n// changed\n"), 0o600)
	opusRevise := &namedMockLLM{
		name:        "vscode-copilot-claude-opus-5.5",
		model:       "claude-opus-5.5",
		autoTestLLM: autoTestLLM{replies: []string{"REVISE: fix edge case", "REVISE: still broken"}},
	}
	sonnetFix := &namedMockLLM{
		name:        "vscode-copilot-claude-sonnet-5.5",
		model:       "claude-sonnet-5.5",
		autoTestLLM: autoTestLLM{replies: []string{"```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"applied review\"}\n```"}},
	}
	orchRev := NewOrchestrator(NewDiscoveryService(sonnetFix, opusRevise), repo, fs_writer.New(), nil)
	t.Cleanup(orchRev.Stop)

	stRev := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "rev1", Phase: domain.AutoPhaseVerifying}}
	// APPROVE path returns empty string without spawning repair
	opusApprove := &namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5", autoTestLLM: autoTestLLM{replies: []string{"APPROVE"}}}
	orchApp := NewOrchestrator(NewDiscoveryService(opusApprove), repo, fs_writer.New(), nil)
	t.Cleanup(orchApp.Stop)
	if msg := orchApp.autoReviewAndSignOff(context.Background(), stRev, domain.AutoModeRequest{ProjectPath: gitDir, Goal: "ship", MaxRepairAttempts: 1}, ""); msg != "" {
		t.Fatalf("expected empty string on APPROVE, got %q", msg)
	}
	if msg := orchRev.autoReviewAndSignOff(context.Background(), stRev, domain.AutoModeRequest{ProjectPath: gitDir, Goal: "ship", MaxRepairAttempts: 1}, ""); msg != "" {
		t.Fatalf("expected clean review-fix cycle, got %q", msg)
	}
	// Repair budget exhausted -> returns error string
	if msg := orchRev.autoReviewAndSignOff(context.Background(), stRev, domain.AutoModeRequest{ProjectPath: gitDir, Goal: "ship", MaxRepairAttempts: 1}, ""); !strings.Contains(msg, "final review requested revision") {
		t.Fatalf("expected budget exhausted review error, got %q", msg)
	}
	// Submit error during review-fix
	failRepo := &stubFailRepo{TaskRepository: repo, saveErr: errors.New("save boom")}
	opusRevise2 := &namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5", autoTestLLM: autoTestLLM{replies: []string{"REVISE: fix it"}}}
	orchRevFail := NewOrchestrator(NewDiscoveryService(opusRevise2), failRepo, fs_writer.New(), nil)
	t.Cleanup(orchRevFail.Stop)
	stRev2 := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "rev2"}}
	if msg := orchRevFail.autoReviewAndSignOff(context.Background(), stRev2, domain.AutoModeRequest{ProjectPath: gitDir, MaxRepairAttempts: 2}, ""); !strings.Contains(msg, "submit review-fix task") {
		t.Fatalf("expected submit review-fix error, got %q", msg)
	}
	// Context cancelled during review-fix wait + runAutoMode ctx cancel after review
	ctxCanc, cancelFn := context.WithCancel(context.Background())
	opusCancel := &cancelOnSecondChat{namedMockLLM: namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5"}, cancel: cancelFn}
	orchRevCancel := NewOrchestrator(NewDiscoveryService(opusCancel), repo, fs_writer.New(), nil)
	t.Cleanup(orchRevCancel.Stop)
	stRev3 := &autoRunState{ctx: ctxCanc, cancel: cancelFn, run: domain.AutoModeRun{ID: "rev3"}}
	if msg := orchRevCancel.autoReviewAndSignOff(ctxCanc, stRev3, domain.AutoModeRequest{ProjectPath: gitDir, MaxRepairAttempts: 2}, ""); msg != "stopped" {
		t.Fatalf("expected stopped on review cancel, got %q", msg)
	}
	// runAutoMode cancels right after autoReviewAndSignOff
	ctxRunCanc, cancelRun := context.WithCancel(context.Background())
	orchRunCancel := NewOrchestrator(NewDiscoveryService(&cancelReviewLLM{
		namedMockLLM: namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5"},
		cancel:       cancelRun,
	}), repo, fs_writer.New(), nil)
	t.Cleanup(orchRunCancel.Stop)
	_, _ = orchRunCancel.CreateDraft(domain.Task{ProjectPath: gitDir, TargetFile: "main.go", Instruction: "touch"})
	stRC := &autoRunState{ctx: ctxRunCanc, cancel: cancelRun, run: domain.AutoModeRun{ID: "rc1", Phase: domain.AutoPhaseSyncing}}
	orchRunCancel.runAutoMode(stRC, domain.AutoModeRequest{ProjectPath: gitDir, MaxTasks: 1, MaxRepairAttempts: 1})
	if stRC.snapshot().Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped after review cancel in runAutoMode, got %s", stRC.snapshot().Phase)
	}
}

type cancelOnSecondChat struct {
	namedMockLLM
	cancel context.CancelFunc
}

func (c *cancelOnSecondChat) Chat(context.Context, []domain.Message) (string, error) {
	c.cancel()
	return "REVISE: fix", nil
}

type cancelReviewLLM struct {
	namedMockLLM
	cancel context.CancelFunc
}

func (c *cancelReviewLLM) Chat(context.Context, []domain.Message) (string, error) {
	c.cancel()
	return "APPROVE", nil
}
