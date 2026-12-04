package repo_sqlite_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

func TestUpdateStatusIfDifferentDoesNotCreateNoopEvent(t *testing.T) {
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	task := newTask("same-status", domain.StatusFailed, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	changed, err := repo.UpdateStatusIfDifferent(ctx, task.ID, domain.StatusFailed)
	if err != nil || changed {
		t.Fatalf("same status should not transition: %v, %v", changed, err)
	}
	changed, err = repo.UpdateStatusIfDifferent(ctx, task.ID, domain.StatusCompleted)
	if err != nil || !changed {
		t.Fatalf("different status should transition: %v, %v", changed, err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil || len(replay.Events) != 2 || replay.Events[1].ID != 2 ||
		replay.Events[1].Status != domain.StatusCompleted {
		t.Fatalf("status history = %+v, %v", replay, err)
	}
}
