package mcp

import "encoding/json"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// Instructions is surfaced by MCP clients (e.g. Claude Desktop, Cursor) as a
	// system-level hint that tells the AI how to start working with this server.
	Instructions string `json:"instructions,omitempty"`
}

type capabilities struct {
	Tools map[string]any `json:"tools"`
}

type initializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    capabilities `json:"capabilities"`
	ServerInfo      serverInfo   `json:"serverInfo"`
}

type propertyItems struct {
	Type string `json:"type"`
}

type property struct {
	Type        string         `json:"type"`
	Description string         `json:"description"`
	Items       *propertyItems `json:"items,omitempty"` // required by JSON Schema when type=="array"
}

type inputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

type toolDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema inputSchema `json:"inputSchema"`
}

type contentItem struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callToolResult struct {
	Content []contentItem `json:"content"`
}

// mcpError is a sentinel error that carries an MCP error code so that
// handleToolCall can write the correct JSON-RPC error instead of -32603.
type mcpError struct {
	code int
	msg  string
}

// Error returns the message of the tool error that is shown to the client.
func (e *mcpError) Error() string { return e.msg }
