package repo_sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"nexus-orchestrator/internal/core/domain"
)

// CompleteWithOutput atomically stores a task's immutable result snapshot and
// transitions its PROCESSING row to COMPLETED.
func (r *Repository) CompleteWithOutput(ctx context.Context, output domain.TaskOutput) error {
	if output.TaskID == "" || output.Version != 1 {
		return fmt.Errorf("sqlite: complete with output: invalid snapshot metadata")
	}
	if !utf8.ValidString(output.Content) {
		return fmt.Errorf("sqlite: complete with output: %w", domain.ErrTaskOutputInvalidUTF8)
	}
	if len(output.Content) > domain.MaxTaskOutputBytes {
		return fmt.Errorf("sqlite: complete with output: %w", domain.ErrTaskOutputTooLarge)
	}
	digest := sha256.Sum256([]byte(output.Content))
	if output.ByteLength != len(output.Content) || output.SHA256 != hex.EncodeToString(digest[:]) {
		return fmt.Errorf("sqlite: complete with output: invalid snapshot digest or byte length")
	}
	if output.CapturedAt.IsZero() {
		output.CapturedAt = time.Now().UTC()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sqlite: begin output completion: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
		string(domain.StatusCompleted), time.Now().UnixMilli(), output.TaskID, string(domain.StatusProcessing))
	if err != nil {
		return fmt.Errorf("sqlite: set completed with output: %w", err)
	}
	if affected(res) != 1 {
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM tasks WHERE id = ?`, output.TaskID).Scan(&exists)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("sqlite: complete with output: %w", domain.ErrNotFound)
		case err != nil:
			return fmt.Errorf("sqlite: check task before output completion: %w", err)
		default:
			return fmt.Errorf("sqlite: complete with output: %w", domain.ErrTaskStateChanged)
		}
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO task_outputs (task_id, version, content, byte_length, sha256, captured_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		output.TaskID, output.Version, output.Content, output.ByteLength, output.SHA256, output.CapturedAt.UTC().UnixMilli())
	if err != nil {
		return fmt.Errorf("sqlite: insert task output: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("sqlite: commit output completion: %w", err)
	}
	return nil
}

// GetTaskOutput returns the stored snapshot after validating its recorded
// length, UTF-8 encoding, version and digest.
func (r *Repository) GetTaskOutput(ctx context.Context, taskID string) (domain.TaskOutput, error) {
	var out domain.TaskOutput
	var capturedAt int64
	err := r.db.QueryRowContext(ctx,
		`SELECT task_id, version, content, byte_length, sha256, captured_at
		 FROM task_outputs WHERE task_id = ?`, taskID,
	).Scan(&out.TaskID, &out.Version, &out.Content, &out.ByteLength, &out.SHA256, &capturedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TaskOutput{}, fmt.Errorf("sqlite: get task output: %w", domain.ErrTaskOutputUnavailable)
	}
	if err != nil {
		return domain.TaskOutput{}, fmt.Errorf("sqlite: get task output: %w", err)
	}
	out.CapturedAt = time.UnixMilli(capturedAt).UTC()
	digest := sha256.Sum256([]byte(out.Content))
	if out.Version != 1 || !utf8.ValidString(out.Content) ||
		out.ByteLength != len(out.Content) || out.ByteLength > domain.MaxTaskOutputBytes ||
		out.SHA256 != hex.EncodeToString(digest[:]) {
		return domain.TaskOutput{}, fmt.Errorf("sqlite: get task output: %w", domain.ErrTaskOutputStorage)
	}
	return out, nil
}
