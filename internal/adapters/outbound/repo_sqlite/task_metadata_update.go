package repo_sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type taskUpdateExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// updateTask writes the shared task fields using either a database or transaction.
func updateTask(ctx context.Context, exec taskUpdateExecutor, task domain.Task) error {
	task.UpdatedAt = time.Now()
	tagsJSON := []byte("[]")
	if len(task.Tags) > 0 {
		if b, err := json.Marshal(task.Tags); err == nil {
			tagsJSON = b
		}
	}
	depsJSON := marshalTags(task.DependsOn)
	res, err := exec.ExecContext(ctx,
		`UPDATE tasks SET instruction=?, target_file=?, provider_name=?, model_id=?, priority=?, tags=?, status=?, retry_count=?, ai_session_id=?, verification_command=?, max_correction_turns=?, verification_output=?, wait_until=?, depends_on=?, capture_output=?, updated_at=? WHERE id=?`,
		task.Instruction, task.TargetFile, task.ProviderName, task.ModelID, task.Priority, string(tagsJSON),
		string(task.Status), task.RetryCount, task.AISessionID, task.VerificationCommand, task.MaxCorrectionTurns,
		task.VerificationOutput, waitMillis(task.WaitUntil), string(depsJSON), task.CaptureOutput, task.UpdatedAt.UnixMilli(), task.ID)
	if err != nil {
		return fmt.Errorf("sqlite: update task: %w", err)
	}
	if affected(res) == 0 {
		return fmt.Errorf("sqlite: update task: %w", domain.ErrNotFound)
	}
	return nil
}

// UpdateWithStatusEvent persists the old live-update notification atomically
// with the task edit. The write lock is acquired by the conditional insert
// before the update, preventing concurrent writers from changing the status
// between the comparison and the update.
func (r *Repository) UpdateWithStatusEvent(ctx context.Context, task domain.Task) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlite: begin task update event: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// If the status actually changes, the existing task trigger records that
	// change instead. This insert handles only the unchanged-status case.
	result, err := tx.ExecContext(ctx, `INSERT INTO task_status_events (task_id, status, created_at)
		SELECT id, status, CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER)
		FROM tasks WHERE id = ? AND status IS ?`, task.ID, string(task.Status))
	if err != nil {
		return fmt.Errorf("sqlite: record task update event: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite: count task update events: %w", err)
	}
	if err := updateTask(ctx, tx, task); err != nil {
		return err
	}
	if inserted != 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM task_status_events WHERE created_at <
			CAST((julianday('now') - 2440587.5) * 86400000 AS INTEGER) -
			(SELECT retention_millis FROM task_status_event_config WHERE id = 1)`); err != nil {
			return fmt.Errorf("sqlite: prune expired task update events: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM task_status_events WHERE id NOT IN (
			SELECT id FROM task_status_events ORDER BY id DESC
			LIMIT (SELECT max_events FROM task_status_event_config WHERE id = 1))`); err != nil {
			return fmt.Errorf("sqlite: bound task update events: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite: commit task update event: %w", err)
	}
	return nil
}

var _ ports.TaskUpdateEventWriter = (*Repository)(nil)
