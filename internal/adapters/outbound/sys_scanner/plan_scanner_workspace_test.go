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
