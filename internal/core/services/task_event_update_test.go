package services_test

import (
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestUpdateWithoutStatusTransitionEmitsTaskUpdated(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	seedTask(t, repo, "unchanged-status", domain.StatusDraft)
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	if _, err := orch.UpdateTask("unchanged-status", domain.Task{Instruction: "new text"}); err != nil {
		t.Fatal(err)
	}
	events := b.taskEvents()
	if len(events) != 1 || events[0].Type != ports.EventTaskUpdated {
		t.Fatalf("non-status edit emitted a status transition: %+v", events)
	}
	if _, err := orch.UpdateTask("unchanged-status", domain.Task{Status: domain.StatusBacklog}); err != nil {
		t.Fatal(err)
	}
	events = b.taskEvents()
	if len(events) != 2 || events[1].Type != ports.EventTaskBacklog {
		t.Fatalf("actual status transition was not announced: %+v", events)
	}
}
