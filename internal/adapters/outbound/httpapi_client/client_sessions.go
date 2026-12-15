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
	return fetch[domain.AISession](ctx, r, call{op: "register ai session", method: http.MethodPost, path: "/api/ai-sessions", body: s, ok: statusCreated})
}

// ListAISessions returns all persisted AI sessions.
func (r *Client) ListAISessions(ctx context.Context) ([]domain.AISession, error) {
	return fetch[[]domain.AISession](ctx, r, call{op: "list ai sessions", method: http.MethodGet, path: "/api/ai-sessions"})
}

// DeregisterAISession marks a session disconnected.
func (r *Client) DeregisterAISession(ctx context.Context, id string) error {
	return r.send(ctx, call{op: "deregister ai session", method: http.MethodDelete, path: "/api/ai-sessions/" + esc(id), ok: statusNoBody, notFound: true}, nil)
}

// SetAISessionPreference sets the provider and model that do a session's work; empty values clear it.
func (r *Client) SetAISessionPreference(ctx context.Context, id, provider, model string) (domain.AISession, error) {
	body := map[string]string{"preferredProvider": provider, "preferredModel": model}
	return fetch[domain.AISession](ctx, r, call{op: "set ai session preference", method: http.MethodPatch, path: "/api/ai-sessions/" + esc(id), body: body, notFound: true})
}

// Missions returns the live snapshot of every task being worked on now.
func (r *Client) Missions(ctx context.Context) ([]domain.Mission, error) {
	return fetch[[]domain.Mission](ctx, r, call{op: "list missions", method: http.MethodGet, path: "/api/missions"})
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
	return fetch[[]domain.DiscoveredAgent](ctx, r, call{op: "get discovered agents", method: http.MethodGet, path: "/api/ai-sessions/discovered"})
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
	return fetch[[]domain.DiscoveredPlanFile](ctx, r, call{op: "get discovered plan files", method: http.MethodGet, path: "/api/plans/discovered" + query("projectPath", projectPath)})
}
