package services_test

import (
	"context"
	"errors"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

func TestWorkspaceAutoModeAdmission(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	orch := services.NewOrchestrator(services.NewDiscoveryService(), newMemRepo(), &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	defer orch.Stop()
	_, err = orch.StartAutoMode(context.Background(), domain.AutoModeRequest{ProjectPath: outside, Goal: "test"})
	if !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Fatalf("outside automode project accepted: %v", err)
	}
}
