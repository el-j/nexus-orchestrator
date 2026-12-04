package repo_sqlite

import (
	"context"
	"fmt"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// UpdateStatusIfDifferent writes a status only when it represents a transition.
// SQLite's status-event trigger records the transition in the same statement.
func (r *Repository) UpdateStatusIfDifferent(ctx context.Context, id string, status domain.TaskStatus) (bool, error) {
	result, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status IS NOT ?`,
		string(status), time.Now().UnixMilli(), id, string(status))
	if err != nil {
		return false, fmt.Errorf("sqlite: update status if different: %w", err)
	}
	return affected(result) == 1, nil
}

var _ ports.TaskStatusTransitionWriter = (*Repository)(nil)
