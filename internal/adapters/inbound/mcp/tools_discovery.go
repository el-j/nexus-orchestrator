package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
)

// toolGetDiscoveredAgents serves get_discovered_agents: the agents found on this machine.
func (s *Server) toolGetDiscoveredAgents(ctx context.Context) (callToolResult, error) {
	agents, err := s.orch.GetDiscoveredAgents(ctx)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_discovered_agents: %w", err)
	}
	b, _ := json.Marshal(agents)
	return textResult(string(b)), nil
}

// toolGetDiscoveredPlans serves get_discovered_plans: the plan files found in a project.
func (s *Server) toolGetDiscoveredPlans(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		ProjectPath string `json:"projectPath"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_discovered_plans: invalid arguments: %w", err)
	}
	files, err := s.orch.GetDiscoveredPlanFiles(ctx, p.ProjectPath)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_discovered_plans: %w", err)
	}

	byKind := map[string]int{}
	for _, f := range files {
		byKind[string(f.Kind)]++
	}

	activeTool := "unknown"
	if len(files) > 0 {
		if byKind[string(domain.PlanFileKindNexus)] > 0 {
			activeTool = string(domain.PlanFileKindNexus)
		} else {
			maxCount := 0
			for k, c := range byKind {
				if c > maxCount {
					maxCount = c
					activeTool = k
				}
			}
		}
	}

	response := struct {
		ProjectPath string                      `json:"projectPath"`
		FileCount   int                         `json:"fileCount"`
		ByKind      map[string]int              `json:"byKind"`
		ActiveTool  string                      `json:"activeTool"`
		Files       []domain.DiscoveredPlanFile `json:"files"`
	}{
		ProjectPath: p.ProjectPath,
		FileCount:   len(files),
		ByKind:      byKind,
		ActiveTool:  activeTool,
		Files:       files,
	}
	data, _ := json.Marshal(response)
	return textResult(string(data)), nil
}

// toolDelegateToNexus serves delegate_to_nexus: a session hands its open work to the orchestrator.
func (s *Server) toolDelegateToNexus(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid delegate_to_nexus params"}
	}
	if p.SessionID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "session_id is required"}
	}
	instruction, err := s.orch.DelegateToNexus(ctx, p.SessionID)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: delegate_to_nexus: %w", err)
	}
	b, _ := json.Marshal(map[string]string{"instruction": instruction})
	return textResult(string(b)), nil
}
