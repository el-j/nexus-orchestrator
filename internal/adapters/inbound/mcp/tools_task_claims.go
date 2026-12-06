package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"time"
)

// toolClaimTask serves claim_task: a session takes a queued task to work on itself.
func (s *Server) toolClaimTask(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		TaskID    string `json:"task_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid claim_task params"}
	}
	if p.TaskID == "" || p.SessionID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "task_id and session_id are required"}
	}
	task, err := s.orch.ClaimTask(ctx, p.TaskID, p.SessionID)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: claim_task: %w", err)
	}
	b, _ := json.Marshal(task)
	return textResult(string(b)), nil
}

// toolUpdateTaskStatus serves update_task_status: the claiming session reports progress, a result or a
// failure.
func (s *Server) toolUpdateTaskStatus(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		TaskID       string  `json:"task_id"`
		SessionID    string  `json:"session_id"`
		Status       string  `json:"status"`
		Logs         string  `json:"logs"`
		TokensIn     int     `json:"tokens_in,omitempty"`
		TokensOut    int     `json:"tokens_out,omitempty"`
		CachedTokens int     `json:"cached_tokens,omitempty"`
		CostUSD      float64 `json:"cost_usd,omitempty"`
		Model        string  `json:"model,omitempty"`
		Provider     string  `json:"provider,omitempty"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid update_task_status params"}
	}
	if p.TaskID == "" || p.SessionID == "" || p.Status == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "task_id, session_id, and status are required"}
	}
	if p.Status != "COMPLETED" && p.Status != "FAILED" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "status must be COMPLETED or FAILED"}
	}
	task, err := s.orch.UpdateTaskStatus(ctx, p.TaskID, p.SessionID, domain.TaskStatus(p.Status), p.Logs)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: update_task_status: %w", err)
	}
	if p.TokensIn > 0 || p.TokensOut > 0 {
		if q, ok := s.orch.(ports.UsageRecorder); ok {
			prov := p.Provider
			if prov == "" {
				prov = "Agent"
			}
			_ = q.RecordUsage(ctx, domain.UsageRecord{
				At:          time.Now(),
				TaskID:      task.ID,
				ProjectPath: task.ProjectPath,
				Provider:    prov,
				Role:        task.Role,
				Usage: domain.Usage{
					Model:        p.Model,
					InputTokens:  p.TokensIn,
					OutputTokens: p.TokensOut,
					CachedTokens: p.CachedTokens,
					CostUSD:      p.CostUSD,
				},
			})
		}
	}
	b, _ := json.Marshal(task)
	return textResult(string(b)), nil
}

// toolHeartbeatTask serves heartbeat_task: it keeps a claimed task from being released as stale.
func (s *Server) toolHeartbeatTask(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		TaskID    string `json:"task_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid heartbeat_task params"}
	}
	if p.TaskID == "" || p.SessionID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "task_id and session_id are required"}
	}
	if err := s.orch.HeartbeatTask(ctx, p.TaskID, p.SessionID); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: heartbeat_task: %w", err)
	}
	b, _ := json.Marshal(map[string]bool{"ok": true})
	return textResult(string(b)), nil
}
