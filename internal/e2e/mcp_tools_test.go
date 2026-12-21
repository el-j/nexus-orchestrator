//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// tool calls one MCP tool on the real daemon and returns its text result, or the error message when the call
// failed. Exactly one of the two is not empty.
func (d *daemon) tool(name string, args map[string]any) (text, errMsg string) {
	d.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	_, resp := d.rpc("tools/call", map[string]any{"name": name, "arguments": args})
	if e, ok := resp["error"].(map[string]any); ok {
		msg, _ := e["message"].(string)
		return "", name + ": " + msg
	}
	return mcpToolText(d.t, resp), ""
}

// mustTool calls a tool that has to succeed and decodes its JSON result into a map.
func (d *daemon) mustTool(name string, args map[string]any) map[string]any {
	d.t.Helper()
	text, errMsg := d.tool(name, args)
	if errMsg != "" {
		d.t.Fatalf("%s\n%s", errMsg, d.logs())
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		d.t.Fatalf("%s answered %q, not a JSON object", name, text)
	}
	return out
}

// An agent works a task end to end through the MCP tools alone: claim, heartbeat, report, and then the
// session lifecycle (heartbeat, deregister, purge, terminate).
func TestMCPToolsCarryAnAgentThroughATaskAndItsSession(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	var session struct {
		ID string `json:"id"`
	}
	d.do(http.MethodPost, "/api/ai-sessions", map[string]any{"agentName": "tool-agent", "source": "http", "projectPath": project}, &session)
	if session.ID == "" {
		t.Fatalf("no session registered\n%s", d.logs())
	}
	if text, _ := d.tool("get_ai_sessions", nil); !strings.Contains(text, session.ID) {
		t.Errorf("get_ai_sessions does not list %s: %s", session.ID, text)
	}
	if text, _ := d.tool("heartbeat_ai_session", map[string]any{"session_id": session.ID}); text == "" {
		t.Error("heartbeat_ai_session answered nothing")
	}
	if got := d.mustTool("delegate_to_nexus", map[string]any{"session_id": session.ID}); !strings.Contains(got["instruction"].(string), "nexusOrchestrator") {
		t.Errorf("delegate_to_nexus = %v", got)
	}

	// A draft is changed and a second one is cancelled before the agent takes the first.
	var draft, other map[string]string
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": project, "instruction": "first", "role": "coder"}, &draft)
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": project, "instruction": "second", "role": "coder"}, &other)
	if text, errMsg := d.tool("update_task", map[string]any{"id": draft["id"], "instruction": "first, changed"}); errMsg != "" || !strings.Contains(text, "first, changed") {
		t.Errorf("update_task: %q %s", text, errMsg)
	}
	if _, errMsg := d.tool("cancel_task", map[string]any{"id": other["id"]}); errMsg != "" {
		t.Errorf("cancel_task: %s", errMsg)
	}
	d.do(http.MethodPost, "/api/tasks/"+draft["id"]+"/promote", nil, nil)
	d.waitStatus(draft["id"], "NO_PROVIDER")
	if text, _ := d.tool("get_queue", map[string]any{"projectPath": project, "compact": true}); text == "" {
		t.Error("get_queue answered nothing")
	}

	if _, errMsg := d.tool("claim_task", map[string]any{"task_id": draft["id"], "session_id": session.ID}); errMsg != "" {
		t.Fatalf("claim_task: %s\n%s", errMsg, d.logs())
	}
	if _, errMsg := d.tool("heartbeat_task", map[string]any{"task_id": draft["id"], "session_id": session.ID}); errMsg != "" {
		t.Errorf("heartbeat_task: %s", errMsg)
	}
	if _, errMsg := d.tool("update_task_status", map[string]any{"task_id": draft["id"], "session_id": session.ID, "status": "COMPLETED", "logs": "done by the agent"}); errMsg != "" {
		t.Errorf("update_task_status: %s", errMsg)
	}
	if got := d.waitStatus(draft["id"], "COMPLETED"); !strings.Contains(got.Logs, "done by the agent") {
		t.Errorf("the agent's report is the task log: %q", got.Logs)
	}

	if _, errMsg := d.tool("deregister_ai_session", map[string]any{"session_id": session.ID}); errMsg != "" {
		t.Errorf("deregister_ai_session: %s", errMsg)
	}
	if got := d.mustTool("purge_disconnected_sessions", nil); got["purged"] == nil {
		t.Errorf("purge_disconnected_sessions = %v (a session disconnected a moment ago is kept for two hours)", got)
	}
	var second struct {
		ID string `json:"id"`
	}
	d.do(http.MethodPost, "/api/ai-sessions", map[string]any{"agentName": "tool-agent-2", "source": "http", "projectPath": project}, &second)
	if _, errMsg := d.tool("terminate_ai_session", map[string]any{"session_id": second.ID}); errMsg != "" {
		t.Errorf("terminate_ai_session: %s", errMsg)
	}
}

// The operator tools report on a fresh daemon and manage a provider configuration end to end.
func TestMCPToolsReportOnTheDaemonAndManageProviderConfigs(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()
	mustWrite(t, filepath.Join(project, ".nexus", "plans", "PLAN-1.md"), "# plan\nstatus: in-progress\n")

	if got := d.mustTool("health", nil); got["status"] != "ok" {
		t.Errorf("health = %v", got)
	}
	if text, _ := d.tool("list_workspaces", nil); text == "" {
		t.Error("list_workspaces answered nothing")
	}
	if got := d.mustTool("get_operations", map[string]any{"projectPath": project}); got["services"] == nil {
		t.Errorf("get_operations has no services: %v", got)
	}
	for _, name := range []string{"discover_providers", "get_discovered_agents"} {
		if _, errMsg := d.tool(name, nil); errMsg != "" {
			t.Errorf("%s: %s", name, errMsg)
		}
	}
	if got := d.mustTool("get_discovered_plans", map[string]any{"projectPath": project}); got["fileCount"] == nil {
		t.Errorf("get_discovered_plans = %v", got)
	}
	if _, errMsg := d.tool("promote_provider", map[string]any{"id": "no-such-provider"}); errMsg == "" {
		t.Error("promote_provider accepted a provider that was never discovered")
	}

	created := d.mustTool("add_provider_config", map[string]any{"kind": "ollama", "name": "tool-cfg", "base_url": "http://127.0.0.1:1", "enabled": false})
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("add_provider_config = %v", created)
	}
	if got := d.mustTool("update_provider_config", map[string]any{"id": id, "kind": "ollama", "name": "tool-cfg-renamed"}); got["name"] != "tool-cfg-renamed" {
		t.Errorf("update_provider_config = %v", got)
	}
	if _, errMsg := d.tool("remove_provider_config", map[string]any{"id": id}); errMsg != "" {
		t.Errorf("remove_provider_config: %s", errMsg)
	}
	if text, _ := d.tool("list_provider_configs", nil); strings.Contains(text, id) {
		t.Errorf("the removed configuration is still listed: %s", text)
	}
}

// The knowledge tools take a project from init through listing, search context, export, refresh and removal.
func TestMCPToolsManageAProjectsKnowledge(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()
	mustWrite(t, filepath.Join(project, "CLAUDE.md"), "# Project\n\n## Rules\nAlways write the failing test first.\n")
	mustWrite(t, filepath.Join(project, "notes.md"), "# Notes\n\nThe cache is invalidated by version.\n")

	if got := d.mustTool("init_project", map[string]any{"projectPath": project}); got == nil {
		t.Fatal("init_project answered nothing")
	}
	d.mustTool("ingest_knowledge", map[string]any{"projectPath": project, "filePath": "notes.md", "kind": "learning"})
	if got := d.mustTool("get_brain_status", map[string]any{"projectPath": project}); got["entryCount"] == nil && got["entries"] == nil && len(got) == 0 {
		t.Errorf("get_brain_status = %v", got)
	}
	listed, _ := d.tool("list_knowledge", map[string]any{"projectPath": project})
	if !strings.Contains(listed, "cache") {
		t.Errorf("list_knowledge lacks the ingested note: %s", listed)
	}
	if text, errMsg := d.tool("get_focused_context", map[string]any{"projectPath": project, "question": "how is the cache invalidated"}); errMsg != "" || !strings.Contains(text, "cache") {
		t.Errorf("get_focused_context: %q %s", text, errMsg)
	}
	if text, errMsg := d.tool("get_file_map", map[string]any{"projectPath": project}); errMsg != "" || text == "" {
		t.Errorf("get_file_map: %q %s", text, errMsg)
	}
	if text, errMsg := d.tool("export_knowledge", map[string]any{"projectPath": project}); errMsg != "" || !strings.Contains(text, "notes.md") {
		t.Errorf("export_knowledge: %q %s", text, errMsg)
	}
	if err := os.Remove(filepath.Join(project, "notes.md")); err != nil {
		t.Fatal(err)
	}
	if text, errMsg := d.tool("refresh_knowledge", map[string]any{"projectPath": project, "dryRun": true}); errMsg != "" || !strings.Contains(text, "missing") {
		t.Errorf("refresh_knowledge must report the removed file as missing: %q %s", text, errMsg)
	}

	var entries []struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal([]byte(listed), &entries)
	if len(entries) == 0 {
		t.Fatalf("no entry to delete in %s", listed)
	}
	if _, errMsg := d.tool("delete_knowledge", map[string]any{"id": entries[0].ID}); errMsg != "" {
		t.Errorf("delete_knowledge: %s", errMsg)
	}
	if text, errMsg := d.tool("purge_knowledge", map[string]any{"projectPath": project, "all": true}); errMsg != "" || text == "" {
		t.Errorf("purge_knowledge: %q %s", text, errMsg)
	}
}

// Every tool the daemon lists is called by name in at least one e2e test, so a new tool cannot ship without a
// black-box call. The names are read from the real daemon's tools/list.
func TestEveryMCPToolIsCalledByAnE2ETest(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	_, resp := d.rpcAt("?tools=all", "tools/list", map[string]any{})
	tools, _ := resp["result"].(map[string]any)["tools"].([]any)
	if len(tools) == 0 {
		t.Fatalf("tools/list answered no tools: %v", resp)
	}
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	var sources strings.Builder
	for _, f := range files {
		b, _ := os.ReadFile(f)
		sources.Write(b)
	}
	for _, tool := range tools {
		name := tool.(map[string]any)["name"].(string)
		if !regexp.MustCompile(`"` + regexp.QuoteMeta(name) + `"`).MatchString(sources.String()) {
			t.Errorf("no e2e test calls the MCP tool %q", name)
		}
	}
}

// The default tools/list is the lean core profile; ?tools=all lists everything; search_tools and call_tool reach
// the tools the core profile leaves out.
func TestDaemonListsTheCoreProfileAndReachesHiddenToolsByName(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	names := func(query string) map[string]bool {
		_, resp := d.rpcAt(query, "tools/list", map[string]any{})
		tools, _ := resp["result"].(map[string]any)["tools"].([]any)
		out := map[string]bool{}
		for _, tool := range tools {
			out[tool.(map[string]any)["name"].(string)] = true
		}
		return out
	}
	core, all := names(""), names("?tools=all")
	if len(core) < 10 || len(core) > 20 || !core["submit_task"] || !core["search_tools"] || !core["call_tool"] || core["add_provider_config"] {
		t.Errorf("the default list is not the core profile: %v", core)
	}
	if len(all) <= len(core)*2 || !all["add_provider_config"] {
		t.Errorf("?tools=all must list every tool, got %d against %d", len(all), len(core))
	}
	found, errMsg := d.tool("search_tools", map[string]any{"query": "provider config"})
	if errMsg != "" || !strings.Contains(found, "add_provider_config") {
		t.Errorf("search_tools: %q %s", found, errMsg)
	}
	listed, errMsg := d.tool("call_tool", map[string]any{"name": "list_provider_configs", "arguments": map[string]any{}})
	direct, _ := d.tool("list_provider_configs", nil)
	if errMsg != "" || listed != direct {
		t.Errorf("call_tool differs from calling the tool: %q %s vs %q", listed, errMsg, direct)
	}
}
