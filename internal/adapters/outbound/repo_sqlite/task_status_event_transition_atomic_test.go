package repo_sqlite_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

func TestUpdateStatusIfDifferentRollsBackWhenEventInsertFails(t *testing.T) {
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	task := newTask("failure", domain.StatusProcessing, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DB().Exec(`CREATE TRIGGER reject_durable_status BEFORE INSERT ON task_status_events
		BEGIN SELECT RAISE(ABORT, 'event write failed'); END`); err != nil {
		t.Fatal(err)
	}
	changed, err := repo.UpdateStatusIfDifferent(ctx, task.ID, domain.StatusCompleted)
	if err == nil || changed {
		t.Fatalf("status transition = %v, %v; want rolled-back failure", changed, err)
	}
	got, err := repo.GetByID(ctx, task.ID)
	if err != nil || got.Status != domain.StatusProcessing {
		t.Fatalf("task after rollback = %+v, %v", got, err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil || len(replay.Events) != 1 || replay.Events[0].ID != 1 ||
		replay.Events[0].Status != domain.StatusProcessing {
		t.Fatalf("events after rollback = %+v, %v", replay, err)
	}
}
