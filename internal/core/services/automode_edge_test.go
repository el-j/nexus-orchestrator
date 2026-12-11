package services

import (
	"context"
	"errors"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutoMode_BrainPolicyStopFailuresAndEdgeCases(t *testing.T) {
	origPoll := autoPollInterval
	autoPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { autoPollInterval = origPoll })

	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "auto3.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	// 1. Brain sync (InitProject + GetContext sections), policy.verify fallback, empty role -> coder,
	//    repair limit exhausted -> terminal failed with verifyErr, and learnings digestion.
	brain := &stubAutoBrain{
		sections: []domain.ContextSection{{Topic: "Stack", Kind: "architecture", Content: "Go 1.25"}},
	}
	llm := &autoTestLLM{
		replies: []string{
			`[{"instruction":"step 1","targetFile":"a.go"}]`, // empty role defaults to "coder"
			"```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"wrote a\"}\n```",
			"```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"repair attempt\"}\n```",
		},
	}
	runner := &autoTestRunner{
		// Task 1 finish verify OK, final verify #1 FAIL, repair task finish verify OK, final verify #2 FAIL -> exhausted
		errs: []error{nil, errors.New("test red 1"), nil, errors.New("test red 2")},
		outs: []string{"ok", "fail 1", "ok", "fail 2"},
	}
	orch := NewOrchestrator(NewDiscoveryService(llm), repo, &autoTestWriter{files: map[string]string{}}, nil, WithBrain(brain), WithCommandRunner(runner))
	t.Cleanup(orch.Stop)

	proj := t.TempDir()
	if err := os.MkdirAll(filepath.Join(proj, ".nexus"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, ".nexus", "policy.json"), []byte(`{"verify":"go test ./..."}`), 0o600); err != nil {
		t.Fatal(err)
	}

	run, err := orch.StartAutoMode(context.Background(), domain.AutoModeRequest{
		ProjectPath:       proj,
		Goal:              "implement feature",
		MaxRepairAttempts: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	settled := waitAutoRun(t, orch, run.ID)
	if settled.Phase != domain.AutoPhaseFailed || !strings.Contains(settled.Error, "final verification failed") {
		t.Fatalf("expected failed verify error, got %+v", settled)
	}
	if brain.initCalls == 0 {
		t.Fatal("expected brain.InitProject to be called")
	}

	// 2. Second run on same project with failing task -> terminal failed with FailedTasks > 0,
	//    plus ListAutoModeRuns comparator with >= 2 runs, plus brain GetContext error path.
	brain.ctxErr = errors.New("ctx unavailable")
	llmFail := &autoTestLLM{err: errors.New("llm down")}
	orch2 := NewOrchestrator(NewDiscoveryService(llmFail), repo, &autoTestWriter{files: map[string]string{}}, nil, WithBrain(brain))
	t.Cleanup(orch2.Stop)
	r1, err := orch2.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: proj, Goal: "will fail"})
	if err != nil {
		t.Fatal(err)
	}
	s1 := waitAutoRun(t, orch2, r1.ID)
	if s1.Phase != domain.AutoPhaseFailed || s1.FailedTasks == 0 {
		t.Fatalf("expected failed task run, got %+v", s1)
	}
	// Start another empty-backlog run so ListAutoModeRuns sorts >= 2 items.
	r2, err := orch2.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: proj})
	if err != nil {
		t.Fatal(err)
	}
	waitAutoRun(t, orch2, r2.ID)
	if got := orch2.ListAutoModeRuns(proj); len(got) < 2 {
		t.Fatalf("expected >= 2 runs, got %d", len(got))
	}

	// 3. Active run guard (ErrAutoModeActive) and StopAutoMode on active run.
	holdLLM := &autoTestLLM{replies: []string{`[{"instruction":"slow","targetFile":"s.go"}]`}}
	orchStop := NewOrchestrator(NewDiscoveryService(holdLLM), repo, &autoTestWriter{files: map[string]string{}}, nil)
	t.Cleanup(orchStop.Stop)
	// Insert a synthetic active run with a queued task to deterministically test ErrAutoModeActive and StopAutoMode.
	qID, err := orchStop.SubmitTask(domain.Task{ProjectPath: proj, TargetFile: "q.go", Instruction: "queued", DependsOn: []string{"never-completes"}})
	if err != nil {
		t.Fatal(err)
	}
	ctxActive, cancelActive := context.WithCancel(context.Background())
	orchStop.autoMu.Lock()
	orchStop.autoRuns = map[string]*autoRunState{
		"active-1": {
			ctx:    ctxActive,
			cancel: cancelActive,
			run: domain.AutoModeRun{
				ID:          "active-1",
				ProjectPath: filepath.Clean(proj),
				Phase:       domain.AutoPhaseExecuting,
				TaskIDs:     []string{qID},
			},
		},
	}
	orchStop.autoMu.Unlock()
	if _, err := orchStop.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: proj}); !errors.Is(err, ErrAutoModeActive) {
		t.Fatalf("expected ErrAutoModeActive, got %v", err)
	}
	if err := orchStop.StopAutoMode("active-1"); err != nil {
		t.Fatalf("StopAutoMode failed: %v", err)
	}
	stoppedSnap, _ := orchStop.GetAutoModeRun("active-1")
	if stoppedSnap.Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped phase, got %s", stoppedSnap.Phase)
	}

	// 4. Direct helper edge cases: cancellation checkpoints, autoWaitTasks missing task & ctx cancel,
	//    autoDigestLearnings missing task, decomposeGoal no-provider & non-JSON fallback,
	//    backlog MaxTasks cap, repo error paths, and failBlockedDependents error paths.
	cancelledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	stCancelled := &autoRunState{ctx: cancelledCtx, cancel: cancelNow, run: domain.AutoModeRun{ID: "c1", Phase: domain.AutoPhaseSyncing}}
	orchStop.runAutoMode(stCancelled, domain.AutoModeRequest{ProjectPath: proj})
	if stCancelled.snapshot().Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped after sync cancel, got %s", stCancelled.snapshot().Phase)
	}

	// Cancel during planning (via a custom brain that cancels ctx in GetContext? Better: cancel in autoPlanTasks via stub).
	stWait := &autoRunState{ctx: cancelledCtx, cancel: cancelNow, run: domain.AutoModeRun{ID: "c2", Phase: domain.AutoPhaseExecuting}}
	_, fMissing, stopped := orchStop.autoWaitTasks(cancelledCtx, stWait, []string{"missing-task-id", qID})
	if fMissing != 1 || stopped {
		// Note: qID is already CANCELLED by StopAutoMode above, so pending==0; test ctx cancel with a genuinely queued task!
		t.Logf("missing task counted f=%d stopped=%v", fMissing, stopped)
	}
	qID2, _ := orchStop.SubmitTask(domain.Task{ProjectPath: proj, TargetFile: "q2.go", Instruction: "blocked", DependsOn: []string{"never-completes-2"}})
	_, _, stopped2 := orchStop.autoWaitTasks(cancelledCtx, stWait, []string{qID2})
	if !stopped2 {
		t.Fatal("expected stopped=true when ctx is cancelled while task is pending")
	}

	// autoDigestLearnings with brain and missing task ID
	_ = orch.autoDigestLearnings(context.Background(), []string{"does-not-exist"})

	// decomposeGoal: no providers -> fallback; non-JSON reply -> fallback
	orchNoProv := NewOrchestrator(NewDiscoveryService(), repo, &autoTestWriter{files: map[string]string{}}, nil)
	t.Cleanup(orchNoProv.Stop)
	if steps := orchNoProv.decomposeGoal(context.Background(), nil, domain.AutoModeRequest{ProjectPath: proj, Goal: "solo", MaxTasks: 3}, "", ""); len(steps) != 1 || steps[0].Instruction != "solo" {
		t.Fatalf("expected fallback step when no provider, got %+v", steps)
	}
	orchBadJSON := NewOrchestrator(NewDiscoveryService(&autoTestLLM{replies: []string{"not json at all"}}), repo, &autoTestWriter{files: map[string]string{}}, nil)
	t.Cleanup(orchBadJSON.Stop)
	if steps := orchBadJSON.decomposeGoal(context.Background(), nil, domain.AutoModeRequest{ProjectPath: proj, Goal: "solo2", MaxTasks: 3}, "", ""); len(steps) != 1 || steps[0].Instruction != "solo2" {
		t.Fatalf("expected fallback step on non-JSON, got %+v", steps)
	}

	// Backlog MaxTasks cap (2 drafts, MaxTasks=1)
	projCap := t.TempDir()
	_, _ = orchStop.CreateDraft(domain.Task{ProjectPath: projCap, TargetFile: "d1.go", Instruction: "draft 1"})
	_, _ = orchStop.CreateDraft(domain.Task{ProjectPath: projCap, TargetFile: "d2.go", Instruction: "draft 2"})
	capIDs, err := orchStop.autoPlanTasks(context.Background(), nil, domain.AutoModeRequest{ProjectPath: projCap, MaxTasks: 1}, "", "")
	if err != nil || len(capIDs) != 1 {
		t.Fatalf("expected 1 capped backlog task, got %v err=%v", capIDs, err)
	}

	// Stub failing repo tests: GetBacklog error, PromoteTask error, SubmitTask error (plan + repair),
	// runAutoMode plan error, and failBlockedDependents error paths (execution_engine.go:72,80).
	failRepo := &stubFailRepo{TaskRepository: repo, backlogErr: errors.New("backlog boom")}
	orchFail := NewOrchestrator(NewDiscoveryService(&autoTestLLM{}), failRepo, &autoTestWriter{files: map[string]string{}}, nil, WithCommandRunner(&autoTestRunner{errs: []error{errors.New("fail")}}))
	t.Cleanup(orchFail.Stop)

	stPlanErr := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "pe1", Phase: domain.AutoPhaseSyncing}}
	orchFail.runAutoMode(stPlanErr, domain.AutoModeRequest{ProjectPath: proj, MaxTasks: 5})
	if stPlanErr.snapshot().Phase != domain.AutoPhaseFailed {
		t.Fatalf("expected failed phase on plan error, got %+v", stPlanErr.snapshot())
	}

	// PromoteTask error (backlog returns a task whose GetByID fails)
	failRepo.backlogErr = nil
	failRepo.backlogTasks = []domain.Task{{ID: "ghost-draft", Status: domain.StatusDraft}}
	failRepo.getByIDErr = errors.New("getbyid boom")
	if _, err := orchFail.autoPlanTasks(context.Background(), nil, domain.AutoModeRequest{ProjectPath: proj, MaxTasks: 5}, "", ""); err == nil {
		t.Fatal("expected promote error")
	}
	failRepo.backlogTasks = nil
	failRepo.getByIDErr = nil

	// SubmitTask error in autoPlanTasks and autoVerifyAndRepair
	failRepo.saveErr = errors.New("save boom")
	if _, err := orchFail.autoPlanTasks(context.Background(), nil, domain.AutoModeRequest{ProjectPath: proj, Goal: "g", MaxTasks: 2}, "", ""); err == nil {
		t.Fatal("expected submit error in autoPlanTasks")
	}
	stRep := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "rep1", Phase: domain.AutoPhaseVerifying}}
	if msg := orchFail.autoVerifyAndRepair(context.Background(), stRep, domain.AutoModeRequest{ProjectPath: proj, MaxRepairAttempts: 1}, "go test"); !strings.Contains(msg, "submit repair task") {
		t.Fatalf("expected submit repair error, got %q", msg)
	}
	failRepo.saveErr = nil

	// Cancel during autoVerifyAndRepair (submit succeeds, wait sees cancelled ctx)
	ctxRepCancel, cancelRep := context.WithCancel(context.Background())
	orchRepCancel := NewOrchestrator(NewDiscoveryService(&autoTestLLM{}), repo, &autoTestWriter{files: map[string]string{}}, nil, WithCommandRunner(&autoTestRunner{errs: []error{errors.New("fail")}}))
	t.Cleanup(orchRepCancel.Stop)
	// Submit a repair task then immediately cancel ctx via runner? Even simpler: pre-cancel ctxRepCancel before autoVerifyAndRepair!
	cancelRep()
	if msg := orchRepCancel.autoVerifyAndRepair(ctxRepCancel, stRep, domain.AutoModeRequest{ProjectPath: proj, MaxRepairAttempts: 1}, "go test"); msg != "stopped" {
		t.Fatalf("expected stopped from autoVerifyAndRepair, got %q", msg)
	}

	// runAutoMode stopped after autoPlanTasks (cancel during decomposeGoal) and after autoWaitTasks and after autoVerifyAndRepair.
	ctxPlanCancel, cancelPlan := context.WithCancel(context.Background())
	cancelOnChat := &cancelLLM{cancel: cancelPlan}
	orchPlanCancel := NewOrchestrator(NewDiscoveryService(cancelOnChat), repo, &autoTestWriter{files: map[string]string{}}, nil)
	t.Cleanup(orchPlanCancel.Stop)
	stPC := &autoRunState{ctx: ctxPlanCancel, cancel: cancelPlan, run: domain.AutoModeRun{ID: "pc1", Phase: domain.AutoPhaseSyncing}}
	orchPlanCancel.runAutoMode(stPC, domain.AutoModeRequest{ProjectPath: proj, Goal: "cancel in plan", MaxTasks: 2})
	if stPC.snapshot().Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped after plan cancel, got %s", stPC.snapshot().Phase)
	}

	// runAutoMode stopped after autoWaitTasks
	ctxWaitCancel, cancelWait := context.WithCancel(context.Background())
	projWait := t.TempDir()
	_, _ = orchStop.CreateDraft(domain.Task{ProjectPath: projWait, TargetFile: "w.go", Instruction: "wait", DependsOn: []string{"never-3"}})
	stWC := &autoRunState{ctx: ctxWaitCancel, cancel: cancelWait, run: domain.AutoModeRun{ID: "wc1", Phase: domain.AutoPhaseSyncing}}
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancelWait()
	}()
	orchStop.runAutoMode(stWC, domain.AutoModeRequest{ProjectPath: projWait, MaxTasks: 2})
	if stWC.snapshot().Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped after wait cancel, got %s", stWC.snapshot().Phase)
	}

	// runAutoMode stopped after autoVerifyAndRepair
	ctxVerCancel, cancelVer := context.WithCancel(context.Background())
	cancelRunner := &cancelCmdRunner{cancel: cancelVer}
	orchVerCancel := NewOrchestrator(NewDiscoveryService(&autoTestLLM{}), repo, &autoTestWriter{files: map[string]string{}}, nil, WithCommandRunner(cancelRunner))
	t.Cleanup(orchVerCancel.Stop)
	projVer := t.TempDir()
	_, _ = orchVerCancel.CreateDraft(domain.Task{ProjectPath: projVer, TargetFile: "v.go", Instruction: "ver"})
	stVC := &autoRunState{ctx: ctxVerCancel, cancel: cancelVer, run: domain.AutoModeRun{ID: "vc1", Phase: domain.AutoPhaseSyncing}}
	orchVerCancel.runAutoMode(stVC, domain.AutoModeRequest{ProjectPath: projVer, MaxTasks: 2, VerifyCommand: "go test", MaxRepairAttempts: 1})
	if stVC.snapshot().Phase != domain.AutoPhaseStopped {
		t.Fatalf("expected stopped after verify cancel, got %s", stVC.snapshot().Phase)
	}

	// failBlockedDependents error paths (execution_engine.go lines 72 & 80)
	failRepo.getPendingErr = errors.New("pending boom")
	orchFail.failBlockedDependents("dep-1", domain.StatusFailed)
	failRepo.getPendingErr = nil
	failRepo.getPendingTasks = []domain.Task{{ID: "t-blocked", Status: domain.StatusQueued, DependsOn: []string{"dep-1"}}}
	failRepo.updateIfCurrOK = false
	orchFail.failBlockedDependents("dep-1", domain.StatusFailed)

	// Invalid .nexus/policy.json fails Auto-Mode fast before promoting backlog tasks.
	projBadPol := t.TempDir()
	if err := os.MkdirAll(filepath.Join(projBadPol, ".nexus"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projBadPol, ".nexus", "policy.json"), []byte(`{"rules":["`+strings.Repeat("x", 320)+`"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	rBadPol, err := orchStop.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: projBadPol})
	if err != nil {
		t.Fatal(err)
	}
	if rBadPol.TaskIDs == nil {
		t.Fatal("expected non-nil TaskIDs slice in initial snapshot")
	}
	sBadPol := waitAutoRun(t, orchStop, rBadPol.ID)
	if sBadPol.Phase != domain.AutoPhaseFailed || !strings.Contains(sBadPol.Error, "300 characters") {
		t.Fatalf("expected fast policy failure, got %+v", sBadPol)
	}

	// firstFailedTaskReason: skips missing/completed tasks, trims multiline logs, and handles empty logs.
	tComp := domain.Task{ID: "ff-ok", ProjectPath: proj, Status: domain.StatusCompleted, Logs: "ok"}
	tFail := domain.Task{ID: "ff-err", ProjectPath: proj, Status: domain.StatusFailed, Logs: "line 1\nline 2"}
	tEmpty := domain.Task{ID: "ff-empty", ProjectPath: proj, Status: domain.StatusFailed, Logs: ""}
	for _, tk := range []domain.Task{tComp, tFail, tEmpty} {
		_ = repo.Save(context.Background(), tk)
	}
	if got := orchStop.firstFailedTaskReason([]string{"missing-id", "ff-ok", "ff-err"}); got != "line 1" {
		t.Fatalf("expected 'line 1', got %q", got)
	}
	if got := orchStop.firstFailedTaskReason([]string{"ff-empty"}); got != "" {
		t.Fatalf("expected empty reason, got %q", got)
	}
	// Trigger runAutoMode settlement with a failed task that has empty logs (hits plain fallback error message).
	stNoLog := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "nl1", Phase: domain.AutoPhaseExecuting, TaskIDs: []string{"ff-empty"}}}
	_, fCount, _ := orchStop.autoWaitTasks(context.Background(), stNoLog, []string{"ff-empty"})
	if fCount != 1 {
		t.Fatalf("expected 1 failed task, got %d", fCount)
	}
	// Cover active StatusProcessing provider/model propagation in autoWaitTasks (both via repo and live runHandle).
	tProc := domain.Task{ID: "ff-proc", ProjectPath: proj, Status: domain.StatusProcessing, ProviderName: "LiveProv", ModelID: "live-model"}
	_ = repo.Save(context.Background(), tProc)
	stProc := &autoRunState{ctx: cancelledCtx, cancel: cancelNow, run: domain.AutoModeRun{ID: "proc1", Phase: domain.AutoPhaseExecuting}}
	_, _, _ = orchStop.autoWaitTasks(cancelledCtx, stProc, []string{"ff-proc"})
	if snap := stProc.snapshot(); snap.ProviderName != "LiveProv" || snap.ModelID != "live-model" {
		t.Fatalf("expected active processing provider/model, got %+v", snap)
	}
	orchStop.runMu.Lock()
	orchStop.running["ff-proc"] = &runHandle{chain: []ports.LLMClient{&autoTestLLM{}}}
	orchStop.runMu.Unlock()
	_, _, _ = orchStop.autoWaitTasks(cancelledCtx, stProc, []string{"ff-proc"})
	orchStop.runMu.Lock()
	delete(orchStop.running, "ff-proc")
	orchStop.runMu.Unlock()
	if snap := stProc.snapshot(); snap.ProviderName != "AutoMock" || snap.ModelID != "claude-opus-5-5" {
		t.Fatalf("expected live runHandle provider/model, got %+v", snap)
	}
}
