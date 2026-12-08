package mcp

import (
	"context"
	"encoding/json"
)

// operationsToolDefs describes the operations report.
func operationsToolDefs() []toolDef {
	return []toolDef{{
		Name: "get_operations",
		Description: "Operator report: readiness per service, backlog by status, recent failures, routing (providers that can take work), " +
			"model cost of the last 24 hours and, with projectPath, the project brain's ingestion state. Carries no prompts or secrets.",
		InputSchema: inputSchema{
			Type: "object",
			Properties: map[string]property{
				"projectPath": {Type: "string", Description: "Optional project path; adds the ingestion state of that project's brain."},
			},
		},
	}}
}

// toolGetOperations answers get_operations.
func (s *Server) toolGetOperations(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var in struct {
		ProjectPath string `json:"projectPath"`
	}
	if err := decodeOptionalArgs(args, &in); err != nil {
		return callToolResult{}, err
	}
	report, err := s.operations.GetOperations(ctx, in.ProjectPath)
	return reportResult("get_operations", report, err)
}
