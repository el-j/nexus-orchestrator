package repo_sqlite_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestForeignStatusCannotMasqueradeAsChunk(t *testing.T) {
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	if err := repo.Save(ctx, newTask("foreign-status", domain.TaskStatus("chunk"), time.Now())); err != nil {
		t.Fatal(err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil || len(replay.Events) != 1 {
		t.Fatalf("replay = %+v, %v", replay, err)
	}
	event := replay.Events[0]
	if event.ID != 1 || event.Type == ports.EventTaskChunk || event.Type == ports.EventTaskRestart {
		t.Fatalf("persisted status is not distinguishable from progress: %+v", event)
	}
}
