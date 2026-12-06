package repo_sqlite_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func TestMigrationCreatesDurableTaskOutputSnapshotTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.db")
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	err = db.QueryRowContext(context.Background(),
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'task_outputs'`).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatal("migration did not create task_outputs")
		}
		t.Fatal(err)
	}
	if name != "task_outputs" {
		t.Fatalf("table name = %q", name)
	}
}

func TestLegacyTaskMigrationDefaultsCaptureOutputOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`CREATE TABLE tasks (
		id TEXT PRIMARY KEY, project_path TEXT NOT NULL, target_file TEXT NOT NULL,
		instruction TEXT NOT NULL, context_files TEXT NOT NULL DEFAULT '[]',
		status TEXT NOT NULL DEFAULT 'QUEUED', created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL, logs TEXT NOT NULL DEFAULT ''
	)`)
	if err != nil {
		_ = legacy.Close()
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`INSERT INTO tasks
		(id, project_path, target_file, instruction, status, created_at, updated_at)
		VALUES ('legacy-task', '/legacy', '', 'old task', 'COMPLETED', 1, 1)`); err != nil {
		_ = legacy.Close()
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}

	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	task, err := repo.GetByID(context.Background(), "legacy-task")
	if err != nil {
		t.Fatal(err)
	}
	if task.CaptureOutput {
		t.Fatal("legacy task unexpectedly opted in to output capture")
	}
}

func TestCompleteWithOutputAtomicallyPersistsSnapshotAndStatus(t *testing.T) {
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "atomic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	ctx := context.Background()
	task := domain.Task{ID: "atomic-task", Status: domain.StatusProcessing, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}

	output := snapshot(task.ID, "exact output")
	if err := repo.CompleteWithOutput(ctx, output); err != nil {
		t.Fatalf("CompleteWithOutput: %v", err)
	}
	gotTask, err := repo.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotOutput, err := repo.GetTaskOutput(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotTask.Status != domain.StatusCompleted || gotOutput != output {
		t.Fatalf("status/output = %s/%+v, want COMPLETED/%+v", gotTask.Status, gotOutput, output)
	}

	// A second completion cannot replace the original immutable snapshot.
	replacement := snapshot(task.ID, "replacement")
	if err := repo.CompleteWithOutput(ctx, replacement); !errors.Is(err, domain.ErrTaskStateChanged) {
		t.Fatalf("second completion error = %v, want task state changed", err)
	}
	gotOutput, err = repo.GetTaskOutput(ctx, task.ID)
	if err != nil || gotOutput.Content != output.Content {
		t.Fatalf("snapshot was changed: %+v, %v", gotOutput, err)
	}
}

func TestCompleteWithOutputRollsBackStatusWhenSnapshotWriteFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollback.db")
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	ctx := context.Background()
	task := domain.Task{ID: "rollback-task", Status: domain.StatusProcessing, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER reject_task_output BEFORE INSERT ON task_outputs
		BEGIN SELECT RAISE(FAIL, 'injected output write failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteWithOutput(ctx, snapshot(task.ID, "exact output")); err == nil {
		t.Fatal("CompleteWithOutput succeeded despite the injected storage failure")
	}
	got, err := repo.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusProcessing {
		t.Fatalf("task status = %s after rollback, want PROCESSING", got.Status)
	}
	if _, err := repo.GetTaskOutput(ctx, task.ID); !errors.Is(err, domain.ErrTaskOutputUnavailable) {
		t.Fatalf("GetTaskOutput error = %v, want output unavailable", err)
	}
}

func snapshot(taskID, content string) domain.TaskOutput {
	sum := sha256.Sum256([]byte(content))
	return domain.TaskOutput{
		TaskID: taskID, Version: 1, Content: content, ByteLength: len(content),
		SHA256: hex.EncodeToString(sum[:]), CapturedAt: time.Now().UTC().Truncate(time.Millisecond),
	}
}
