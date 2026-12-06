package httpapi_client

import (
	"context"
	"net/http"
	"nexus-orchestrator/internal/core/domain"
)

type terminateAISessionRequest struct {
	Force bool `json:"force"`
}

type sessionIDRequest struct {
	SessionID string `json:"sessionId"`
}

// RegisterAISession registers (or refreshes) an external agent session.
func (r *Client) RegisterAISession(ctx context.Context, s domain.AISession) (domain.AISession, error) {
	var out domain.AISession
	err := r.send(ctx, call{op: "register ai session", method: http.MethodPost, path: "/api/ai-sessions", body: s, ok: statusCreated}, &out)
	return out, err
}

// ListAISessions returns all persisted AI sessions.
func (r *Client) ListAISessions(ctx context.Context) ([]domain.AISession, error) {
	var out []domain.AISession
	err := r.send(ctx, call{op: "list ai sessions", method: http.MethodGet, path: "/api/ai-sessions"}, &out)
	return out, err
}

// DeregisterAISession marks a session disconnected.
func (r *Client) DeregisterAISession(ctx context.Context, id string) error {
	return r.send(ctx, call{op: "deregister ai session", method: http.MethodDelete, path: "/api/ai-sessions/" + esc(id), ok: statusNoBody, notFound: true}, nil)
}

// TerminateAISession asks the daemon to stop the agent process behind a session.
func (r *Client) TerminateAISession(ctx context.Context, id string, force bool) error {
	return r.send(ctx, call{op: "terminate ai session", method: http.MethodPost, path: "/api/ai-sessions/" + esc(id) + "/terminate", body: terminateAISessionRequest{Force: force}, ok: statusOKOrNil, notFound: true}, nil)
}

// HeartbeatAISession refreshes a session's last-activity timestamp.
func (r *Client) HeartbeatAISession(ctx context.Context, id string) error {
	return r.send(ctx, call{op: "heartbeat ai session", method: http.MethodPost, path: "/api/ai-sessions/" + esc(id) + "/heartbeat", ok: statusNoBody, notFound: true}, nil)
}

// PurgeDisconnectedSessions deletes long-disconnected sessions and returns how many.
func (r *Client) PurgeDisconnectedSessions(ctx context.Context) (int, error) {
	var out struct {
		Deleted int `json:"deleted"`
	}
	err := r.send(ctx, call{op: "purge disconnected sessions", method: http.MethodDelete, path: "/api/ai-sessions"}, &out)
	return out.Deleted, err
}

// GetDiscoveredAgents returns AI agent processes found on the machine.
func (r *Client) GetDiscoveredAgents(ctx context.Context) ([]domain.DiscoveredAgent, error) {
	var out []domain.DiscoveredAgent
	err := r.send(ctx, call{op: "get discovered agents", method: http.MethodGet, path: "/api/ai-sessions/discovered"}, &out)
	return out, err
}

// DelegateToNexus marks a session as delegated and returns the agent instruction text.
func (r *Client) DelegateToNexus(ctx context.Context, sessionID string) (string, error) {
	var out struct {
		Instruction string `json:"instruction"`
	}
	err := r.send(ctx, call{op: "delegate to nexus", method: http.MethodPost, path: "/api/ai-sessions/" + esc(sessionID) + "/delegate", notFound: true}, &out)
	return out.Instruction, err
}

// GetDiscoveredPlanFiles returns plan/task files found near projectPath.
func (r *Client) GetDiscoveredPlanFiles(ctx context.Context, projectPath string) ([]domain.DiscoveredPlanFile, error) {
	var out []domain.DiscoveredPlanFile
	err := r.send(ctx, call{op: "get discovered plan files", method: http.MethodGet, path: "/api/plans/discovered" + query("projectPath", projectPath)}, &out)
	return out, err
}
