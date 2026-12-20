// Package ports defines the hexagonal architecture port interfaces for nexusOrchestrator.
// Inbound ports (Orchestrator) are implemented by core services.
// Outbound ports (LLMClient, TaskRepository, FileWriter, SessionRepository) are implemented by adapters.
package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// --- Outbound Ports (Driven Adapters) ---

// PolicyManager is what the inbound adapters need to read and change a project's .nexus/policy.json
// (ladder, budgets, quota threshold, context and history budgets, rules).
type PolicyManager interface {
	// GetProjectPolicy returns the project's policy; the bool is false when it has none.
	GetProjectPolicy(ctx context.Context, projectPath string) (domain.ProjectPolicy, bool, error)
	// SetProjectPolicy validates and writes the project's policy.
	SetProjectPolicy(ctx context.Context, projectPath string, p domain.ProjectPolicy) error
}

// AutoModeManager drives Project Auto-Mode: autonomous end-to-end Brain -> Plan -> Execute -> Verify -> Learn loops.
type AutoModeManager interface {
	// StartAutoMode starts an autonomous loop for req.ProjectPath and returns its initial run snapshot.
	StartAutoMode(ctx context.Context, req domain.AutoModeRequest) (domain.AutoModeRun, error)
	// GetAutoModeRun returns the current snapshot of the auto-mode run with id.
	GetAutoModeRun(id string) (domain.AutoModeRun, error)
	// ListAutoModeRuns returns all runs (newest first), optionally filtered to projectPath when non-empty.
	ListAutoModeRuns(projectPath string) []domain.AutoModeRun
	// StopAutoMode cancels an active auto-mode run and its pending tasks.
	StopAutoMode(id string) error
}

// --- Inbound Ports (Driving Adapters) ---

// PromoteResult is returned by PromoteTask.
type PromoteResult struct {
	Promoted bool   `json:"promoted"`
	Warning  string `json:"warning,omitempty"`
}

// Orchestrator is the primary inbound port that the UI, CLI, and HTTP API call.
type Orchestrator interface {
	SubmitTask(task domain.Task) (string, error)
	// GetTask returns the task with the given ID, or domain.ErrNotFound.
	GetTask(id string) (domain.Task, error)
	GetQueue() ([]domain.Task, error)
	// GetQueueForProject returns QUEUED and PROCESSING tasks scoped to a single project.
	// Use this instead of GetQueue when a project-isolated view is required (e.g. external MCP agents).
	GetQueueForProject(projectPath string) ([]domain.Task, error)
	// GetAllTasks returns every task regardless of status.
	GetAllTasks() ([]domain.Task, error)
	// GetTasksForProject returns all tasks (any status) scoped to the given project path.
	GetTasksForProject(projectPath string) ([]domain.Task, error)
	// GetProviders returns a snapshot of all registered LLM backends and their liveness.
	GetProviders() ([]ProviderInfo, error)
	// GetRuntimeConfig returns the current effective runtime config. Tokens are
	// included for internal use; adapters should mask secrets in responses.
	GetRuntimeConfig(ctx context.Context) (domain.RuntimeConfig, error)
	// UpdateRuntimeConfig applies a partial update to the runtime config and
	// persists it when a repository is configured.
	UpdateRuntimeConfig(ctx context.Context, update domain.RuntimeConfigUpdate) (domain.RuntimeConfig, error)
	CancelTask(id string) error
	// RegisterCloudProvider dynamically adds a new LLM backend using the supplied
	// configuration. Returns an error if the kind is unknown or the name is already
	// registered.
	RegisterCloudProvider(cfg domain.ProviderConfig) error
	// RemoveProvider deregisters the provider with the given name.
	// Returns domain.ErrNotFound when no provider with that name exists.
	RemoveProvider(providerName string) error
	// GetProviderModels returns the model catalogue of the named provider.
	// Returns domain.ErrNotFound when no provider with that name exists.
	GetProviderModels(providerName string) ([]string, error)
	// AddProviderConfig persists a new provider configuration and registers the
	// adapter when Enabled is true. Returns the saved config with the generated ID.
	AddProviderConfig(ctx context.Context, cfg domain.ProviderConfig) (domain.ProviderConfig, error)
	// UpdateProviderConfig overwrites an existing provider configuration identified
	// by cfg.ID and refreshes the in-process adapter registration.
	UpdateProviderConfig(ctx context.Context, cfg domain.ProviderConfig) (domain.ProviderConfig, error)
	// RemoveProviderConfig deletes the persisted provider configuration with the
	// given ID and deregisters its adapter from the discovery service.
	RemoveProviderConfig(ctx context.Context, id string) error
	// ListProviderConfigs returns all persisted provider configuration records.
	ListProviderConfigs(ctx context.Context) ([]domain.ProviderConfig, error)
	// GetDiscoveredProviders returns auto-detected AI tools from the local system
	// that have NOT yet been promoted to active/configured providers.
	GetDiscoveredProviders() ([]domain.DiscoveredProvider, error)
	// TriggerScan requests an immediate re-scan and returns the discovered providers.
	TriggerScan(ctx context.Context) ([]domain.DiscoveredProvider, error)
	// PromoteProvider converts a discovered provider into an active registered backend.
	PromoteProvider(ctx context.Context, discoveredID string) error
	// CreateDraft creates a task with StatusDraft. It does NOT enter the execution queue.
	CreateDraft(task domain.Task) (string, error)
	// GetBacklog returns DRAFT and BACKLOG tasks for the given project, ordered by priority then creation time.
	GetBacklog(projectPath string) ([]domain.Task, error)
	// PromoteTask transitions a DRAFT or BACKLOG task to QUEUED and enqueues it.
	PromoteTask(id string) (PromoteResult, error)
	// UpdateTask updates mutable fields (instruction, priority, providerName, tags, status) on an existing task.
	UpdateTask(id string, updates domain.Task) (domain.Task, error)
	// RegisterAISession registers a new external AI agent session and persists it.
	// If ExternalID is set and a session with that ExternalID already exists, it
	// updates the existing session's last activity and returns it (idempotent).
	RegisterAISession(ctx context.Context, s domain.AISession) (domain.AISession, error)
	// ListAISessions returns all persisted AI agent sessions.
	ListAISessions(ctx context.Context) ([]domain.AISession, error)
	// DeregisterAISession marks the session identified by id as disconnected.
	DeregisterAISession(ctx context.Context, id string) error
	// SetAISessionPreference sets the provider and model that do the work of a session; tasks of the
	// session that name no provider inherit them. An empty provider clears the choice. Returns
	// domain.ErrNotFound for an unknown session and domain.ErrInvalidRequest for an unregistered provider.
	SetAISessionPreference(ctx context.Context, id, provider, model string) (domain.AISession, error)
	// Missions returns the live snapshot of every task being worked on now, the oldest first.
	Missions(ctx context.Context) ([]domain.Mission, error)
	// TerminateAISession attempts to gracefully shut down or force kill the
	// external agent process associated with the given session ID.
	TerminateAISession(ctx context.Context, id string, force bool) error
	// HeartbeatAISession refreshes the last-activity timestamp of a session.
	HeartbeatAISession(ctx context.Context, id string) error
	// ClaimTask assigns a QUEUED task to the given AI session, transitioning it to PROCESSING.
	// Returns domain.ErrNotFound if the task or session does not exist.
	ClaimTask(ctx context.Context, taskID string, sessionID string) (domain.Task, error)
	// UpdateTaskStatus allows an external AI session to report task completion or failure.
	// Only the session that claimed the task (matching AISessionID) may update its status.
	UpdateTaskStatus(ctx context.Context, taskID string, sessionID string, status domain.TaskStatus, logs string) (domain.Task, error)
	// HeartbeatTask keeps a PROCESSING task alive, preventing the watchdog from failing it.
	HeartbeatTask(ctx context.Context, taskID string, sessionID string) error
	// PurgeDisconnectedSessions deletes all AI sessions with status "disconnected"
	// that have been inactive for more than 2 hours. Returns the count deleted.
	PurgeDisconnectedSessions(ctx context.Context) (int, error)
	// GetDiscoveredAgents returns agents detected by the last AgentScanner run,
	// triggering an on-demand scan if the cache is older than 30 seconds.
	GetDiscoveredAgents(ctx context.Context) ([]domain.DiscoveredAgent, error)
	// DelegateToNexus marks the AISession as delegated to the orchestrator queue
	// and returns a canonical delegation instruction string for the caller to deliver
	// to the external agent. Returns domain.ErrNotFound if sessionID does not exist.
	DelegateToNexus(ctx context.Context, sessionID string) (string, error)
	// GetDiscoveredPlanFiles returns plan/task/orchestration files found near projectPath.
	GetDiscoveredPlanFiles(ctx context.Context, projectPath string) ([]domain.DiscoveredPlanFile, error)
}
