package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// reportResult wraps a report as the tool's text result.
func reportResult(tool string, report any, err error) (callToolResult, error) {
	if err != nil {
		return callToolResult{}, fmt.Errorf("%s: %w", tool, err)
	}
	data, _ := json.Marshal(report) // plain structs always encode
	return textResult(string(data)), nil
}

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
	return optionalStringReport(ctx, "get_capabilities", "clientContract", args, s.capabilities.GetCapabilities)
}

// optionalStringReport decodes one optional string argument, passes it to get and returns the report as
// the tool result. It serves the read-only report tools that take a single optional filter.
func optionalStringReport[T any](ctx context.Context, tool, key string, args json.RawMessage, get func(context.Context, string) (T, error)) (callToolResult, error) {
	var in map[string]json.RawMessage
	if err := decodeOptionalArgs(args, &in); err != nil {
		return callToolResult{}, err
	}
	var value string
	if raw, ok := in[key]; ok {
		if err := decodeOptionalArgs(raw, &value); err != nil {
			return callToolResult{}, err
		}
	}
	report, err := get(ctx, value)
	return reportResult(tool, report, err)
}
