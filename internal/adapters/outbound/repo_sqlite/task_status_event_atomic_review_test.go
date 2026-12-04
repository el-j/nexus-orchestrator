package repo_sqlite_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

func TestFailedOutputRollsBackStatusEventAndRetention(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "1")
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	task := newTask("atomic-output", domain.StatusProcessing, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DB().Exec(`CREATE TRIGGER reject_review_output BEFORE INSERT ON task_outputs
		BEGIN SELECT RAISE(ABORT, 'injected output failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteWithOutput(ctx, snapshot(task.ID, "result")); err == nil {
		t.Fatal("completion succeeded despite failed output write")
	}
	task, err := repo.GetByID(ctx, task.ID)
	if err != nil || task.Status != domain.StatusProcessing {
		t.Fatalf("status after rollback: %+v, %v", task, err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil || replay.Gap || len(replay.Events) != 1 ||
		replay.Events[0].ID != 1 || replay.Events[0].Status != domain.StatusProcessing {
		t.Fatalf("event/retention after rollback: %+v, %v", replay, err)
	}
}
