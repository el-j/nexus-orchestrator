package repo_sqlite_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type metadataEventWriter interface {
	UpdateWithStatusEvent(context.Context, domain.Task) error
}

func TestMetadataEventWriterRecordsAndBoundsEvents(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "2")
	repo := newTestRepo(t)
	defer repo.Close()
	writer, ok := ports.TaskRepository(repo).(metadataEventWriter)
	if !ok {
		t.Fatal("SQLite repository cannot atomically record metadata notifications")
	}
	ctx := context.Background()
	task := newTask("metadata", domain.StatusDraft, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	task.Instruction = "edited"
	if err := writer.UpdateWithStatusEvent(ctx, task); err != nil {
		t.Fatal(err)
	}
	task.Status = domain.StatusBacklog
	if err := writer.UpdateWithStatusEvent(ctx, task); err != nil {
		t.Fatal(err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil || !replay.Gap || len(replay.Events) != 2 ||
		replay.Events[0].ID != 2 || replay.Events[0].Status != domain.StatusDraft ||
		replay.Events[1].ID != 3 || replay.Events[1].Status != domain.StatusBacklog {
		t.Fatalf("retained events after metadata and status updates = %+v, %v", replay, err)
	}
}

func TestMetadataEventWriterRollsBackOnFailure(t *testing.T) {
	for _, failure := range []struct {
		name, trigger string
	}{
		{"event insert", `CREATE TRIGGER reject_metadata_event BEFORE INSERT ON task_status_events
			BEGIN SELECT RAISE(ABORT, 'event write failed'); END`},
		{"task update", `CREATE TRIGGER reject_metadata_update BEFORE UPDATE ON tasks
			BEGIN SELECT RAISE(ABORT, 'task write failed'); END`},
	} {
		t.Run(failure.name, func(t *testing.T) {
			repo := newTestRepo(t)
			defer repo.Close()
			writer, ok := ports.TaskRepository(repo).(metadataEventWriter)
			if !ok {
				t.Fatal("SQLite repository cannot atomically record metadata notifications")
			}
			ctx := context.Background()
			task := newTask("rollback", domain.StatusDraft, time.Now())
			if err := repo.Save(ctx, task); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.DB().Exec(failure.trigger); err != nil {
				t.Fatal(err)
			}
			task.Instruction = "must roll back"
			if err := writer.UpdateWithStatusEvent(ctx, task); err == nil {
				t.Fatal("failed transaction unexpectedly succeeded")
			}
			got, err := repo.GetByID(ctx, task.ID)
			if err != nil || got.Instruction == task.Instruction {
				t.Fatalf("metadata committed on failure: %+v, %v", got, err)
			}
			events, err := repo.ReplayTaskEvents(ctx, 0)
			if err != nil || len(events.Events) != 1 || events.LatestID != 1 {
				t.Fatalf("event committed on failure: %+v, %v", events, err)
			}
		})
	}
}
