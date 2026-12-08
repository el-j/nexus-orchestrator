package services

import (
	"context"
	"fmt"
	"log"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"path/filepath"
)

// claimableStatuses are the statuses an agent may take a task from, in the order they are tried.
var claimableStatuses = []domain.TaskStatus{domain.StatusQueued, domain.StatusNoProvider, domain.StatusDraft, domain.StatusBacklog}

// takeForAgent atomically moves the task to PROCESSING from the first claimable status it is in.
// It reports false, with no error, when the task is in none of them.
func takeForAgent(ctx context.Context, repo ports.TaskRepository, taskID string) (bool, error) {
	for _, from := range claimableStatuses {
		ok, err := repo.UpdateStatusIfCurrent(ctx, taskID, from, domain.StatusProcessing)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// claimable loads the task and checks that the session may claim it: the session is live, the task is in
// its workspace and project, and the task does not need captured output (which an agent cannot provide).
func (o *OrchestratorService) claimable(ctx context.Context, repo ports.TaskRepository, sessionRepo ports.AISessionRepository, taskID, sessionID string) (domain.Task, error) {
	// Verify session exists and is active.
	sess, err := sessionRepo.GetAISessionByID(ctx, sessionID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session lookup: %w", err)
	}
	if sess.Status.IsTerminal() {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session %s is %s", sessionID, sess.Status)
	}

	// Fetch the task first so we can verify project ownership before mutating state.
	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: get task: %w", err)
	}
	if err := o.validateWorkspaceTask(task); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: %w", err)
	}

	// Enforce project isolation: a session registered for project A must not claim
	// tasks that belong to project B.  Both sides are filepath.Clean'd on entry so
	// the comparison is stable.
	if sess.ProjectPath != "" && filepath.Clean(task.ProjectPath) != filepath.Clean(sess.ProjectPath) {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session project %q does not match task project %q",
			sess.ProjectPath, task.ProjectPath)
	}
	if task.CaptureOutput {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: %w", domain.ErrTaskOutputUnsupported)
	}
	return task, nil
}

// ClaimTask assigns a QUEUED task to the given AI session, transitioning it to PROCESSING. A session that
// already holds the claim gets it back unchanged, so repeating the call is safe.
// Returns domain.ErrNotFound if the task or session does not exist.
func (o *OrchestratorService) ClaimTask(ctx context.Context, taskID string, sessionID string) (domain.Task, error) {
	o.mu.Lock()
	repo := o.repo
	sessionRepo := o.aiSessionRepo
	o.mu.Unlock()

	if sessionRepo == nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: no session repo configured")
	}

	task, err := o.claimable(ctx, repo, sessionRepo, taskID, sessionID)
	if err != nil {
		return domain.Task{}, err
	}
	// The session that already holds the claim repeats it after a lost response: it gets the claim back,
	// and nothing is announced or recorded a second time.
	if task.Status == domain.StatusProcessing && task.AISessionID == sessionID {
		return task, nil
	}

	// Atomically transition QUEUED → PROCESSING. A task the engine could not place on any provider
	// (NO_PROVIDER), as well as DRAFT or BACKLOG tasks may also be taken by an agent: with no model
	// to run it, the agent is the way to do it.
	ok, err := takeForAgent(ctx, repo, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: %w", err)
	}
	if !ok {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: task %s is not QUEUED", taskID)
	}

	// Re-fetch the task now that status has been updated (don't bind stale state).
	task, err = repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: get task: %w", err)
	}
	task.AISessionID = sessionID
	if err := repo.Update(ctx, task); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: update session binding: %w", err)
	}

	// Record the task on the session's routed list.
	if err := sessionRepo.AppendRoutedTaskID(ctx, sessionID, taskID); err != nil {
		log.Printf("orchestrator: claim task: append routed task id: %v", err)
	}

	o.dispatch(ports.TaskEvent{
		Type:   ports.EventTaskProcessing,
		TaskID: taskID,
		Status: domain.StatusProcessing,
	})
	return task, nil
}

// UpdateTaskStatus allows an external AI session to report task completion or failure. The owner repeating
// a report that was already accepted gets the task back unchanged.
// Only the session that claimed the task (matching AISessionID) may update its status.
func (o *OrchestratorService) UpdateTaskStatus(ctx context.Context, taskID string, sessionID string, status domain.TaskStatus, logs string) (domain.Task, error) {
	o.mu.Lock()
	repo := o.repo
	o.mu.Unlock()

	// Only allow COMPLETED or FAILED from external agents.
	if status != domain.StatusCompleted && status != domain.StatusFailed {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: invalid target status %s (must be COMPLETED or FAILED)", status)
	}

	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: %w", err)
	}

	// Ownership check.
	if task.AISessionID != sessionID {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: session %s does not own task %s", sessionID, taskID)
	}

	// The owner repeats a report that was already accepted (its response was lost): the task is returned
	// as it is, and neither the logs nor the announcement happen a second time.
	if task.Status == status {
		return task, nil
	}

	// Only PROCESSING tasks can be completed/failed.
	if task.Status != domain.StatusProcessing {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: task %s is %s, not PROCESSING", taskID, task.Status)
	}

	changed := true
	if writer, ok := repo.(ports.TaskStatusTransitionWriter); ok {
		changed, err = writer.UpdateStatusIfDifferent(ctx, taskID, status)
	} else {
		err = repo.UpdateStatus(ctx, taskID, status)
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: %w", err)
	}
	if logs != "" {
		if err := repo.UpdateLogs(ctx, taskID, logs); err != nil {
			log.Printf("orchestrator: update task status: update logs: %v", err)
		}
	}

	task.Status = status
	task.Logs = logs

	if changed {
		o.emit(taskID, status)
	}
	return task, nil
}

// HeartbeatTask keeps a PROCESSING task alive, preventing the watchdog from failing it.
func (o *OrchestratorService) HeartbeatTask(ctx context.Context, taskID string, sessionID string) error {
	o.mu.Lock()
	repo := o.repo
	o.mu.Unlock()

	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("heartbeat task: %w", err)
	}
	if task.Status != domain.StatusProcessing {
		return fmt.Errorf("heartbeat task: task not processing")
	}
	if task.AISessionID != sessionID {
		return fmt.Errorf("heartbeat task: not claimed by session %s", sessionID)
	}
	// UpdateStatusIfCurrent touches UpdatedAt
	ok, err := repo.UpdateStatusIfCurrent(ctx, task.ID, domain.StatusProcessing, domain.StatusProcessing)
	if err != nil {
		return fmt.Errorf("heartbeat task: update status: %w", err)
	}
	if !ok {
		return fmt.Errorf("heartbeat task: status changed")
	}
	return nil
}
