package mcp_test

import (
	"errors"
	"strings"
	"testing"
)

func TestMCP_GetMissions(t *testing.T) {
	orch := newFailOrch()
	srv := newMatrixServer(orch, newFailBrain())
	defer srv.Close()

	r := callTool(t, srv, 1, "get_missions", map[string]any{})
	if r.Error != nil || !strings.Contains(string(r.Result), "mission one") {
		t.Fatalf("result %s, error %+v", r.Result, r.Error)
	}
	orch.errs["Missions"] = errors.New("boom")
	if r := callTool(t, srv, 2, "get_missions", map[string]any{}); r.Error == nil {
		t.Fatal("a failing orchestrator must fail the call")
	}
}
