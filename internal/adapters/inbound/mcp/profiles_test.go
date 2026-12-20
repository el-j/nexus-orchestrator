package mcp_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

// listAt posts tools/list to the MCP URL with the given query (for example "?tools=all").
func listAt(t *testing.T, srv *httptest.Server, query string) []string {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	resp, err := http.Post(srv.URL+"/mcp"+query, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(out.Result.Tools))
	for _, tl := range out.Result.Tools {
		names = append(names, tl.Name)
	}
	return names
}

func callAt(t *testing.T, srv *httptest.Server, name string, args any) rpcResp {
	t.Helper()
	return postRPC(t, srv, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}})
}

func TestProfile_DefaultIsCoreAndAllIsOptIn(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOOLS", "")
	srv := newServer(t, &mockOrch{})
	core := listAt(t, srv, "")
	if len(core) != len(mcp.CoreToolNames()) {
		t.Fatalf("core lists %d tools, want %d: %v", len(core), len(mcp.CoreToolNames()), core)
	}
	all := listAt(t, srv, "?tools=all")
	if len(all) <= len(core)*2 {
		t.Fatalf("all lists %d tools, core %d", len(all), len(core))
	}
	if got := listAt(t, srv, "?tools=core"); len(got) != len(core) {
		t.Errorf("?tools=core lists %d", len(got))
	}
	if got := listAt(t, srv, "?tools=nonsense"); len(got) != len(core) {
		t.Errorf("an unknown profile must fall back to core, got %d", len(got))
	}
}

func TestProfile_EnvironmentSetsTheDefault(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOOLS", "all")
	srv := newServer(t, &mockOrch{})
	if n := len(listAt(t, srv, "")); n <= len(mcp.CoreToolNames()) {
		t.Errorf("NEXUS_MCP_TOOLS=all listed %d tools", n)
	}
	if n := len(listAt(t, srv, "?tools=core")); n != len(mcp.CoreToolNames()) {
		t.Errorf("the query must beat the environment, got %d", n)
	}
}

func TestProfile_CoreFitsItsBudgetAndNamesRealTools(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOOLS", "")
	srv := newServer(t, &mockOrch{})
	all := map[string]bool{}
	for _, n := range listAt(t, srv, "?tools=all") {
		all[n] = true
	}
	for _, n := range mcp.CoreToolNames() {
		if !all[n] {
			t.Errorf("core names %q, which is not a tool", n)
		}
	}
	if got := mcp.MeasureNames(mcp.CoreToolNames()); got > 10000 {
		t.Errorf("the core profile takes %d characters, over its budget of 10000", got)
	}
}

func TestSearchTools_RanksNamesAboveDescriptionsAndCapsAtFive(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	r := callAt(t, srv, "search_tools", map[string]any{"query": "provider config"})
	var res struct {
		Content []struct{ Text string } `json:"content"`
	}
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatal(err)
	}
	var hits []struct {
		Name        string
		InputSchema map[string]any
	}
	if err := json.Unmarshal([]byte(res.Content[0].Text), &hits); err != nil {
		t.Fatalf("%v: %s", err, res.Content[0].Text)
	}
	if len(hits) == 0 || len(hits) > 5 {
		t.Fatalf("got %d hits", len(hits))
	}
	if !strings.Contains(hits[0].Name, "provider_config") || hits[0].InputSchema == nil {
		t.Errorf("first hit %+v", hits[0])
	}
	none := callAt(t, srv, "search_tools", map[string]any{"query": "zzzqqq"})
	if !strings.Contains(string(none.Result), "[]") {
		t.Errorf("no match must be an empty list: %s", none.Result)
	}
	snake := callAt(t, srv, "search_tools", map[string]any{"query": "purge_knowledge"})
	if !strings.Contains(string(snake.Result), "purge_knowledge") {
		t.Errorf("a snake_case name must find the tool: %s", snake.Result)
	}
}

func TestSearchTools_RequiresAQuery(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	for _, args := range []any{map[string]any{}, map[string]any{"query": "  "}, "nope"} {
		if r := callAt(t, srv, "search_tools", args); r.Error == nil {
			t.Errorf("%v: want an error", args)
		}
	}
}

func TestCallTool_RunsAHiddenToolAndRejectsBadNames(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOOLS", "")
	srv := newServer(t, &mockOrch{})
	direct := callAt(t, srv, "health", map[string]any{})
	via := callAt(t, srv, "call_tool", map[string]any{"name": "health", "arguments": map[string]any{}})
	if via.Error != nil || string(via.Result) != string(direct.Result) {
		t.Fatalf("call_tool differs from tools/call:\n%s\n%s (%v)", via.Result, direct.Result, via.Error)
	}
	for _, args := range []any{
		map[string]any{"name": "nope"},
		map[string]any{"name": "call_tool"},
		map[string]any{"arguments": map[string]any{}},
		"x",
	} {
		if r := callAt(t, srv, "call_tool", args); r.Error == nil {
			t.Errorf("%v: want an error", args)
		}
	}
}

func TestCallTool_AppliesTheWorkspaceChecks(t *testing.T) {
	manager, err := fs_workspace.New([]string{t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil).WithWorkspaces(manager))
	defer srv.Close()
	r := callAt(t, srv, "call_tool", map[string]any{"name": "submit_task", "arguments": map[string]any{
		"projectPath": t.TempDir(), "targetFile": "x", "instruction": "test"}})
	if r.Error == nil || !strings.HasPrefix(r.Error.Message, "workspace path not allowed") {
		t.Fatalf("a path outside the workspaces must be refused through call_tool too: %+v", r)
	}
}

func TestCallTool_PassesAnAllowedWorkspacePathThrough(t *testing.T) {
	root := t.TempDir()
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil).WithWorkspaces(manager))
	defer srv.Close()
	r := callAt(t, srv, "call_tool", map[string]any{"name": "get_queue", "arguments": map[string]any{"projectPath": root}})
	if r.Error != nil {
		t.Fatalf("an allowed path must pass: %+v", r.Error)
	}
}

func TestProfile_TheBrainOnlyServerListsAllItHas(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOOLS", "")
	srv := httptest.NewServer(mcp.NewMcpServer(nil, newFailBrain()))
	defer srv.Close()
	names := listAt(t, srv, "")
	if len(names) == 0 || len(names) >= len(mcp.CoreToolNames()) && contains(names, "call_tool") {
		t.Fatalf("brain-only server listed %v", names)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
