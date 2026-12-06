package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// capabilityToolDefs describes the capability report.
func capabilityToolDefs() []toolDef {
	return []toolDef{{
		Name: "get_capabilities",
		Description: "Report the daemon's build, API (contract) version, authentication mode and which optional capabilities it supports, " +
			"including the ones it does not. Pass clientContract to learn whether your client's contract version can use this daemon.",
		InputSchema: inputSchema{
			Type: "object",
			Properties: map[string]property{
				"clientContract": {Type: "string", Description: "Contract version the client was built against, as MAJOR.MINOR.PATCH. The reply then carries a compatibility verdict."},
			},
		},
	}}
}

// toolGetCapabilities answers get_capabilities.
func (s *Server) toolGetCapabilities(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var in struct {
		ClientContract string `json:"clientContract"`
	}
	if len(args) > 0 && string(args) != "null" {
		if err := json.Unmarshal(args, &in); err != nil {
			return callToolResult{}, fmt.Errorf("get_capabilities: invalid arguments: %w", err)
		}
	}
	report, err := s.capabilities.GetCapabilities(ctx, in.ClientContract)
	if err != nil {
		return callToolResult{}, fmt.Errorf("get_capabilities: %w", err)
	}
	data, _ := json.Marshal(report) // plain structs always encode
	return textResult(string(data)), nil
}
