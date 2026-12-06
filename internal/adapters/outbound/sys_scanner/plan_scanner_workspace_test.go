package sys_scanner

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
)

func TestConfinedPlanDiscoveryMatchesUnconfiguredDiscovery(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"PLAN.md":                        "# Plan\nLocal plan",
		".claude/orchestrator.json":      `{"counters":{"nextTaskId":3}}`,
		".claude/tasks/TASK-1.md":        "# Task",
		".cursor/rules/test.mdc":         "Rule",
		".github/agents/worker.agent.md": "Agent",
		"docs/project.instructions.md":   "Instructions",
		"src/nested/example.prompt.md":   "Prompt",
		"crew.py":                        "import crewai",
		"project-notes.md":               "# Plan\nA discovered plan",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := fs_workspace.New([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	ordinary := New()
	confined := New()
	confined.SetWorkspaces(manager)
	toMap := func(scanner *Scanner) map[string]domain.DiscoveredPlanFile {
		files, err := scanner.ScanPlanFiles(context.Background(), []string{dir})
		if err != nil {
			t.Fatal(err)
		}
		result := make(map[string]domain.DiscoveredPlanFile)
		for _, file := range files {
			result[file.Path] = file
		}
		return result
	}
	want, got := toMap(ordinary), toMap(confined)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("confined discovery differs:\n got: %#v\nwant: %#v", got, want)
	}
}

// openFails is a workspace policy that resolves every project but cannot open it.
type openFails struct{ *fs_workspace.Manager }

func (openFails) OpenProject(string) (*os.Root, error) { return nil, os.ErrPermission }

func TestConfinedPlanScanReportsProjectsItCannotUse(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	manager, err := fs_workspace.New([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	outside := New()
	outside.SetWorkspaces(manager)
	if _, err := outside.ScanPlanFiles(context.Background(), []string{t.TempDir()}); err == nil {
		t.Error("project outside the workspace scanned")
	}
	empty := New()
	empty.SetWorkspaces(manager)
	if files, err := empty.ScanPlanFiles(context.Background(), []string{dir}); err != nil || len(files) != 0 {
		t.Errorf("empty project: %v, %v", files, err)
	}
	unopenable := New()
	unopenable.SetWorkspaces(openFails{manager})
	if _, err := unopenable.ScanPlanFiles(context.Background(), []string{dir}); err == nil {
		t.Error("unopenable project scanned")
	}
}

func TestConfinedScanSkipsDuplicatesAndNonRegularFiles(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "PLAN.md"), []byte("# Plan\nx"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "TODO.md"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub", ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "a.instructions.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	manager, _ := fs_workspace.New([]string{dir})
	root, err := manager.OpenProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	scan := &confinedScan{fsys: root.FS(), project: dir, seen: map[string]bool{}}
	scan.add("PLAN.md", domain.PlanFileKindMarkdown, "md")
	scan.add("PLAN.md", domain.PlanFileKindMarkdown, "md")
	scan.add("TODO.md", domain.PlanFileKindMarkdown, "md")
	scan.add("missing.md", domain.PlanFileKindMarkdown, "md")
	if len(scan.results) != 1 {
		t.Fatalf("results = %d, want 1", len(scan.results))
	}
	if got := confinedPlanProject(root.FS(), dir, "sub"); got != filepath.Join(dir, "sub") {
		t.Errorf("nested repository root = %q", got)
	}
	if got := confinedPlanProject(root.FS(), dir, "other/deep"); got != filepath.Join(dir, "other", "deep") {
		t.Errorf("no repository marker: %q", got)
	}
}
