package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
)

// Tool profiles decide how much of the catalogue tools/list sends. Every request of every session carries
// the definitions that are listed, so the default lists only the tools of the daily workflow and leaves
// the rest to search_tools and call_tool. tools/call accepts every tool in either profile.
const (
	// ProfileCore lists the daily-workflow tools plus search_tools and call_tool.
	ProfileCore = "core"
	// ProfileAll lists every tool.
	ProfileAll = "all"
)

// coreTools are the tools listed by the core profile.
var coreTools = map[string]bool{
	"submit_task": true, "get_task": true, "wait_for_task": true, "get_queue": true, "cancel_task": true,
	"create_draft": true, "promote_task": true, "update_task": true, "get_missions": true,
	"get_onboarding_context": true, "get_focused_context": true, "search_knowledge": true,
	"ingest_knowledge": true, "search_tools": true, "call_tool": true,
}

// profileOf picks the profile of a request: ?tools=all or ?tools=core on the MCP URL, else the daemon's
// NEXUS_MCP_TOOLS, else core.
func profileOf(r *http.Request) string {
	for _, v := range []string{r.URL.Query().Get("tools"), os.Getenv("NEXUS_MCP_TOOLS")} {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case ProfileAll:
			return ProfileAll
		case ProfileCore:
			return ProfileCore
		}
	}
	return ProfileCore
}

// profileTools returns the tools a profile lists, in catalogue order. A server that holds only a part of
// the catalogue (the standalone brain server) lists all of what it has.
func profileTools(profile string, all []toolDef) []toolDef {
	if profile == ProfileAll || !hasTool(all, "call_tool") {
		return all
	}
	out := make([]toolDef, 0, len(coreTools))
	for _, t := range all {
		if coreTools[t.Name] {
			out = append(out, t)
		}
	}
	return out
}

// hasTool reports whether a list holds a tool of that name.
func hasTool(list []toolDef, name string) bool {
	for _, t := range list {
		if t.Name == name {
			return true
		}
	}
	return false
}

// CoreToolNames lists the names of the core profile, sorted, for the budget report and the docs.
func CoreToolNames() []string {
	names := make([]string, 0, len(coreTools))
	for n := range coreTools {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// metaToolDefs lists search_tools and call_tool, the two tools that keep every other tool reachable when
// the profile does not list it.
func metaToolDefs() []toolDef {
	return []toolDef{
		{
			Name:        "search_tools",
			Description: "Find tools by keyword (the list is short on purpose). Returns up to 5 matches with their input schemas; run one with call_tool.",
			InputSchema: inputSchema{Type: "object", Properties: map[string]property{
				"query": {Type: "string", Description: "Keywords, e.g. \"provider config\" or \"purge knowledge\"."},
			}, Required: []string{"query"}},
		},
		{
			Name:        "call_tool",
			Description: "Run any Nexus tool by name, listed or not (see search_tools).",
			InputSchema: inputSchema{Type: "object", Properties: map[string]property{
				"name":      {Type: "string", Description: "The tool name."},
				"arguments": {Type: "object", Description: "The arguments of that tool."},
			}, Required: []string{"name"}},
		},
	}
}

// maxToolMatches is how many tools search_tools returns.
const maxToolMatches = 5

// toolSearchHit is one search_tools result.
type toolSearchHit struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema inputSchema `json:"inputSchema"`
}

// toolSearchArgs are the arguments of search_tools.
type toolSearchArgs struct {
	Query string `json:"query"`
}

// toolSearchScore weighs a name match above a description match.
func toolSearchScore(t toolDef, terms []string) int {
	name, desc, score := strings.ToLower(t.Name), strings.ToLower(t.Description), 0
	for _, term := range terms {
		switch {
		case strings.Contains(name, term):
			score += 3
		case strings.Contains(desc, term):
			score++
		}
	}
	return score
}

// toolSearchTerms turns a query into search terms: words, and the words of a snake_case name.
func toolSearchTerms(query string) []string {
	return strings.Fields(strings.ToLower(strings.ReplaceAll(query, "_", " ")))
}

// toolSearchTools implements search_tools over the whole catalogue.
func (*Server) toolSearchTools(raw json.RawMessage) (callToolResult, error) {
	var a toolSearchArgs
	if err := json.Unmarshal(raw, &a); err != nil || strings.TrimSpace(a.Query) == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "query is required"}
	}
	terms := toolSearchTerms(a.Query)
	type scored struct {
		hit   toolSearchHit
		score int
	}
	var found []scored
	for _, t := range toolList() {
		if s := toolSearchScore(t, terms); s > 0 {
			found = append(found, scored{hit: toolSearchHit(t), score: s})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].score > found[j].score })
	hits := []toolSearchHit{}
	for i := 0; i < len(found) && i < maxToolMatches; i++ {
		hits = append(hits, found[i].hit)
	}
	data, _ := json.Marshal(hits) // plain strings and maps
	return textResult(string(data)), nil
}

// init registers call_tool here: its handler reads toolHandlers, so listing it in the map literal would be
// an initialisation cycle.
func init() { toolHandlers["call_tool"] = toolCallTool }

// toolCallArgs are the arguments of call_tool.
type toolCallArgs struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// toolCallTool implements call_tool: it runs the named tool exactly as tools/call would, including the
// workspace checks. It does not stream wait_for_task progress; call wait_for_task directly for that.
func toolCallTool(s *Server, c toolCall) (callToolResult, error) {
	var a toolCallArgs
	if err := json.Unmarshal(c.args, &a); err != nil || a.Name == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "name is required"}
	}
	handler, ok := toolHandlers[a.Name]
	if !ok || a.Name == "call_tool" {
		return callToolResult{}, &mcpError{code: codeMethodNotFound, msg: fmt.Sprintf("unknown tool: %s", a.Name)}
	}
	args := a.Arguments
	if s.workspaces != nil {
		checked, err := s.validateWorkspaceArguments(a.Name, args)
		if err != nil {
			return callToolResult{}, &mcpError{code: codeInvalidParams, msg: s.workspaceDenial(err)}
		}
		args = checked
	}
	return handler(s, toolCall{ctx: c.ctx, args: args})
}
