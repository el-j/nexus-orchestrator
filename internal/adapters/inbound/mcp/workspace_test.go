package mcp_test

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

func TestWorkspaceMCPDiscoveryAndAdmission(t *testing.T) {
	root := t.TempDir()
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil).WithWorkspaces(manager))
	defer srv.Close()
	response := callTool(t, srv, 1, "list_workspaces", nil)
	if response.Error != nil {
		t.Fatalf("list workspaces: %+v", response.Error)
	}
	for _, name := range []string{"submit_task", "create_draft", "init_project"} {
		response = callTool(t, srv, 2, name, map[string]any{
			"projectPath": t.TempDir(), "targetFile": "x", "instruction": "test",
		})
		if response.Error == nil {
			t.Errorf("%s accepted outside path", name)
			continue
		}
		// The refusal names the reason and the roots, so the caller need not guess.
		if msg := response.Error.Message; !strings.HasPrefix(msg, "workspace path not allowed: ") || !strings.Contains(msg, "roots: ") || !strings.Contains(msg, filepath.Base(root)) {
			t.Errorf("%s: message %q lacks the reason or the roots", name, msg)
		}
	}
}

func TestWorkspaceMCPUpdateDelegatesTargetValidationToTaskService(t *testing.T) {
	manager, err := fs_workspace.New([]string{t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil).WithWorkspaces(manager))
	defer srv.Close()
	response := callTool(t, srv, 1, "update_task", map[string]any{
		"id": "task", "targetFile": "src/main.go",
	})
	if response.Error != nil {
		t.Fatalf("update task rejected before stored project could be checked: %+v", response.Error)
	}
}
