package services_test

import (
	"context"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// Simulates another writer completing the same task between the ownership
// read and the atomic status update.
type concurrentCompletionRepo struct{ *faultyRepo }

func (r *concurrentCompletionRepo) UpdateStatusIfDifferent(ctx context.Context, id string, status domain.TaskStatus) (bool, error) {
	if err := r.faultyRepo.UpdateStatus(ctx, id, status); err != nil {
		return false, err
	}
	return false, nil
}

func TestExternalStatusNoopDoesNotEmitTransition(t *testing.T) {
	repo := &concurrentCompletionRepo{newFaultyRepo()}
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers())
	defer orch.Stop()
	now := time.Now()
	if err := repo.Save(context.Background(), domain.Task{ID: "t", ProjectPath: "/proj",
		Instruction: "i", Status: domain.StatusProcessing, AISessionID: "s",
		CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	if _, err := orch.UpdateTaskStatus(context.Background(), "t", "s", domain.StatusCompleted, ""); err != nil {
		t.Fatal(err)
	}
	if events := b.taskEvents(); len(events) != 0 {
		t.Fatalf("no-op external status update emitted a false transition: %+v", events)
	}
}
