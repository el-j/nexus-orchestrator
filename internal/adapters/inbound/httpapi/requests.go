package httpapi

import "nexus-orchestrator/internal/core/domain"

// The JSON bodies the REST API reads. They are named types so the published contract can describe
// them: the contract is built from these types, not written beside them.

// taskRequest is the body of POST /api/tasks and POST /api/tasks/draft: a task, plus the workspace it
// belongs to when the daemon serves several.
type taskRequest struct {
	domain.Task
	WorkspaceID string `json:"workspaceId"`
}

// claimRequest is the body of POST /api/tasks/{id}/claim.
type claimRequest struct {
	SessionID string `json:"sessionId"`
}

// taskStatusRequest is the body of PUT /api/tasks/{id}/status, sent by the session that claimed the task.
type taskStatusRequest struct {
	SessionID string `json:"sessionId"`
	Status    string `json:"status"`
	Logs      string `json:"logs"`
}

// heartbeatRequest is the body of POST /api/tasks/{id}/heartbeat. "sessionId" is canonical;
// "session_id" is accepted for older callers and the MCP parameter naming.
type heartbeatRequest struct {
	SessionID       string `json:"sessionId"`
	LegacySessionID string `json:"session_id"`
}

// ingestFileRequest is the body of POST /api/brain/ingest.
type ingestFileRequest struct {
	ProjectPath string `json:"projectPath"`
	FilePath    string `json:"filePath"`
}

// ingestContentRequest is the body of POST /api/brain/ingest-content.
type ingestContentRequest struct {
	ProjectPath string `json:"projectPath"`
	Name        string `json:"name"`
	Content     string `json:"content"`
}

// initProjectRequest is the body of POST /api/brain/init.
type initProjectRequest struct {
	ProjectPath  string `json:"projectPath"`
	ClaudeMDPath string `json:"claudeMDPath"`
}

// terminateRequest is the optional body of POST /api/ai-sessions/{id}/terminate.
type terminateRequest struct {
	Force bool `json:"force"`
}

// sessionPreferenceRequest is the body of PATCH /api/ai-sessions/{id}: the provider and model that do the
// session's work. Both empty clears the choice.
type sessionPreferenceRequest struct {
	PreferredProvider string `json:"preferredProvider"`
	PreferredModel    string `json:"preferredModel"`
}

// taskAcceptedReply is the reply to POST /api/tasks: the id of the task and its status.
type taskAcceptedReply struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

// providerRegisteredReply is the reply to POST /api/providers: the name and kind that were registered. It is
// not the status record that GET /api/providers lists (no active flag, no models).
type providerRegisteredReply struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}
