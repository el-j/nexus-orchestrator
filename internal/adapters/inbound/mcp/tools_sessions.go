package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
)

// ----- Session & Agent Handlers -----

// toolRegisterSession serves register_session: an agent announces itself so Nexus can show and
// orchestrate it.
func (s *Server) toolRegisterSession(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		AgentName   string `json:"agent_name"`
		ProjectPath string `json:"project_path"`
		ExternalID  string `json:"external_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: register_session: invalid arguments: %w", err)
	}
	if p.AgentName == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "agent_name is required"}
	}
	session := domain.AISession{
		AgentName:   p.AgentName,
		Source:      domain.SessionSourceMCP,
		ProjectPath: p.ProjectPath,
		ExternalID:  p.ExternalID,
	}
	registered, err := s.orch.RegisterAISession(ctx, session)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: register_session: %w", err)
	}
	b, _ := json.Marshal(map[string]any{"session_id": registered.ID, "status": "registered"})
	return textResult(string(b)), nil
}

// aiSessionSummary gives a compact view of an AI session to save tokens.
type aiSessionSummary struct {
	ID        string `json:"id"`
	AgentName string `json:"agentName"`
	ModelID   string `json:"modelId,omitempty"`
	Status    string `json:"status"`
}

// toolGetAISessions serves get_ai_sessions: the sessions that are registered.
func (s *Server) toolGetAISessions(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		Compact bool `json:"compact,omitempty"`
	}
	if err := decodeOptionalArgs(args, &p); err != nil {
		return callToolResult{}, err
	}
	sessions, err := s.orch.ListAISessions(ctx)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: get_ai_sessions: %w", err)
	}
	if p.Compact {
		var list []aiSessionSummary
		for _, sess := range sessions {
			list = append(list, aiSessionSummary{
				ID:        sess.ID,
				AgentName: sess.AgentName,
				ModelID:   sess.ModelID,
				Status:    string(sess.Status),
			})
		}
		return jsonResult("get_ai_sessions", list)
	}
	return jsonResult("get_ai_sessions", sessions)
}

// toolTerminateAISession serves terminate_ai_session: it ends a registered session, with force when the
// process does not stop.
func (s *Server) toolTerminateAISession(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		SessionID string `json:"session_id"`
		Force     bool   `json:"force"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid terminate_ai_session params"}
	}
	if p.SessionID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "session_id is required"}
	}
	if err := s.orch.TerminateAISession(ctx, p.SessionID, p.Force); err != nil {
		return callToolResult{}, fmt.Errorf("mcp: terminate_ai_session: %w", err)
	}
	b, _ := json.Marshal(map[string]bool{"ok": true})
	return textResult(string(b)), nil
}

// toolSetAISessionPreference serves set_ai_session_preference: it chooses the provider and model that do
// a session's work. An empty provider clears the choice.
func (s *Server) toolSetAISessionPreference(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	var p struct {
		SessionID string `json:"session_id"`
		Provider  string `json:"provider"`
		Model     string `json:"model"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid set_ai_session_preference params"}
	}
	if p.SessionID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "session_id is required"}
	}
	session, err := s.orch.SetAISessionPreference(ctx, p.SessionID, p.Provider, p.Model)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: set_ai_session_preference: %w", err)
	}
	return jsonResult("set_ai_session_preference", session)
}

// toolDeregisterAISession serves deregister_ai_session: the agent says it is done.
func (s *Server) toolDeregisterAISession(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	id, err := requiredStringArg(args, "deregister_ai_session", "session_id")
	if err != nil {
		return callToolResult{}, err
	}
	return okResult("deregister_ai_session", s.orch.DeregisterAISession(ctx, id))
}

// toolHeartbeatAISession serves heartbeat_ai_session: it keeps a session from being marked
// disconnected.
func (s *Server) toolHeartbeatAISession(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	id, err := requiredStringArg(args, "heartbeat_ai_session", "session_id")
	if err != nil {
		return callToolResult{}, err
	}
	return okResult("heartbeat_ai_session", s.orch.HeartbeatAISession(ctx, id))
}

// toolPurgeDisconnectedSessions serves purge_disconnected_sessions: it removes the sessions that
// stopped answering.
func (s *Server) toolPurgeDisconnectedSessions(ctx context.Context) (callToolResult, error) {
	n, err := s.orch.PurgeDisconnectedSessions(ctx)
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: purge_disconnected_sessions: %w", err)
	}
	b, _ := json.Marshal(map[string]int{"purged": n})
	return textResult(string(b)), nil
}

// ----- Session & Agent Schema Definitions -----
