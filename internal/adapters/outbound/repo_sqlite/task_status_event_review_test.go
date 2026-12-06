package repo_sqlite_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func TestAgeRetentionNeverHidesAnInteriorGap(t *testing.T) {
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "1h")
	repo := newTestRepo(t)
	defer repo.Close()
	ctx := context.Background()
	for _, id := range []string{"first", "expired", "last"} {
		if err := repo.Save(ctx, newTask(id, domain.StatusQueued, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	// A clock adjustment can make a later ID older than an earlier one.
	if _, err := repo.DB().Exec(`UPDATE task_status_events SET created_at = 1 WHERE task_id = 'expired'`); err != nil {
		t.Fatal(err)
	}
	replay, err := repo.ReplayTaskEvents(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !replay.Gap {
		t.Fatalf("expired event 2 was silently omitted: %+v", replay)
	}
}

func TestReplayMigrationBackfillsPriorGapsAndRemainsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "migration.db")
	ctx := context.Background()
	repo, err := repo_sqlite.New(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "deleted", "last"} {
		if err := repo.Save(ctx, newTask(id, domain.StatusProcessing, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	knowledge := repo_sqlite.NewKnowledgeRepo(repo)
	if err := knowledge.SaveKnowledge(ctx, domain.ProjectKnowledge{
		ID: "knowledge", ProjectPath: "/project", Kind: domain.KnowledgeArchitecture,
		Topic: "migration", Content: "replay and knowledge coexist",
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`DROP TRIGGER task_status_event_after_delete`,
		`DROP TABLE task_status_event_pruning`,
		`DELETE FROM task_status_events WHERE task_id = 'deleted'`,
	} {
		if _, err := repo.DB().Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		repo, err = repo_sqlite.New(path)
		if err != nil {
			t.Fatal(err)
		}
		replay, err := repo.ReplayTaskEvents(ctx, 1)
		if err != nil || !replay.Gap || len(replay.Events) != 1 || replay.Events[0].ID != 3 {
			t.Fatalf("migration pass %d replay = %+v, %v", i, replay, err)
		}
		hits, err := repo_sqlite.NewKnowledgeRepo(repo).SearchFTS(ctx, "/project", "coexist", 5)
		if err != nil || len(hits) != 1 {
			t.Fatalf("migration pass %d FTS = %+v, %v", i, hits, err)
		}
		if i == 1 {
			if err := repo.CompleteWithOutput(ctx, snapshot("last", "durable")); err != nil {
				t.Fatal(err)
			}
			if out, err := repo.GetTaskOutput(ctx, "last"); err != nil || out.Content != "durable" {
				t.Fatalf("output migration interaction: %+v, %v", out, err)
			}
		}
		if err := repo.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentStatusTransactionsKeepReplayOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent.db")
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
	const count = 20
	errs := make(chan error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			repo := first
			if i%2 == 1 {
				repo = second
			}
			id := fmt.Sprintf("task-%02d", i)
			if err := repo.Save(ctx, newTask(id, domain.StatusQueued, time.Now())); err != nil {
				errs <- err
				return
			}
			if err := repo.UpdateStatus(ctx, id, domain.StatusCompleted); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	replay, err := first.ReplayTaskEvents(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Gap || len(replay.Events) != 2*count {
		t.Fatalf("concurrent replay: %+v", replay)
	}
	statuses := make(map[string]domain.TaskStatus)
	for i, event := range replay.Events {
		if event.ID != int64(i+1) {
			t.Errorf("event %d has ID %d", i, event.ID)
		}
		if event.Status == domain.StatusCompleted && statuses[event.TaskID] != domain.StatusQueued {
			t.Errorf("completion precedes creation: %+v", event)
		}
		statuses[event.TaskID] = event.Status
	}
}
