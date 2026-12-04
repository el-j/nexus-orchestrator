package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// TaskUpdateEventWriter atomically updates a task and records the legacy
// status notification, including when the status itself does not change.
type TaskUpdateEventWriter interface {
	UpdateWithStatusEvent(context.Context, domain.Task) error
}
