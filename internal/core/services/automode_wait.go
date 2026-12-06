package services

import (
	"context"
	"nexus-orchestrator/internal/core/domain"
	"time"
)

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
