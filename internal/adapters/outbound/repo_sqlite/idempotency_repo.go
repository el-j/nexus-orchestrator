package repo_sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

const idempotencyColumns = "operation, request_sha256, task_id, result_json"

type sqlExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// FindIdempotency returns a live record. An expired record is removed before
// lookup, so the same key can safely be used as a new request.
func (r *Repository) FindIdempotency(ctx context.Context, key string) (ports.IdempotencyRecord, error) {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM task_idempotency WHERE key = ? AND expires_at <= ?`, key, time.Now().UnixMilli()); err != nil {
		return ports.IdempotencyRecord{}, fmt.Errorf("sqlite: delete expired idempotency key: %w", err)
	}
	return readIdempotency(ctx, r.db, key)
}

// SaveTaskWithIdempotency persists a submitted task and its key in one
// transaction. replayed is true when the key already names the same request.
func (r *Repository) SaveTaskWithIdempotency(
	ctx context.Context,
	task domain.Task,
	operation, key, requestSHA256 string,
	expiresAt time.Time,
) (ports.IdempotencyRecord, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: begin idempotent task save: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM task_idempotency WHERE key = ? AND expires_at <= ?`, key, time.Now().UnixMilli()); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: expire idempotency key: %w", err)
	}
	if existing, readErr := readIdempotency(ctx, tx, key); readErr == nil {
		if existing.Operation != operation || existing.RequestSHA256 != requestSHA256 {
			return ports.IdempotencyRecord{}, false, domain.ErrIdempotencyConflict
		}
		return existing, true, nil
	} else if !errors.Is(readErr, domain.ErrNotFound) {
		return ports.IdempotencyRecord{}, false, readErr
	}

	if err := insertTask(ctx, tx, task); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: save idempotent task: %w", err)
	}
	record := ports.IdempotencyRecord{
		Operation:     operation,
		RequestSHA256: requestSHA256,
		TaskID:        task.ID,
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO task_idempotency (key, operation, request_sha256, task_id, result_json, expires_at) VALUES (?, ?, ?, ?, '', ?)`,
		key, operation, requestSHA256, task.ID, expiresAt.UnixMilli(),
	); err != nil {
		_ = tx.Rollback()
		if existing, replay, conflictErr := r.readIdempotencyAfterConflict(ctx, key, operation, requestSHA256); replay || conflictErr != nil {
			return existing, replay, conflictErr
		}
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: save idempotency key: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: commit idempotent task save: %w", err)
	}
	return record, false, nil
}

// PromoteWithIdempotency atomically queues a task and records the promotion
// result. Repeated calls with the same key replay the stored result even after
// the task is no longer promotable.
func (r *Repository) PromoteWithIdempotency(
	ctx context.Context,
	taskID, expectedStatus, key, requestSHA256, resultJSON string,
	expiresAt time.Time,
) (ports.IdempotencyRecord, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: begin idempotent promotion: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM task_idempotency WHERE key = ? AND expires_at <= ?`, key, time.Now().UnixMilli()); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: expire idempotency key: %w", err)
	}
	if existing, readErr := readIdempotency(ctx, tx, key); readErr == nil {
		if existing.Operation != "promote" || existing.RequestSHA256 != requestSHA256 {
			return ports.IdempotencyRecord{}, false, domain.ErrIdempotencyConflict
		}
		return existing, true, nil
	} else if !errors.Is(readErr, domain.ErrNotFound) {
		return ports.IdempotencyRecord{}, false, readErr
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
		string(domain.StatusQueued), time.Now().UnixMilli(), taskID, expectedStatus,
	)
	if err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: promote task: %w", err)
	}
	if affected(res) == 0 {
		var current string
		if scanErr := tx.QueryRowContext(ctx, `SELECT status FROM tasks WHERE id = ?`, taskID).Scan(&current); errors.Is(scanErr, sql.ErrNoRows) {
			return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: promote task: %w", domain.ErrNotFound)
		} else if scanErr != nil {
			return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: read task status during promotion: %w", scanErr)
		}
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: promote task: task state changed during promotion (status %s)", current)
	}

	record := ports.IdempotencyRecord{
		Operation:     "promote",
		RequestSHA256: requestSHA256,
		TaskID:        taskID,
		ResultJSON:    resultJSON,
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO task_idempotency (key, operation, request_sha256, task_id, result_json, expires_at) VALUES (?, 'promote', ?, ?, ?, ?)`,
		key, requestSHA256, taskID, resultJSON, expiresAt.UnixMilli(),
	); err != nil {
		_ = tx.Rollback()
		if existing, replay, conflictErr := r.readIdempotencyAfterConflict(ctx, key, "promote", requestSHA256); replay || conflictErr != nil {
			return existing, replay, conflictErr
		}
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: save promotion idempotency key: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("sqlite: commit idempotent promotion: %w", err)
	}
	return record, false, nil
}

// GetTaskByIdempotencyKey resolves a live daemon-wide key to its task.
func (r *Repository) GetTaskByIdempotencyKey(ctx context.Context, key string) (domain.Task, error) {
	record, err := r.FindIdempotency(ctx, key)
	if err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: find task by idempotency key: %w", err)
	}
	task, err := r.GetByID(ctx, record.TaskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: get task by idempotency key: %w", err)
	}
	return task, nil
}

// CleanupExpiredIdempotency removes all keys whose retention window has ended.
func (r *Repository) CleanupExpiredIdempotency(ctx context.Context, now time.Time) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM task_idempotency WHERE expires_at <= ?`, now.UnixMilli()); err != nil {
		return fmt.Errorf("sqlite: cleanup idempotency keys: %w", err)
	}
	return nil
}

// readIdempotency reads the durable record for key without applying expiry.
func readIdempotency(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, key string) (ports.IdempotencyRecord, error) {
	var record ports.IdempotencyRecord
	err := q.QueryRowContext(ctx, `SELECT `+idempotencyColumns+` FROM task_idempotency WHERE key = ?`, key).
		Scan(&record.Operation, &record.RequestSHA256, &record.TaskID, &record.ResultJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return ports.IdempotencyRecord{}, fmt.Errorf("sqlite: idempotency key: %w", domain.ErrNotFound)
	}
	if err != nil {
		return ports.IdempotencyRecord{}, fmt.Errorf("sqlite: read idempotency key: %w", err)
	}
	return record, nil
}

// readIdempotencyAfterConflict resolves a concurrent unique-key insert.
func (r *Repository) readIdempotencyAfterConflict(
	ctx context.Context,
	key, operation, requestSHA256 string,
) (ports.IdempotencyRecord, bool, error) {
	record, err := r.FindIdempotency(ctx, key)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ports.IdempotencyRecord{}, false, nil
		}
		return ports.IdempotencyRecord{}, false, err
	}
	if record.Operation != operation || record.RequestSHA256 != requestSHA256 {
		return ports.IdempotencyRecord{}, false, domain.ErrIdempotencyConflict
	}
	return record, true, nil
}

// insertTask inserts a task through either a repository or transaction executor.
func insertTask(ctx context.Context, exec sqlExecutor, t domain.Task) error {
	ctxJSON := marshal(t.ContextFiles)
	tagsJSON := marshalTags(t.Tags)
	depsJSON := marshalTags(t.DependsOn)
	_, err := exec.ExecContext(ctx,
		`INSERT INTO tasks (`+taskColumns+`)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.ProjectPath, t.TargetFile, t.Instruction,
		string(ctxJSON), string(t.Status),
		t.CreatedAt.UnixMilli(), t.UpdatedAt.UnixMilli(),
		t.Logs, t.ModelID, t.ProviderHint, string(t.Command),
		t.ProviderName, t.Priority, string(tagsJSON), t.RetryCount, t.AISessionID,
		t.VerificationCommand, t.MaxCorrectionTurns, t.VerificationOutput,
		t.Role, t.Agentic, t.MaxAgentTurns, waitMillis(t.WaitUntil), string(depsJSON), t.CaptureOutput,
	)
	if err != nil {
		return fmt.Errorf("sqlite: insert task: %w", err)
	}
	return nil
}
