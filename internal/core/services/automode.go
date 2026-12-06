package services

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/google/uuid"
)

const (
	defaultAutoMaxTasks     = 10
	hardAutoMaxTasks        = 25
	defaultAutoMaxTurns     = 8
	defaultAutoRepairLimit  = 2
	defaultAutoPollInterval = 150 * time.Millisecond
)

// ErrAutoModeActive is returned when a project already has an active Auto-Mode run.
var ErrAutoModeActive = errors.New("auto-mode is already active for this project")

// autoPollInterval is a test seam for how often Auto-Mode checks task settlement.
var autoPollInterval = defaultAutoPollInterval

// autoRunState holds the mutable state and cancellation handle of one Auto-Mode run.
type autoRunState struct {
	mu     sync.Mutex
	run    domain.AutoModeRun
	ctx    context.Context
	cancel context.CancelFunc
}

// snapshot returns a deep-enough copy of the run state safe to return to callers.
// TaskIDs is always a non-nil slice so JSON marshalling emits [] instead of null.
func (s *autoRunState) snapshot() domain.AutoModeRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := s.run
	cp.TaskIDs = make([]string, len(s.run.TaskIDs))
	copy(cp.TaskIDs, s.run.TaskIDs)
	return cp
}

// update mutates the run under lock and bumps UpdatedAt.
func (s *autoRunState) update(fn func(*domain.AutoModeRun)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.run)
	s.run.UpdatedAt = time.Now()
	if s.run.Phase.IsTerminal() && s.run.FinishedAt.IsZero() {
		s.run.FinishedAt = s.run.UpdatedAt
	}
}

// StartAutoMode launches an autonomous end-to-end loop (Brain sync -> Plan -> Execute -> Verify/Repair -> Learn)
// for req.ProjectPath and returns the initial run snapshot.
func (o *OrchestratorService) StartAutoMode(_ context.Context, req domain.AutoModeRequest) (domain.AutoModeRun, error) {
	if err := o.validateWorkspaceTask(domain.Task{ProjectPath: req.ProjectPath}); err != nil {
		return domain.AutoModeRun{}, fmt.Errorf("automode: validate workspace: %w", err)
	}
	proj := strings.TrimSpace(req.ProjectPath)
	if proj == "" {
		return domain.AutoModeRun{}, fmt.Errorf("automode: projectPath is required")
	}
	proj = filepath.Clean(proj)
	req.ProjectPath = proj
	if req.MaxTasks <= 0 {
		req.MaxTasks = defaultAutoMaxTasks
	} else if req.MaxTasks > hardAutoMaxTasks {
		req.MaxTasks = hardAutoMaxTasks
	}
	if req.MaxAgentTurns <= 0 {
		req.MaxAgentTurns = defaultAutoMaxTurns
	}
	if req.MaxRepairAttempts <= 0 {
		req.MaxRepairAttempts = defaultAutoRepairLimit
	}

	o.autoMu.Lock()
	if o.autoRuns == nil {
		o.autoRuns = make(map[string]*autoRunState)
	}
	for _, existing := range o.autoRuns {
		snap := existing.snapshot()
		if snap.ProjectPath == proj && !snap.Phase.IsTerminal() {
			o.autoMu.Unlock()
			return domain.AutoModeRun{}, fmt.Errorf("automode: %w (%s)", ErrAutoModeActive, snap.ID)
		}
	}
	now := time.Now()
	ctx, cancel := context.WithCancel(o.baseCtx)
	state := &autoRunState{
		ctx:    ctx,
		cancel: cancel,
		run: domain.AutoModeRun{
			ID:          uuid.NewString(),
			ProjectPath: proj,
			Goal:        strings.TrimSpace(req.Goal),
			Playbook:    req.Playbook,
			ReviewPanel: req.ReviewPanel,
			Phase:       domain.AutoPhaseSyncing,
			TaskIDs:     []string{},
			StartedAt:   now,
			UpdatedAt:   now,
		},
	}
	o.autoRuns[state.run.ID] = state
	o.autoMu.Unlock()

	o.workerWg.Add(1)
	go func() {
		defer o.workerWg.Done()
		defer cancel()
		o.runAutoMode(state, req)
	}()

	return state.snapshot(), nil
}

// GetAutoModeRun returns the current snapshot of the auto-mode run with id.
func (o *OrchestratorService) GetAutoModeRun(id string) (domain.AutoModeRun, error) {
	o.autoMu.Lock()
	state, ok := o.autoRuns[id]
	o.autoMu.Unlock()
	if !ok {
		return domain.AutoModeRun{}, fmt.Errorf("automode: %w", domain.ErrNotFound)
	}
	return state.snapshot(), nil
}

// ListAutoModeRuns returns all recorded auto-mode runs (newest first), optionally filtered by projectPath.
func (o *OrchestratorService) ListAutoModeRuns(projectPath string) []domain.AutoModeRun {
	filter := ""
	if strings.TrimSpace(projectPath) != "" {
		filter = filepath.Clean(projectPath)
	}
	o.autoMu.Lock()
	out := make([]domain.AutoModeRun, 0, len(o.autoRuns))
	for _, s := range o.autoRuns {
		snap := s.snapshot()
		if filter != "" && snap.ProjectPath != filter {
			continue
		}
		out = append(out, snap)
	}
	o.autoMu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out
}

// StopAutoMode cancels an active auto-mode run and its non-terminal tasks.
func (o *OrchestratorService) StopAutoMode(id string) error {
	o.autoMu.Lock()
	state, ok := o.autoRuns[id]
	o.autoMu.Unlock()
	if !ok {
		return fmt.Errorf("automode: %w", domain.ErrNotFound)
	}
	state.cancel()
	snap := state.snapshot()
	for _, tid := range snap.TaskIDs {
		_ = o.CancelTask(tid)
	}
	state.update(func(r *domain.AutoModeRun) {
		if !r.Phase.IsTerminal() {
			r.Phase = domain.AutoPhaseStopped
			r.Summary = "Stopped by user"
		}
	})
	return nil
}

// runAutoMode executes the full autonomous loop: Brain sync -> Plan -> Execute -> Verify/Repair -> Learn.
func (o *OrchestratorService) runAutoMode(state *autoRunState, req domain.AutoModeRequest) {
	ctx := state.ctx
	proj := req.ProjectPath

	// Phase 1: Sync project brain and gather RAG context.
	ragContext := o.autoSyncBrain(ctx, proj, req.Goal)
	if ctx.Err() != nil {
		o.markAutoStopped(state)
		return
	}

	// Phase 2: Plan (decompose goal or promote existing backlog).
	state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhasePlanning })
	policy, _, policyErr := loadWorkspacePolicy(o.workspaces, proj)
	if policyErr != nil {
		state.update(func(r *domain.AutoModeRun) {
			r.Phase = domain.AutoPhaseFailed
			r.Error = policyErr.Error()
		})
		return
	}
	verifyCmd := strings.TrimSpace(req.VerifyCommand)
	if verifyCmd == "" {
		verifyCmd = strings.TrimSpace(policy.Verify)
	}

	taskIDs, err := o.autoPlanTasks(ctx, state, req, ragContext, verifyCmd)
	if ctx.Err() != nil {
		o.markAutoStopped(state)
		return
	}
	if err != nil {
		state.update(func(r *domain.AutoModeRun) {
			r.Phase = domain.AutoPhaseFailed
			r.Error = err.Error()
		})
		return
	}
	if len(taskIDs) == 0 {
		state.update(func(r *domain.AutoModeRun) {
			r.Phase = domain.AutoPhaseCompleted
			r.Summary = "No backlog tasks to execute"
		})
		return
	}
	state.update(func(r *domain.AutoModeRun) {
		r.TaskIDs = taskIDs
		r.Phase = domain.AutoPhaseExecuting
	})

	// Phase 3: Wait for all tasks to settle.
	completed, failed, stopped := o.autoWaitTasks(ctx, state, taskIDs)
	if stopped {
		o.markAutoStopped(state)
		return
	}

	// Phase 4: Final project verification + automatic repair loop (skipped for read-only investigate playbook).
	verifyErr := ""
	if req.Playbook != domain.PlaybookInvestigate && failed == 0 && verifyCmd != "" && o.commandRunner != nil {
		verifyErr = o.autoVerifyAndRepair(ctx, state, req, verifyCmd)
	}

	// Phase 4b: Diff audit (Haiku/Flash) + final advisor sign-off / multi-model panel (Opus Moment #3).
	if ctx.Err() == nil && req.Playbook != domain.PlaybookInvestigate && failed == 0 && verifyErr == "" {
		verifyErr = o.autoReviewAndSignOff(ctx, state, req, verifyCmd)
	}
	if ctx.Err() != nil {
		o.markAutoStopped(state)
		return
	}

	// Phase 5: Continuous learning digestion into project brain.
	state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhaseLearning })
	learnings := o.autoDigestLearnings(ctx, state.snapshot().TaskIDs)

	// Settle terminal status.
	firstFailure := ""
	if failed > 0 && verifyErr == "" {
		firstFailure = o.firstFailedTaskReason(state.snapshot().TaskIDs)
	}
	state.update(func(r *domain.AutoModeRun) {
		r.LearningsSaved = learnings
		if r.FailedTasks > 0 || verifyErr != "" {
			r.Phase = domain.AutoPhaseFailed
			if verifyErr != "" {
				r.Error = verifyErr
			} else {
				r.Error = fmt.Sprintf("%d of %d tasks failed", r.FailedTasks, len(r.TaskIDs))
				if firstFailure != "" {
					r.Error += " (" + firstFailure + ")"
				}
			}
			r.Summary = fmt.Sprintf("Auto-Mode finished with failures (%d completed, %d failed)", completed, r.FailedTasks)
			return
		}
		r.Phase = domain.AutoPhaseCompleted
		r.Summary = fmt.Sprintf("Auto-Mode completed %d task(s) cleanly (%d learnings saved)", len(r.TaskIDs), learnings)
	})
}

// firstFailedTaskReason returns a concise single-line excerpt from the first failed task's logs.
func (o *OrchestratorService) firstFailedTaskReason(taskIDs []string) string {
	for _, id := range taskIDs {
		t, err := o.GetTask(id)
		if err != nil || t.Status == domain.StatusCompleted {
			continue
		}
		if line := strings.TrimSpace(t.Logs); line != "" {
			if idx := strings.IndexByte(line, '\n'); idx >= 0 {
				line = strings.TrimSpace(line[:idx])
			}
			return line
		}
	}
	return ""
}

// markAutoStopped sets the run to AutoPhaseStopped unless already terminal.
func (o *OrchestratorService) markAutoStopped(state *autoRunState) {
	state.update(func(r *domain.AutoModeRun) {
		if !r.Phase.IsTerminal() {
			r.Phase = domain.AutoPhaseStopped
			r.Summary = "Stopped"
		}
	})
}

// autoSyncBrain initializes the project brain if needed and returns concise RAG context for planning.
func (o *OrchestratorService) autoSyncBrain(ctx context.Context, projectPath, goal string) string {
	o.mu.Lock()
	brain := o.brain
	o.mu.Unlock()
	if brain == nil {
		return ""
	}
	if st, err := brain.GetStatus(ctx, projectPath); err == nil && !st.Initialized {
		_, _ = brain.InitProject(ctx, projectPath, "")
	}
	q := domain.ContextQuery{ProjectPath: projectPath, Question: goal, MaxTokens: 800}
	resp, err := brain.GetContext(ctx, q)
	if err != nil || len(resp.Sections) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, sec := range resp.Sections {
		fmt.Fprintf(&sb, "## %s (%s)\n%s\n\n", sec.Topic, sec.Kind, sec.Content)
	}
	return sb.String()
}

// autoWaitTasks polls until every task in taskIDs reaches a terminal state or ctx is cancelled.
func (o *OrchestratorService) autoWaitTasks(ctx context.Context, state *autoRunState, taskIDs []string) (completed, failed int, stopped bool) {
	ticker := time.NewTicker(autoPollInterval)
	defer ticker.Stop()
	for {
		t := o.tallyTasks(taskIDs)
		state.update(t.applyTo)
		if t.pending == 0 {
			return t.completed, t.failed, false
		}
		select {
		case <-ctx.Done():
			return t.completed, t.failed, true
		case <-ticker.C:
		}
	}
}

// taskTally is one poll's view of a set of tasks: how many are done, failed or still pending,
// and which provider/model is working (or worked last).
type taskTally struct {
	completed, failed, pending int
	provider, model            string
}

// tallyTasks reads every task once. A task that cannot be read counts as failed. The reported
// provider is that of the task being processed, else the last task that had one.
func (o *OrchestratorService) tallyTasks(taskIDs []string) taskTally {
	var t taskTally
	activeProv, activeModel := "", ""
	for _, id := range taskIDs {
		task, err := o.GetTask(id)
		if err != nil {
			t.failed++
			continue
		}
		prov, model := task.ProviderName, task.ModelID
		if task.Status == domain.StatusProcessing {
			if p, m := o.activeTaskProvider(id); p != "" || m != "" {
				prov, model = p, m
			}
		}
		if prov != "" || model != "" {
			t.provider, t.model = prov, model
			if task.Status == domain.StatusProcessing {
				activeProv, activeModel = prov, model
			}
		}
		switch task.Status {
		case domain.StatusCompleted:
			t.completed++
		case domain.StatusFailed, domain.StatusCancelled, domain.StatusTooLarge, domain.StatusNoProvider:
			t.failed++
		default:
			t.pending++
		}
	}
	if activeProv != "" || activeModel != "" {
		t.provider, t.model = activeProv, activeModel
	}
	return t
}

// applyTo records the tally on the run; a known provider moves the planner role on to the coder.
func (t taskTally) applyTo(r *domain.AutoModeRun) {
	r.CompletedTasks = t.completed
	r.FailedTasks = t.failed
	if t.provider == "" && t.model == "" {
		return
	}
	if r.ActiveRole == "" || r.ActiveRole == "planner" {
		r.ActiveRole = "coder"
	}
	r.ProviderName = t.provider
	r.ModelID = t.model
}

// autoVerifyAndRepair runs verifyCmd on the project and spawns up to MaxRepairAttempts agentic repair tasks.
func (o *OrchestratorService) autoVerifyAndRepair(ctx context.Context, state *autoRunState, req domain.AutoModeRequest, verifyCmd string) string {
	for attempt := 0; ; attempt++ {
		state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhaseVerifying })
		out, err := o.commandRunner.Run(ctx, req.ProjectPath, verifyCmd)
		if err == nil {
			return ""
		}
		cleanOut := stripTerminalEscapes(out)
		if attempt >= req.MaxRepairAttempts {
			return fmt.Sprintf("final verification failed after %d repair attempt(s): %v", attempt, err)
		}
		state.update(func(r *domain.AutoModeRun) {
			r.Phase = domain.AutoPhaseRepairing
			r.RepairAttempts = attempt + 1
		})
		repairID, subErr := o.SubmitTask(domain.Task{
			ProjectPath:         req.ProjectPath,
			Instruction:         fmt.Sprintf("Fix the failing project verification command %q.\n\nFailure output:\n%s", verifyCmd, truncateObservation(cleanOut)),
			Role:                "coder",
			Agentic:             true,
			MaxAgentTurns:       req.MaxAgentTurns,
			VerificationCommand: verifyCmd,
			Tags:                []string{"auto-mode", "repair"},
		})
		if subErr != nil {
			return fmt.Sprintf("automode: submit repair task: %v", subErr)
		}
		state.update(func(r *domain.AutoModeRun) {
			r.TaskIDs = append(r.TaskIDs, repairID)
		})
		_, _, stopped := o.autoWaitTasks(ctx, state, state.snapshot().TaskIDs)
		if stopped {
			return "stopped"
		}
	}
}

// autoReviewAndSignOff runs a cheap Haiku/Flash diff audit followed by final frontier advisor
// sign-off (Opus Moment #3). If the advisor requests a revision and repair budget remains, it
// dispatches one targeted repair task on the coding workhorse and re-runs verification.
func (o *OrchestratorService) autoReviewAndSignOff(ctx context.Context, state *autoRunState, req domain.AutoModeRequest, verifyCmd string) string {
	diffSummary, hasDiff := o.auditProjectDiff(ctx, req.ProjectPath, state)
	if !hasDiff {
		return ""
	}
	state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhaseReviewing })
	var revise string
	if req.ReviewPanel {
		revise = o.reviewDiffWithPanel(ctx, state, req, diffSummary)
	} else {
		revise = o.reviewDiffWithAdvisor(ctx, state, req, diffSummary)
	}
	if revise == "" {
		return ""
	}
	snap := state.snapshot()
	if snap.RepairAttempts >= req.MaxRepairAttempts {
		return "final review requested revision: " + revise
	}
	state.update(func(r *domain.AutoModeRun) {
		r.Phase = domain.AutoPhaseRepairing
		r.ActiveRole = "coder"
		r.RepairAttempts++
	})
	repairID, err := o.SubmitTask(domain.Task{
		ProjectPath:         req.ProjectPath,
		Instruction:         "Apply final advisor review feedback:\n" + revise,
		Role:                "coder",
		Agentic:             true,
		MaxAgentTurns:       req.MaxAgentTurns,
		VerificationCommand: verifyCmd,
		Tags:                []string{"auto-mode", "review-fix"},
	})
	if err != nil {
		return fmt.Sprintf("automode: submit review-fix task: %v", err)
	}
	state.update(func(r *domain.AutoModeRun) { r.TaskIDs = append(r.TaskIDs, repairID) })
	_, _, stopped := o.autoWaitTasks(ctx, state, state.snapshot().TaskIDs)
	if stopped {
		return "stopped"
	}
	return ""
}

// Compile-time check that OrchestratorService implements ports.AutoModeManager.
var _ ports.AutoModeManager = (*OrchestratorService)(nil)
