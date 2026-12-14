package services_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// blockingPingLLM blocks in Ping until the context ends, then reports the provider as down. It signals
// entered the first time Ping is called, so a test can cancel while the worker is resolving a provider.
type blockingPingLLM struct {
	mockLLMClient
	entered chan struct{}
	once    sync.Once
}

func (b *blockingPingLLM) Ping(ctx context.Context) bool {
	b.once.Do(func() { close(b.entered) })
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
	}
	return false
}

// TestOrchestrator_CancelTask_DuringProviderResolution_SettlesCancelled reproduces the race behind the flaky
// CancelTask test: a user cancel that lands while the worker resolves a provider must end as CANCELLED,
// not be overwritten with NO_PROVIDER.
func TestOrchestrator_CancelTask_DuringProviderResolution_SettlesCancelled(t *testing.T) {
	repo := newMemRepo()
	llm := &blockingPingLLM{mockLLMClient: mockLLMClient{alive: true, name: "slow"}, entered: make(chan struct{})}
	orch := services.NewOrchestrator(services.NewDiscoveryService(llm), repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.SubmitTask(domain.Task{Instruction: "to cancel"})
	if err != nil {
		t.Fatalf("SubmitTask: %v", err)
	}
	select {
	case <-llm.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("worker never started resolving a provider")
	}
	claimed := time.Now().Add(10 * time.Second)
	for {
		if saved, _ := repo.GetByID(context.Background(), id); saved.Status == domain.StatusProcessing {
			break
		}
		if time.Now().After(claimed) {
			t.Fatal("worker never claimed the task")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := orch.CancelTask(id); err != nil {
		t.Fatalf("CancelTask: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		saved, _ := repo.GetByID(context.Background(), id)
		if saved.Status != domain.StatusProcessing {
			if saved.Status != domain.StatusCancelled {
				t.Fatalf("expected CANCELLED, got %s (logs: %s)", saved.Status, saved.Logs)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("task did not leave PROCESSING within 5s")
}
