package services

import (
	"fmt"
	"path/filepath"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/google/uuid"
)

// SubmitTask enqueues a new Task and returns its generated ID.
func (o *OrchestratorService) SubmitTask(task domain.Task) (string, error) {
	if err := o.validateWorkspaceTask(task); err != nil {
		return "", fmt.Errorf("orchestrator: submit task: %w", err)
	}
	// Command validation
	if !task.Command.IsValid() {
		return "", fmt.Errorf("orchestrator: submit task: invalid command type %q", task.Command)
	}
	if err := o.validateOutputCapture(task); err != nil {
		return "", fmt.Errorf("orchestrator: submit task: %w", err)
	}
	if task.Command == "" {
		task.Command = domain.CommandAuto
	}

	// Normalize ProjectPath to an absolute, cleaned path before any repo queries.
	if task.ProjectPath != "" {
		if abs, absErr := filepath.Abs(task.ProjectPath); absErr == nil {
			task.ProjectPath = filepath.Clean(abs)
		}
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return "", fmt.Errorf("orchestrator: submit task: %w", err)
	}

	task.ID = uuid.NewString()
	task.Status = domain.StatusQueued
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()

	if err := o.repo.Save(o.dbCtx(), task); err != nil {
		return "", fmt.Errorf("orchestrator: save task: %w", err)
	}
	o.emit(task.ID, domain.StatusQueued)
	o.signalWorker()

	return task.ID, nil
}

// GetTask retrieves a single task by ID from the repository.
// Returns domain.ErrNotFound when no task matches.
func (o *OrchestratorService) GetTask(id string) (domain.Task, error) {
	t, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: get task: %w", err)
	}
	return t, nil
}

// GetQueue returns all pending (QUEUED, PROCESSING or WAITING) tasks across every project.
// Use GetQueueForProject for external-agent or per-project views.
func (o *OrchestratorService) GetQueue() ([]domain.Task, error) {
	return o.repo.GetPending(o.dbCtx())
}

// GetQueueForProject returns QUEUED, PROCESSING and WAITING tasks for a single project.
// projectPath is normalised with filepath.Clean before the query.
func (o *OrchestratorService) GetQueueForProject(projectPath string) ([]domain.Task, error) {
	return o.repo.GetByProjectPathAndStatus(o.dbCtx(),
		filepath.Clean(projectPath),
		domain.StatusQueued, domain.StatusProcessing, domain.StatusWaiting,
	)
}

// GetAllTasks returns every task regardless of status.
func (o *OrchestratorService) GetAllTasks() ([]domain.Task, error) {
	return o.repo.GetAll(o.dbCtx())
}

// GetTasksForProject returns all tasks (any status) for a single project.
// projectPath is normalised with filepath.Clean before the query.
func (o *OrchestratorService) GetTasksForProject(projectPath string) ([]domain.Task, error) {
	return o.repo.GetByProjectPath(o.dbCtx(), filepath.Clean(projectPath))
}

// CancelTask cancels a task that has not finished. A task that is not running is CANCELLED at once; one this
// engine is running is told to stop, and the worker settles it as CANCELLED when its work has ended (the
// call returns before that); a task an external agent works on is only taken off the board. Cancelling a
// task that is already CANCELLED succeeds without a second event; a COMPLETED, FAILED or TOO_LARGE task
// refuses, because its work happened.
func (o *OrchestratorService) CancelTask(id string) error {
	// The worker can move a task between the checks below (PROCESSING to NO_PROVIDER, WAITING or QUEUED),
	// so a task that is still cancellable when the checks end is tried again instead of refused.
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		var retry bool
		if retry, err = o.cancelOnce(id); !retry {
			return err
		}
	}
	return err
}

// cancelOnce makes one pass over the states a task can be cancelled from. retry is true when the task
// was left in a state that can be cancelled, which means it moved while the pass ran.
func (o *OrchestratorService) cancelOnce(id string) (retry bool, err error) {
	// First try QUEUED → CANCELLED
	ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusQueued, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	// A task waiting for a quota reset can be cancelled like a queued one.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusWaiting, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	// Also allow NO_PROVIDER → CANCELLED (task was stuck waiting for provider)
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusNoProvider, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	// Allow dismissing non-executing backlog items.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusDraft, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusBacklog, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	// A task this engine is executing: abort its in-flight generation. The worker
	// settles it as CANCELLED (see finishInterrupted), so there is nothing to write here.
	if o.abortRun(id) {
		return false, nil
	}
	// PROCESSING but not executed by this engine, e.g. claimed by an external agent
	// session: it cannot be interrupted, so the task is just taken off the board.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusProcessing, domain.StatusCancelled)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return false, nil
	}
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return false, fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if task.Status == domain.StatusCancelled {
		// The cancel was already accepted, so a repeat after a lost response gets the same answer.
		return false, nil
	}
	switch task.Status {
	case domain.StatusQueued, domain.StatusProcessing, domain.StatusWaiting, domain.StatusNoProvider:
		return true, fmt.Errorf("orchestrator: cancel task: cannot cancel task with status %s", task.Status)
	}
	return false, fmt.Errorf("orchestrator: cancel task: cannot cancel task with status %s", task.Status)
}

// UpdateTask merges non-zero fields from updates into the stored task and persists.
// Status transitions are only allowed for non-executing states (DRAFT, BACKLOG, QUEUED).
func (o *OrchestratorService) UpdateTask(id string, updates domain.Task) (domain.Task, error) {
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: %w", err)
	}
	if updates.Instruction != "" {
		task.Instruction = updates.Instruction
	}
	if updates.TargetFile != "" {
		task.TargetFile = updates.TargetFile
	}
	if err := o.validateWorkspaceTask(task); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: %w", err)
	}
	if updates.ProviderName != "" {
		task.ProviderName = updates.ProviderName
	}
	if updates.ModelID != "" {
		task.ModelID = updates.ModelID
	}
	if updates.ProviderHint != "" {
		task.ProviderHint = updates.ProviderHint
	}
	if updates.Priority != 0 {
		task.Priority = updates.Priority
	}
	if updates.Tags != nil {
		task.Tags = updates.Tags
	}
	if updates.Status == domain.StatusQueued {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: use promote task to transition into %s", domain.StatusQueued)
	}
	if updates.Status != "" &&
		(updates.Status == domain.StatusDraft ||
			updates.Status == domain.StatusBacklog) {
		task.Status = updates.Status
	}
	task.UpdatedAt = time.Now()
	if writer, ok := o.repo.(ports.TaskUpdateEventWriter); ok {
		err = writer.UpdateWithStatusEvent(o.dbCtx(), task)
	} else {
		err = o.repo.Update(o.dbCtx(), task)
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: %w", err)
	}
	o.emit(task.ID, task.Status)
	return task, nil
}
