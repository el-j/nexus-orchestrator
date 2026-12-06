package services_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// workspaceBrain returns a brain confined to a fresh workspace root, the root and a directory outside it.
func workspaceBrain(t *testing.T) (b *services.BrainServiceImpl, repo *mockKnowledgeRepo, root, outside string) {
	t.Helper()
	root, outside = t.TempDir(), t.TempDir()
	policy, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	repo = &mockKnowledgeRepo{}
	b = services.NewBrainService(repo, nil)
	b.SetWorkspaces(policy)
	return b, repo, root, outside
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, text := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestWorkspaceInitProjectIngestsDocsAndWritesDefaultPolicy(t *testing.T) {
	b, repo, root, _ := workspaceBrain(t)
	writeFiles(t, root, map[string]string{
		"CLAUDE.md":     "## Architecture\nHexagonal layers keep the core free of adapters.",
		"README.md":     "## Overview\nA small service that queues coding tasks for models.",
		"docs/guide.md": "## Guide\nRun the daemon, submit a task and read its result.",
		"go.mod":        "module x\n",
	})
	if _, err := b.InitProject(context.Background(), root, ""); err != nil {
		t.Fatal(err)
	}
	if len(repo.entries) < 3 {
		t.Errorf("ingested %d sections, want CLAUDE.md, README.md and docs/guide.md", len(repo.entries))
	}
	if _, err := os.Stat(filepath.Join(root, ".nexus", "policy.json")); err != nil {
		t.Errorf("default policy was not written: %v", err)
	}
	// A second run keeps the existing policy.
	if _, err := b.InitProject(context.Background(), root, ""); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceInitProjectWithExplicitInstructionFile(t *testing.T) {
	b, repo, root, _ := workspaceBrain(t)
	writeFiles(t, root, map[string]string{"NOTES.md": "## Notes\nThis note body is long enough to be stored as knowledge."})
	if _, err := b.InitProject(context.Background(), root, filepath.Join(root, "NOTES.md")); err != nil {
		t.Fatal(err)
	}
	if len(repo.entries) != 1 {
		t.Errorf("ingested %d sections, want 1", len(repo.entries))
	}
}

func TestWorkspaceInitProjectRejectsForbiddenLocations(t *testing.T) {
	b, _, root, outside := workspaceBrain(t)
	if _, err := b.InitProject(context.Background(), outside, ""); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("project outside the workspace: %v", err)
	}
	writeFiles(t, outside, map[string]string{"a.md": "## A\nThis outside body is long enough to be stored as knowledge."})
	symlinkOrSkip(t, outside, filepath.Join(root, "docs"))
	if _, err := b.InitProject(context.Background(), root, ""); err == nil || !strings.Contains(err.Error(), "init docs") {
		t.Errorf("docs symlinked out of the workspace: %v", err)
	}
}

func TestWorkspaceInitProjectIngestFailureAndBlockedPolicy(t *testing.T) {
	b, _, root, _ := workspaceBrain(t)
	if _, err := b.InitProject(context.Background(), root, filepath.Join(root, "missing.md")); err == nil {
		t.Error("ingesting a missing instruction file succeeded")
	}
	// A file where the policy directory belongs makes the project unusable for policy files.
	writeFiles(t, root, map[string]string{".nexus": "not a directory"})
	if _, err := b.InitProject(context.Background(), root, ""); err == nil {
		t.Error("init with a blocked policy directory succeeded")
	}
}

func TestWorkspaceIngestFileConfinement(t *testing.T) {
	b, repo, root, outside := workspaceBrain(t)
	writeFiles(t, root, map[string]string{"ok.md": "## Ok\nThis section body is long enough to be stored as knowledge.", "dir.md/keep": "x"})
	writeFiles(t, outside, map[string]string{"secret.md": "## S\nThis secret body is long enough to be stored as knowledge."})
	ctx := context.Background()
	if n, err := b.IngestFromFile(ctx, root, "ok.md"); err != nil || n == 0 || len(repo.entries) == 0 {
		t.Fatalf("ingest inside workspace: n=%d err=%v", n, err)
	}
	if _, err := b.IngestFromFile(ctx, root, filepath.Join(outside, "secret.md")); err == nil {
		t.Error("ingested a file outside the workspace")
	}
	if _, err := b.IngestFromFile(ctx, root, "dir.md"); err == nil {
		t.Error("ingested a directory")
	}
	if _, err := b.IngestFromFile(ctx, outside, "secret.md"); err == nil {
		t.Error("ingested from a project outside the workspace")
	}
	symlinkOrSkip(t, filepath.Join(outside, "secret.md"), filepath.Join(root, "link.md"))
	if _, err := b.IngestFromFile(ctx, root, "link.md"); err == nil {
		t.Error("ingested through a symlink that leaves the workspace")
	}
}

func TestWorkspaceOnboardingReadsConfinedProjectState(t *testing.T) {
	b, _, root, outside := workspaceBrain(t)
	writeFiles(t, root, map[string]string{
		"go.mod":                    "module x\n",
		".claude/orchestrator.json": `{"activePlanId":"PLAN-007"}`,
		".nexus/policy.json":        `{"planFiles":{"plans":["plans"],"tasks":["tasks"]}}`,
		"plans/PLAN-007.md":         "# PLAN-007 — Seven\n",
	})
	out, err := b.GetOnboardingContext(context.Background(), root, 800)
	if err != nil || !strings.Contains(out, "PLAN-007") || !strings.Contains(out, "Go") {
		t.Fatalf("onboarding = %q, err = %v", out, err)
	}
	if _, err := b.GetOnboardingContext(context.Background(), outside, 800); err == nil {
		t.Error("onboarding of a project outside the workspace succeeded")
	}
	symlinkOrSkip(t, outside, filepath.Join(root, "tasks"))
	if _, err := b.GetOnboardingContext(context.Background(), root, 800); err == nil || !strings.Contains(err.Error(), "onboarding path") {
		t.Errorf("a configured plan folder that leaves the workspace: %v", err)
	}
}
