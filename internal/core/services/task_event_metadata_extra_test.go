package services_test

import (
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestFailedMetadataUpdateDoesNotEmitStatus(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	seedTask(t, repo, "failed-update", domain.StatusDraft)
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	repo.set("Update", true)
	if _, err := orch.UpdateTask("failed-update", domain.Task{Instruction: "not saved"}); err == nil {
		t.Fatal("expected metadata update failure")
	}
	if events := b.taskEvents(); len(events) != 0 {
		t.Fatalf("failed metadata edit emitted events: %+v", events)
	}
}

func TestMetadataUpdateWithForeignStatusHasStatusEventType(t *testing.T) {
	orch, repo, _ := newFaultyOrch(t)
	seedTask(t, repo, "foreign-status", domain.TaskStatus("foreign"))
	b := &capturingBroadcaster{}
	orch.SetBroadcaster(b)
	if _, err := orch.UpdateTask("foreign-status", domain.Task{Instruction: "new text"}); err != nil {
		t.Fatal(err)
	}
	events := b.taskEvents()
	if len(events) != 1 || events[0].Type != ports.EventType("task.status") {
		t.Fatalf("foreign status notification = %+v, want task.status", events)
	}
}
