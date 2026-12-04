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

func TestConcurrentMetadataAndStatusEventsKeepCommitOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metadata-concurrent.db")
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
			task := newTask(fmt.Sprintf("metadata-%02d", i), domain.StatusDraft, time.Now())
			if err := repo.Save(ctx, task); err != nil {
				errs <- err
				return
			}
			task.Instruction = "edited"
			if err := repo.UpdateWithStatusEvent(ctx, task); err != nil {
				errs <- err
				return
			}
			if err := repo.UpdateStatus(ctx, task.ID, domain.StatusBacklog); err != nil {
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
	if err != nil || replay.Gap || len(replay.Events) != 3*count {
		t.Fatalf("concurrent metadata replay: %+v, %v", replay, err)
	}
	stages := make(map[string]int)
	for i, event := range replay.Events {
		if event.ID != int64(i+1) {
			t.Errorf("event %d has ID %d", i, event.ID)
		}
		stage := stages[event.TaskID]
		if (stage < 2 && event.Status != domain.StatusDraft) ||
			(stage == 2 && event.Status != domain.StatusBacklog) || stage > 2 {
			t.Errorf("event at stage %d: %+v", stage, event)
		}
		stages[event.TaskID] = stage + 1
	}
}
