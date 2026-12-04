package services_test

import (
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestNoProviderStatusWriteFailureDoesNotEmitFalseStatus(t *testing.T) {
	e := newEngine(t, &noopWriter{}, nil, nil)
	id := e.queue(domain.Task{Instruction: "write-failure"})
	e.repo.set("UpdateStatus", true)
	if !e.orch.ProcessNext() {
		t.Fatal("expected queued task to be claimed")
	}
	if got := e.status(id); got.Status != domain.StatusProcessing {
		t.Fatalf("status after failed write = %s", got.Status)
	}
	for _, event := range e.bcast.taskEvents() {
		if event.Type == ports.EventTaskNoProvider {
			t.Fatalf("failed status write emitted a false status: %+v", event)
		}
	}
}
