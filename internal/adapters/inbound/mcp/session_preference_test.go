package mcp_test

import (
	"errors"
	"strings"
	"testing"
)

func callSetPreference(t *testing.T, orch *failOrch, args map[string]any) rpcResp {
	t.Helper()
	srv := newMatrixServer(orch, newFailBrain())
	t.Cleanup(srv.Close)
	return postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "set_ai_session_preference", "arguments": args},
	})
}

func TestMCP_SetAISessionPreference(t *testing.T) {
	orch := newFailOrch()
	r := callSetPreference(t, orch, map[string]any{"session_id": "s1", "provider": "Claude", "model": "opus"})
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	if !strings.Contains(string(r.Result), "preferredProvider") || !strings.Contains(string(r.Result), "Claude") {
		t.Fatalf("result does not carry the session: %s", r.Result)
	}
	if got := orch.seen["SetAISessionPreference"]; len(got) != 3 || got[0] != "s1" || got[1] != "Claude" || got[2] != "opus" {
		t.Fatalf("the orchestrator saw %v", got)
	}

	// An empty provider clears the choice.
	if r := callSetPreference(t, orch, map[string]any{"session_id": "s1"}); r.Error != nil {
		t.Fatalf("clearing failed: %+v", r.Error)
	}

	if r := callSetPreference(t, orch, map[string]any{"provider": "Claude"}); r.Error == nil || r.Error.Code != -32602 {
		t.Fatalf("a missing session_id must be invalid params, got %+v", r.Error)
	}
	if r := callSetPreference(t, orch, map[string]any{"session_id": 7}); r.Error == nil || r.Error.Code != -32602 {
		t.Fatalf("a wrong type must be invalid params, got %+v", r.Error)
	}
	orch.errs["SetAISessionPreference"] = errors.New("boom")
	if r := callSetPreference(t, orch, map[string]any{"session_id": "s1", "provider": "x"}); r.Error == nil {
		t.Fatal("a failing orchestrator must fail the call")
	}
}
