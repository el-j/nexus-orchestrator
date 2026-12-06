package mcp_test

import (
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
)

func TestWorkspaceIDRejectedWhenUnconfigured(t *testing.T) {
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil))
	defer srv.Close()
	response := callTool(t, srv, 1, "submit_task", map[string]any{
		"workspaceId": "unknown", "projectPath": ".", "instruction": "test",
	})
	if response.Error == nil {
		t.Fatal("unconfigured workspace ID was silently ignored")
	}
}
