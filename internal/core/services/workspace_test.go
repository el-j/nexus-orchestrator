package services_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

func TestWorkspaceAdmissionAndPersistedDraft(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	repo := newMemRepo()
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	defer orch.Stop()
	for _, task := range []domain.Task{
		{ProjectPath: outside, Instruction: "outside"},
		{ProjectPath: root, TargetFile: "../outside", Instruction: "escape"},
		{ProjectPath: root, ContextFiles: []string{filepath.Join(outside, "file")}, Instruction: "escape"},
	} {
		if _, err := orch.SubmitTask(task); err == nil {
			t.Errorf("submitted forbidden task: %+v", task)
		}
		if _, err := orch.CreateDraft(task); err == nil {
			t.Errorf("created forbidden draft: %+v", task)
		}
	}
	old := domain.Task{ID: "old-draft", ProjectPath: outside, Instruction: "old", Status: domain.StatusDraft}
	if err := repo.Save(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	if _, err := orch.PromoteTask(old.ID); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("promote persisted outside task: %v", err)
	}
}

func TestWorkspaceUpdateValidatesStoredProject(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}

	repo := newMemRepo()
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	defer orch.Stop()
	id, err := orch.CreateDraft(domain.Task{ProjectPath: root, Instruction: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orch.UpdateTask(id, domain.Task{TargetFile: "src/main.go"}); err != nil {
		t.Fatalf("valid target update: %v", err)
	}
	if _, err := orch.UpdateTask(id, domain.Task{TargetFile: filepath.Join(outside, "file")}); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Fatalf("outside target update: %v", err)
	}
}

func TestWorkspaceAdmissionForIdempotentOperations(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	orch := services.NewOrchestrator(services.NewDiscoveryService(), repo, &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	defer orch.Stop()
	if _, _, err := orch.SubmitTaskWithIdempotency(domain.Task{ProjectPath: outside, Instruction: "outside"}, "outside-submit"); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Fatalf("outside idempotent submit: %v", err)
	}
	task := domain.Task{ID: "old-draft", ProjectPath: outside, Instruction: "old", Status: domain.StatusDraft}
	if err := repo.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if _, _, err := orch.PromoteTaskWithIdempotency(task.ID, "outside-promote"); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Fatalf("outside idempotent promotion: %v", err)
	}
}
