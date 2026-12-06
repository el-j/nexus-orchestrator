package services_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

func workspacePolicyOrch(t *testing.T) (orch *services.OrchestratorService, root, outside string) {
	t.Helper()
	root, outside = t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	orch = services.NewOrchestrator(services.NewDiscoveryService(), newMemRepo(), &noopWriter{}, nil,
		services.WithDisableBackgroundWorkers(), services.WithWorkspaces(policy))
	t.Cleanup(orch.Stop)
	return orch, root, outside
}

func TestWorkspaceProjectPolicyRoundTrip(t *testing.T) {
	orch, root, outside := workspacePolicyOrch(t)
	ctx := context.Background()
	if _, found, err := orch.GetProjectPolicy(ctx, root); err != nil || found {
		t.Fatalf("empty project: found=%t err=%v", found, err)
	}
	want := domain.ProjectPolicy{Verify: "go test ./..."}
	if err := orch.SetProjectPolicy(ctx, root, want); err != nil {
		t.Fatal(err)
	}
	got, found, err := orch.GetProjectPolicy(ctx, root)
	if err != nil || !found || got.Verify != "go test ./..." {
		t.Fatalf("policy = %+v, found=%t, err=%v", got, found, err)
	}
	if entries, _ := os.ReadDir(filepath.Join(root, ".nexus")); len(entries) != 1 {
		t.Errorf(".nexus holds %d entries, want only policy.json (no leftover temp file)", len(entries))
	}
	if _, _, err := orch.GetProjectPolicy(ctx, outside); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("read outside the workspace: %v", err)
	}
	if err := orch.SetProjectPolicy(ctx, outside, want); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("write outside the workspace: %v", err)
	}
}

func TestWorkspaceProjectPolicyWriteFailures(t *testing.T) {
	ctx := context.Background()
	policy := domain.ProjectPolicy{Verify: "make test"}
	t.Run("policy directory is a file", func(t *testing.T) {
		orch, root, _ := workspacePolicyOrch(t)
		writeFiles(t, root, map[string]string{".nexus": "file"})
		if err := orch.SetProjectPolicy(ctx, root, policy); err == nil {
			t.Fatal("wrote a policy below a regular file")
		}
	})
	t.Run("policy path is a non-empty directory", func(t *testing.T) {
		orch, root, _ := workspacePolicyOrch(t)
		writeFiles(t, root, map[string]string{".nexus/policy.json/keep": "x"})
		if err := orch.SetProjectPolicy(ctx, root, policy); err == nil {
			t.Fatal("replaced a directory with a file")
		}
		if entries, _ := os.ReadDir(filepath.Join(root, ".nexus")); len(entries) != 1 {
			t.Errorf("temp file left behind: %d entries", len(entries))
		}
	})
	t.Run("directory is read-only", func(t *testing.T) {
		orch, root, _ := workspacePolicyOrch(t)
		writeFiles(t, root, map[string]string{".nexus/other": "x"})
		if err := os.Chmod(filepath.Join(root, ".nexus"), 0o500); err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, ".nexus"), 0o700) })
		if os.Geteuid() == 0 {
			t.Skip("root can write anywhere")
		}
		if err := orch.SetProjectPolicy(ctx, root, policy); err == nil {
			t.Fatal("wrote into a read-only directory")
		}
	})
}
