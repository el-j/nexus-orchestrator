package services

import (
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// SetWorkspaces enables workspace confinement for project initialization.
func (b *BrainServiceImpl) SetWorkspaces(policy ports.WorkspacePolicy) {
	b.workspaces = policy
}

// validateWorkspaceTask applies the optional workspace policy to a task.
func (o *OrchestratorService) validateWorkspaceTask(task domain.Task) error {
	if o.workspaces == nil {
		return nil
	}
	project, err := o.workspaces.Resolve("", task.ProjectPath)
	if err != nil {
		return fmt.Errorf("orchestrator: resolve workspace: %w: %w", domain.ErrPathNotAllowed, err)
	}
	for _, file := range append([]string{task.TargetFile}, task.ContextFiles...) {
		if file != "" {
			if err := o.workspaces.ValidateChild(project, file); err != nil {
				return fmt.Errorf("orchestrator: validate workspace file: %w: %w", domain.ErrPathNotAllowed, err)
			}
		}
	}
	return nil
}
