package services_test

import (
	"context"
	"errors"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
	"strings"
	"testing"
)

func TestCreateDraft_CreatesStatusDraft(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/draft",
		Instruction: "draft something",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty task ID")
	}
	saved, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if saved.Status != domain.StatusDraft {
		t.Errorf("status: want DRAFT, got %s", saved.Status)
	}
	// Must NOT appear in the execution queue.
	queue, _ := orch.GetQueue()
	for _, qt := range queue {
		if qt.ID == id {
			t.Error("draft task must not be in the worker queue")
		}
	}
}

func TestCreateDraft_DefaultsPriorityToTwo(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/priority",
		Instruction: "low priority idea",
		Priority:    0, // explicit zero — should be defaulted to 2
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}
	saved, _ := repo.GetByID(context.Background(), id)
	if saved.Priority != 2 {
		t.Errorf("priority: want 2, got %d", saved.Priority)
	}
}

func TestCreateDraft_RequiresInstruction(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	_, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/empty",
		Instruction: "",
	})
	if err == nil {
		t.Fatal("expected error for empty instruction, got nil")
	}
}

func TestGetBacklog_ReturnsOnlyDraftAndBacklog(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	const proj = "/proj/backlog"

	draftID, err := orch.CreateDraft(domain.Task{ProjectPath: proj, Instruction: "draft idea"})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	// Manually save a BACKLOG task.
	if err := repo.Save(context.Background(), domain.Task{
		ID:          "backlog-1",
		ProjectPath: proj,
		Instruction: "backlog idea",
		Status:      domain.StatusBacklog,
		Priority:    2,
	}); err != nil {
		t.Fatalf("Save backlog: %v", err)
	}

	// SubmitTask creates a QUEUED task (should NOT appear in backlog).
	_, err = orch.SubmitTask(domain.Task{ProjectPath: proj, Instruction: "queued work"})
	if err != nil {
		t.Fatalf("SubmitTask: %v", err)
	}

	tasks, err := orch.GetBacklog(proj)
	if err != nil {
		t.Fatalf("GetBacklog: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("GetBacklog: want 2 tasks, got %d", len(tasks))
	}
	for _, task := range tasks {
		if task.Status != domain.StatusDraft && task.Status != domain.StatusBacklog {
			t.Errorf("unexpected status in backlog: %s", task.Status)
		}
	}
	found := false
	for _, task := range tasks {
		if task.ID == draftID {
			found = true
		}
	}
	if !found {
		t.Error("draft task not found in GetBacklog result")
	}
}

func TestPromoteTask_DraftToQueued(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/promote",
		Instruction: "promote me",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	if _, err := orch.PromoteTask(id); err != nil {
		t.Fatalf("PromoteTask: %v", err)
	}

	saved, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if saved.Status != domain.StatusQueued {
		t.Errorf("status after promote: want QUEUED, got %s", saved.Status)
	}
}

func TestPromoteTask_ErrorOnAlreadyQueued(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.SubmitTask(domain.Task{
		ProjectPath: "/proj/already-queued",
		Instruction: "already in queue",
	})
	if err != nil {
		t.Fatalf("SubmitTask: %v", err)
	}

	_, err = orch.PromoteTask(id)
	if err == nil {
		t.Fatal("expected error when promoting already-queued task, got nil")
	}
}

func TestPromoteTask_EnforcesQueueCap(t *testing.T) {
	const queueCap = 1
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	orch.WithQueueCap(queueCap)
	defer orch.Stop()

	if err := repo.Save(context.Background(), domain.Task{
		ID:          "pending-cap-task",
		ProjectPath: "/proj/cap",
		Instruction: "existing queued task",
		Status:      domain.StatusQueued,
	}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/cap",
		Instruction: "promote later",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	_, err = orch.PromoteTask(id)
	if err == nil {
		t.Fatal("expected queue cap error, got nil")
	}
	if !errors.Is(err, services.ErrQueueFull) {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
}

func TestUpdateTask_MergesFields(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/update",
		Instruction: "original instruction",
		Priority:    2,
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	updated, err := orch.UpdateTask(id, domain.Task{
		Instruction: "updated instruction",
		Priority:    1,
	})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if updated.Instruction != "updated instruction" {
		t.Errorf("instruction: want %q, got %q", "updated instruction", updated.Instruction)
	}
	if updated.Priority != 1 {
		t.Errorf("priority: want 1, got %d", updated.Priority)
	}
	// Verify persisted in repository.
	saved, _ := repo.GetByID(context.Background(), id)
	if saved.Instruction != "updated instruction" {
		t.Errorf("persisted instruction: want %q, got %q", "updated instruction", saved.Instruction)
	}
}

func TestUpdateTask_RejectsQueuedTransition(t *testing.T) {
	repo := newMemRepo()
	discovery := services.NewDiscoveryService()
	orch := services.NewOrchestrator(discovery, repo, &noopWriter{}, nil)
	defer orch.Stop()

	id, err := orch.CreateDraft(domain.Task{
		ProjectPath: "/proj/update-status",
		Instruction: "status mutation",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	_, err = orch.UpdateTask(id, domain.Task{Status: domain.StatusQueued})
	if err == nil {
		t.Fatal("expected error when forcing queued via UpdateTask")
	}
	if !strings.Contains(err.Error(), "use promote task") {
		t.Fatalf("unexpected error: %v", err)
	}
}
