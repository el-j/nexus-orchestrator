package services

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"strings"
)

// runAutoMode executes the full autonomous loop: Brain sync -> Plan -> Execute -> Verify/Repair -> Learn.
func (o *OrchestratorService) runAutoMode(state *autoRunState, req domain.AutoModeRequest) {
	ctx := state.ctx

	// Phase 1: Sync project brain and gather RAG context.
	ragContext := o.autoSyncBrain(ctx, req.ProjectPath, req.Goal)
	if o.stoppedIfCancelled(state) {
		return
	}
	// Phase 2: Plan (decompose goal or promote existing backlog).
	taskIDs, verifyCmd, ok := o.autoPlanPhase(state, req, ragContext)
	if !ok {
		return
	}
	// Phase 3: Wait for all tasks to settle.
	completed, failed, stopped := o.autoWaitTasks(ctx, state, taskIDs)
	if stopped {
		o.markAutoStopped(state)
		return
	}
	// Phase 4: verification, repair and sign-off.
	verifyErr := o.autoVerifyPhase(state, req, verifyCmd, failed)
	if o.stoppedIfCancelled(state) {
		return
	}
	// Phase 5: Continuous learning digestion into project brain.
	state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhaseLearning })
	learnings := o.autoDigestLearnings(ctx, state.snapshot().TaskIDs)
	o.settleAutoRun(state, completed, failed, verifyErr, learnings)
}

// stoppedIfCancelled marks the run stopped and reports true when its context has been cancelled.
func (o *OrchestratorService) stoppedIfCancelled(state *autoRunState) bool {
	if state.ctx.Err() == nil {
		return false
	}
	o.markAutoStopped(state)
	return true
}

// autoFail ends the run as failed with the given message.
func autoFail(state *autoRunState, msg string) {
	state.update(func(r *domain.AutoModeRun) {
		r.Phase = domain.AutoPhaseFailed
		r.Error = msg
	})
}

// autoPlanPhase plans the run: it loads the project policy, works out the verification command and
// plans the tasks. It returns the task ids and the command, or false when the run is over (failed,
// stopped, or nothing to do).
func (o *OrchestratorService) autoPlanPhase(state *autoRunState, req domain.AutoModeRequest, ragContext string) ([]string, string, bool) {
	state.update(func(r *domain.AutoModeRun) { r.Phase = domain.AutoPhasePlanning })
	policy, _, policyErr := loadWorkspacePolicy(o.workspaces, req.ProjectPath)
	if policyErr != nil {
		autoFail(state, policyErr.Error())
		return nil, "", false
	}
	verifyCmd := strings.TrimSpace(req.VerifyCommand)
	if verifyCmd == "" {
		verifyCmd = strings.TrimSpace(policy.Verify)
	}
	taskIDs, err := o.autoPlanTasks(state.ctx, state, req, ragContext, verifyCmd)
	if o.stoppedIfCancelled(state) {
		return nil, "", false
	}
	if err != nil {
		autoFail(state, err.Error())
		return nil, "", false
	}
	if len(taskIDs) == 0 {
		state.update(func(r *domain.AutoModeRun) {
			r.Phase = domain.AutoPhaseCompleted
			r.Summary = "No backlog tasks to execute"
		})
		return nil, "", false
	}
	state.update(func(r *domain.AutoModeRun) {
		r.TaskIDs = taskIDs
		r.Phase = domain.AutoPhaseExecuting
	})
	return taskIDs, verifyCmd, true
}

// autoVerifyPhase runs the final project verification with its repair loop, then the diff audit and
// advisor sign-off. Both are skipped for the read-only investigate playbook and when a task failed.
// It returns the error that failed verification or review, or "".
func (o *OrchestratorService) autoVerifyPhase(state *autoRunState, req domain.AutoModeRequest, verifyCmd string, failed int) string {
	ctx := state.ctx
	verifyErr := ""
	if req.Playbook != domain.PlaybookInvestigate && failed == 0 && verifyCmd != "" && o.commandRunner != nil {
		verifyErr = o.autoVerifyAndRepair(ctx, state, req, verifyCmd)
	}
	// Diff audit (Haiku/Flash) + final advisor sign-off / multi-model panel.
	if ctx.Err() == nil && req.Playbook != domain.PlaybookInvestigate && failed == 0 && verifyErr == "" {
		verifyErr = o.autoReviewAndSignOff(ctx, state, req, verifyCmd)
	}
	return verifyErr
}

// settleAutoRun sets the run's terminal phase, error and summary from how its tasks and verification ended.
func (o *OrchestratorService) settleAutoRun(state *autoRunState, completed, failed int, verifyErr string, learnings int) {
	firstFailure := ""
	if failed > 0 && verifyErr == "" {
		firstFailure = o.firstFailedTaskReason(state.snapshot().TaskIDs)
	}
	state.update(func(r *domain.AutoModeRun) {
		r.LearningsSaved = learnings
		if r.FailedTasks == 0 && verifyErr == "" {
			r.Phase = domain.AutoPhaseCompleted
			r.Summary = fmt.Sprintf("Auto-Mode completed %d task(s) cleanly (%d learnings saved)", len(r.TaskIDs), learnings)
			return
		}
		r.Phase = domain.AutoPhaseFailed
		r.Error = verifyErr
		if verifyErr == "" {
			r.Error = fmt.Sprintf("%d of %d tasks failed", r.FailedTasks, len(r.TaskIDs))
			if firstFailure != "" {
				r.Error += " (" + firstFailure + ")"
			}
		}
		r.Summary = fmt.Sprintf("Auto-Mode finished with failures (%d completed, %d failed)", completed, r.FailedTasks)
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
func (*OrchestratorService) markAutoStopped(state *autoRunState) {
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
