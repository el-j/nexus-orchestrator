package repo_sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func TestMetadataWriteAfterConcurrentStatusChangeRecordsOneTransition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stale-task.db")
	first, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	task := newTask("stale", domain.StatusDraft, time.Now())
	if err := first.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := second.UpdateStatus(ctx, task.ID, domain.StatusBacklog); err != nil {
		t.Fatal(err)
	}
	task.Instruction = "edited stale copy"
	if err := first.UpdateWithStatusEvent(ctx, task); err != nil {
		t.Fatal(err)
	}
	replay, err := first.ReplayTaskEvents(ctx, 0)
	if err != nil || len(replay.Events) != 3 {
		t.Fatalf("replay = %+v, %v; want exactly three events", replay, err)
	}
	want := []domain.TaskStatus{domain.StatusDraft, domain.StatusBacklog, domain.StatusDraft}
	for i, event := range replay.Events {
		if event.ID != int64(i+1) || event.Status != want[i] {
			t.Errorf("event %d = %+v, want ID %d and status %s", i, event, i+1, want[i])
		}
	}
}
