package mcp

// ToolInfo describes one MCP tool for the published contract.
type ToolInfo struct {
	// Name is the tool name a client passes to tools/call.
	Name string `json:"name"`
	// Description says what the tool does.
	Description string `json:"description"`
	// InputSchema is the JSON Schema of the tool's arguments.
	InputSchema any `json:"inputSchema"`
	// InBrainServer is true for the tools that the standalone brain server (nexus-brain) also serves.
	InBrainServer bool `json:"brainServer"`
}

// Catalogue lists every tool the daemon's MCP server offers, in the order tools/list returns them,
// and marks the ones the standalone brain server offers too. The published contract is built from
// it, so a tool added here is in the contract, and a test fails until the contract is regenerated.
func Catalogue() []ToolInfo {
	inBrain := map[string]bool{}
	for _, t := range brainToolDefs() {
		inBrain[t.Name] = true
	}
	list := toolList()
	out := make([]ToolInfo, 0, len(list))
	for _, t := range list {
		out = append(out, ToolInfo{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema, InBrainServer: inBrain[t.Name]})
	}
	return out
}

// Endpoints lists the HTTP endpoints of the MCP server: the JSON-RPC endpoint, the legacy SSE pair and
// the health check.
func Endpoints() []string { return []string{"POST /mcp", "GET /sse", "POST /messages", "GET /health"} }
