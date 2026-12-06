package services

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
)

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
