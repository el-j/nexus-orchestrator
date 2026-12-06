package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// TaskStatusTransitionWriter reports whether a durable status actually changed.
// The status update and any corresponding journal entry must commit atomically.
type TaskStatusTransitionWriter interface {
	UpdateStatusIfDifferent(ctx context.Context, id string, status domain.TaskStatus) (bool, error)
}
