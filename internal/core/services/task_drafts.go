package services

import (
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// CreateDraft creates a task with StatusDraft without entering the execution queue.
func (o *OrchestratorService) CreateDraft(task domain.Task) (string, error) {
	if err := o.validateWorkspaceTask(task); err != nil {
		return "", fmt.Errorf("orchestrator: create draft: %w", err)
	}
	if task.Instruction == "" {
		return "", fmt.Errorf("orchestrator: create draft: instruction is required")
	}
	if task.ProjectPath == "" {
		return "", fmt.Errorf("orchestrator: create draft: project path is required")
	}
	if err := o.validateOutputCapture(task); err != nil {
		return "", fmt.Errorf("orchestrator: create draft: %w", err)
	}
	// Normalize ProjectPath to an absolute, cleaned path.
	if abs, absErr := filepath.Abs(task.ProjectPath); absErr == nil {
		task.ProjectPath = filepath.Clean(abs)
	}
	o.applySessionPreference(o.dbCtx(), &task)
	task.ID = uuid.NewString()
	task.Status = domain.StatusDraft
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	if task.Priority == 0 {
		task.Priority = 2
	}
	if err := o.repo.Save(o.dbCtx(), task); err != nil {
		return "", fmt.Errorf("orchestrator: create draft: %w", err)
	}
	o.emit(task.ID, domain.StatusDraft)
	return task.ID, nil
}

// GetBacklog returns DRAFT and BACKLOG tasks for the given project.
// If projectPath is empty, returns all DRAFT and BACKLOG tasks across all projects.
func (o *OrchestratorService) GetBacklog(projectPath string) ([]domain.Task, error) {
	if projectPath == "" {
		all, err := o.repo.GetAll(o.dbCtx())
		if err != nil {
			return nil, fmt.Errorf("orchestrator: get backlog: %w", err)
		}
		backlog := []domain.Task{}
		for _, t := range all {
			if t.Status == domain.StatusDraft || t.Status == domain.StatusBacklog {
				backlog = append(backlog, t)
			}
		}
		return backlog, nil
	}
	tasks, err := o.repo.GetByProjectPathAndStatus(o.dbCtx(), projectPath, domain.StatusDraft, domain.StatusBacklog)
	if err != nil {
		return nil, fmt.Errorf("orchestrator: get backlog: %w", err)
	}
	return tasks, nil
}

// PromoteTask transitions a DRAFT, BACKLOG, FAILED or CANCELLED task to QUEUED and enqueues it; a failed
// task is promoted again to retry it, possibly on another provider.
func (o *OrchestratorService) PromoteTask(id string) (ports.PromoteResult, error) {
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateWorkspaceTask(task); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	switch task.Status {
	case domain.StatusDraft, domain.StatusBacklog, domain.StatusFailed, domain.StatusCancelled:
	default:
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: cannot promote task with status %s", task.Status)
	}
	if err := o.validateOutputCapture(task); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	// Soft pre-flight: check provider availability (no DB side effects)
	var warning string
	if provErr := o.selectProviderForTaskDryRun(task); provErr != nil {
		warning = fmt.Sprintf("no active provider available (%s); task will execute when a provider comes online", provErr.Error())
	}
	ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, task.Status, domain.StatusQueued)
	if err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if !ok {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: task state changed during promotion")
	}
	o.signalWorker()
	o.emit(task.ID, domain.StatusQueued)
	return ports.PromoteResult{Promoted: true, Warning: warning}, nil
}

// selectProviderForTaskDryRun checks provider availability without mutating task state.
func (o *OrchestratorService) selectProviderForTaskDryRun(task domain.Task) error {
	if task.ProviderName != "" {
		if _, ok := o.discovery.GetClientByName(task.ProviderName); ok {
			return nil
		}
		return fmt.Errorf("provider %q not found or not active", task.ProviderName)
	}
	_, err := o.discovery.FindForModel(task.ModelID, task.ProviderHint)
	return err
}
