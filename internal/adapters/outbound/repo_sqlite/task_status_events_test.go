package repo_sqlite_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func TestTaskStatusEventsHavePersistentOrderedIDsAndAtomicTransitions(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "status-events.db")
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}

	task := newTask("event-task", domain.StatusQueued, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, task.ID, domain.StatusProcessing); err != nil {
		t.Fatal(err)
	}
	changed, err := repo.UpdateStatusIfCurrent(ctx, task.ID, domain.StatusProcessing, domain.StatusCompleted)
	if err != nil || !changed {
		t.Fatalf("conditional completion = %t, %v", changed, err)
	}

	replay, err := repo.ReplayTaskEvents(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(replay.Events) != 2 || replay.Events[0].ID != 2 || replay.Events[1].ID != 3 {
		t.Fatalf("events after cursor 1 = %+v, want IDs 2, 3", replay.Events)
	}
	if replay.Events[0].Status != domain.StatusProcessing || replay.Events[1].Status != domain.StatusCompleted {
		t.Fatalf("status order = %+v", replay.Events)
	}
	if replay.LatestID != 3 || replay.OldestID != 1 || replay.Gap {
		t.Fatalf("replay metadata = %+v", replay)
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}
	repo, err = repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	latest, err := repo.LatestTaskEventID(ctx)
	if err != nil || latest != 3 {
		t.Fatalf("latest ID after repository restart = %d, %v; want 3", latest, err)
	}

	// A status event must not survive if the status write's transaction fails.
	rollbackTask := newTask("rollback-task", domain.StatusProcessing, time.Now())
	if err := repo.Save(ctx, rollbackTask); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DB().Exec(`CREATE TRIGGER reject_status_event BEFORE INSERT ON task_status_events
		WHEN NEW.task_id = 'rollback-task'
		BEGIN SELECT RAISE(ABORT, 'injected status event failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, rollbackTask.ID, domain.StatusCompleted); err == nil {
		t.Fatal("status update succeeded despite injected event insert failure")
	}
	rollbackAfter, err := repo.GetByID(ctx, rollbackTask.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rollbackAfter.Status != domain.StatusProcessing {
		t.Fatalf("status after event insert failure = %s, want PROCESSING", rollbackAfter.Status)
	}
	replayAfterRollback, err := repo.ReplayTaskEvents(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(replayAfterRollback.Events) != 1 || replayAfterRollback.Events[0].ID != 4 || replayAfterRollback.LatestID != 4 {
		t.Fatalf("replay after rolled-back transition = %+v, want only prior event ID 4", replayAfterRollback)
	}
}

func TestTaskStatusEventRetentionReportsReplayGap(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "2")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "24h")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "retention.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	ctx := context.Background()
	for _, id := range []string{"one", "two", "three"} {
		if err := repo.Save(ctx, newTask(id, domain.StatusQueued, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !replay.Gap || replay.OldestID != 2 || replay.LatestID != 3 {
		t.Fatalf("replay metadata = %+v, want gap over retained IDs 2..3", replay)
	}
	if len(replay.Events) != 2 || replay.Events[0].ID != 2 || replay.Events[1].ID != 3 {
		t.Fatalf("retained events = %+v", replay.Events)
	}
}

func TestTaskStatusEventsCoverClaimOutputAndGenericUpdateTransitions(t *testing.T) {
	ctx := context.Background()
	repo := newTestRepo(t)
	defer repo.Close()
	task := newTask("transition-paths", domain.StatusQueued, time.Now())
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	claimed, err := repo.ClaimNextQueued(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.Status != domain.StatusProcessing {
		t.Fatalf("claimed status = %s", claimed.Status)
	}
	if err := repo.CompleteWithOutput(ctx, snapshot(task.ID, "finished")); err != nil {
		t.Fatal(err)
	}
	updated, err := repo.GetByID(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated.Status = domain.StatusFailed
	if err := repo.Update(ctx, updated); err != nil {
		t.Fatal(err)
	}

	replay, err := repo.ReplayTaskEvents(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.TaskStatus{domain.StatusProcessing, domain.StatusCompleted, domain.StatusFailed}
	if len(replay.Events) != len(want) {
		t.Fatalf("transition events = %+v", replay.Events)
	}
	for i, status := range want {
		if replay.Events[i].ID != int64(i+2) || replay.Events[i].Status != status {
			t.Errorf("event %d = %+v, want ID %d status %s", i, replay.Events[i], i+2, status)
		}
	}
}

func TestTaskStatusEventAgeRetentionPreservesHighWaterMark(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "10")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "1h")
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	if err := repo.Save(ctx, newTask("expired", domain.StatusQueued, time.Now())); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DB().Exec(`UPDATE task_status_events SET created_at = 1 WHERE task_id = 'expired'`); err != nil {
		t.Fatal(err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(replay.Events) != 0 || !replay.Gap || replay.OldestID != 0 || replay.LatestID != 1 {
		t.Fatalf("expired replay = %+v, want gap with retained high-water 1", replay)
	}
}

func TestTaskStatusEventRetentionConfigurationBoundsExistingRowsOnRestart(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "5")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "24h")
	path := filepath.Join(t.TempDir(), "reconfigured-retention.db")
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := repo.Save(ctx, newTask(id, domain.StatusQueued, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "2")
	repo, err = repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	replay, err := repo.ReplayTaskEvents(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !replay.Gap || replay.OldestID != 3 || replay.LatestID != 4 ||
		len(replay.Events) != 2 || replay.Events[0].ID != 3 || replay.Events[1].ID != 4 {
		t.Fatalf("reconfigured retention = %+v, want retained IDs 3, 4 and explicit gap", replay)
	}
}

func TestTaskStatusEventRetentionRejectsSubMillisecondAge(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "1ns")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "short-retention.db"))
	if err == nil {
		repo.Close()
		t.Fatal("sub-millisecond retention is not representable in the event store")
	}
}
