// Package repo_sqlite implements the TaskRepository and SessionRepository
// ports using SQLite via mattn/go-sqlite3.
package repo_sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"

	_ "github.com/mattn/go-sqlite3" // register the sqlite3 driver via its init() side-effect
)

// Repository implements ports.TaskRepository using a local SQLite database.
type Repository struct {
	db *sql.DB
}

// openDatabase opens the database handle; tests replace it to make opening fail.
var openDatabase = sql.Open

// New opens (or creates) a SQLite database at the given path and runs migrations.
func New(dbPath string) (*Repository, error) {
	db, err := openDatabase("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
	} {
		if _, err := db.ExecContext(context.Background(), pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite: %s: %w", pragma, err)
		}
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := configureStatusEventRetention(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	repo := &Repository{db: db}
	// Housekeeping only: a lookup also removes an expired key, so a failure here is harmless.
	_ = repo.CleanupExpiredIdempotency(context.Background(), time.Now())
	return repo, nil
}

const taskColumns = `id, project_path, target_file, instruction, context_files, status, created_at, updated_at, logs, model_id, provider_hint, command, provider_name, priority, tags, retry_count, ai_session_id, verification_command, max_correction_turns, verification_output, role, agentic, max_agent_turns, wait_until, depends_on, capture_output`

// Save inserts a new Task record.
func (r *Repository) Save(ctx context.Context, t domain.Task) error {
	t.ProjectPath = filepath.Clean(t.ProjectPath)
	ctxJSON := marshal(t.ContextFiles)
	tagsJSON := marshalTags(t.Tags)
	depsJSON := marshalTags(t.DependsOn)
	_, err := r.db.ExecContext(ctx,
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

// GetByID retrieves a single task by its ID.
// Returns domain.ErrNotFound when no row matches.
func (r *Repository) GetByID(ctx context.Context, id string) (domain.Task, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Task{}, fmt.Errorf("sqlite: get task: %w", domain.ErrNotFound)
	}
	return t, err
}

// GetPending returns all tasks in QUEUED or PROCESSING state.
func (r *Repository) GetPending(ctx context.Context) ([]domain.Task, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status IN ('QUEUED','PROCESSING','WAITING') ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query pending: %w", err)
	}
	defer rows.Close()

	return collectTasks(rows)
}

// ClaimNextQueued atomically claims the oldest queued task whose dependencies are all COMPLETED
// and marks it PROCESSING.
func (r *Repository) ClaimNextQueued(ctx context.Context) (domain.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: begin claim next queued: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	rows, err := tx.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'QUEUED' ORDER BY created_at ASC`,
	)
	if err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: claim next queued: %w", err)
	}
	candidates, _ := collectTasks(rows)
	_ = rows.Close()

	var task domain.Task
	found := false
	for _, cand := range candidates {
		if depsSatisfied(ctx, tx, cand.DependsOn) {
			task = cand
			found = true
			break
		}
	}
	if !found {
		return domain.Task{}, fmt.Errorf("sqlite: claim next queued: %w", domain.ErrNotFound)
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = 'QUEUED'`,
		string(domain.StatusProcessing), time.Now().UnixMilli(), task.ID,
	)
	if err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: claim next queued: %w", err)
	}
	n := affected(res)
	if n == 0 {
		return domain.Task{}, fmt.Errorf("sqlite: claim next queued: %w", domain.ErrNotFound)
	}
	if err := tx.Commit(); err != nil {
		return domain.Task{}, fmt.Errorf("sqlite: claim next queued commit: %w", err)
	}
	task.Status = domain.StatusProcessing
	task.UpdatedAt = time.Now()
	return task, nil
}

// depsSatisfied reports whether every task ID in deps exists with status COMPLETED.
func depsSatisfied(ctx context.Context, tx *sql.Tx, deps []string) bool {
	for _, id := range deps {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM tasks WHERE id = ?`, id).Scan(&status); err != nil {
			return false
		}
		if normalizeStatus(status) != domain.StatusCompleted {
			return false
		}
	}
	return true
}

// UpdateStatus changes the status of a task identified by id.
func (r *Repository) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?`,
		string(status), time.Now().UnixMilli(), id,
	)
	if err != nil {
		return fmt.Errorf("sqlite: update status: %w", err)
	}
	n := affected(res)
	if n == 0 {
		return fmt.Errorf("sqlite: update status: %w", domain.ErrNotFound)
	}
	return nil
}

// UpdateStatusIfCurrent changes the status only when the current status matches from.
func (r *Repository) UpdateStatusIfCurrent(ctx context.Context, id string, from, to domain.TaskStatus) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?`,
		string(to), time.Now().UnixMilli(), id, string(from),
	)
	if err != nil {
		return false, fmt.Errorf("sqlite: update status if current: %w", err)
	}
	n := affected(res)
	return n == 1, nil
}

// UpdateLogs replaces the logs field for the task identified by id.
func (r *Repository) UpdateLogs(ctx context.Context, id, logs string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE tasks SET logs = ?, updated_at = ? WHERE id = ?`,
		logs, time.Now().UnixMilli(), id,
	)
	if err != nil {
		return fmt.Errorf("sqlite: update logs: %w", err)
	}
	n := affected(res)
	if n == 0 {
		return fmt.Errorf("sqlite: update logs: %w", domain.ErrNotFound)
	}
	return nil
}

// GetAll returns every task, ordered by creation time descending.
func (r *Repository) GetAll(ctx context.Context) ([]domain.Task, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query all tasks: %w", err)
	}
	defer rows.Close()

	return collectTasks(rows)
}

// GetByProjectPath returns all tasks for the given project path, ordered by creation time descending.
func (r *Repository) GetByProjectPath(ctx context.Context, projectPath string) ([]domain.Task, error) {
	projectPath = filepath.Clean(projectPath)
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE project_path = ? ORDER BY created_at DESC`,
		projectPath,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query by project path: %w", err)
	}
	defer rows.Close()

	return collectTasks(rows)
}

// GetByProjectPathAndStatus returns tasks for a project filtered by one or more statuses,
// ordered by priority ASC then created_at ASC. Returns an empty slice (not an error) if none match.
func (r *Repository) GetByProjectPathAndStatus(ctx context.Context, projectPath string, statuses ...domain.TaskStatus) ([]domain.Task, error) {
	if len(statuses) == 0 {
		return []domain.Task{}, nil
	}
	projectPath = filepath.Clean(projectPath)
	placeholders := make([]string, len(statuses))
	args := make([]interface{}, 0, 1+len(statuses))
	args = append(args, projectPath)
	for i, s := range statuses {
		placeholders[i] = "?"
		args = append(args, string(s))
	}
	// Only "?" placeholders are interpolated; every status is bound via args.
	query := fmt.Sprintf( //nolint:gosec // G201: no user input in the SQL text
		`SELECT `+taskColumns+` FROM tasks WHERE project_path = ? AND status IN (%s) ORDER BY priority ASC, created_at ASC`,
		strings.Join(placeholders, ","),
	)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query by project path and status: %w", err)
	}
	defer rows.Close()
	return collectTasks(rows)
}

// Update persists changes to an existing task's mutable fields.
// Returns domain.ErrNotFound if no row with t.ID exists.
func (r *Repository) Update(ctx context.Context, t domain.Task) error {
	return updateTask(ctx, r.db, t)
}

// Close releases the underlying database connection.
func (r *Repository) Close() error { return r.db.Close() }

// GetTasksBySessionID returns all tasks claimed by the given AI session, ordered by creation time descending.
func (r *Repository) GetTasksBySessionID(ctx context.Context, sessionID string) ([]domain.Task, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE ai_session_id = ? ORDER BY created_at DESC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query tasks by session id: %w", err)
	}
	defer rows.Close()

	return collectTasks(rows)
}

// GetStaleProcessing returns tasks in PROCESSING status that haven't been updated for the threshold duration.
func (r *Repository) GetStaleProcessing(ctx context.Context, threshold time.Duration) ([]domain.Task, error) {
	cutoff := time.Now().Add(-threshold).UnixMilli()
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE status = 'PROCESSING' AND updated_at < ? ORDER BY updated_at ASC`,
		cutoff,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite: query stale processing: %w", err)
	}
	defer rows.Close()

	return collectTasks(rows)
}
