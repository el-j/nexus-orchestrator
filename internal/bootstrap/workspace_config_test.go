package bootstrap_test

import (
	"os"
	"strings"
	"testing"

	"nexus-orchestrator/internal/bootstrap"
)

func TestWorkspaceRootsConfigFromEnvironment(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_WORKSPACE_ROOTS", strings.Join([]string{first, second}, string(os.PathListSeparator)))
	cfg := bootstrap.ConfigFromEnv()
	if len(cfg.WorkspaceRoots) != 2 || cfg.WorkspaceRoots[0] != first || cfg.WorkspaceRoots[1] != second {
		t.Fatalf("workspace roots: %+v", cfg.WorkspaceRoots)
	}
}
