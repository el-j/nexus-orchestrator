// Package ports defines the hexagonal architecture port interfaces for nexusOrchestrator.
// Inbound ports (Orchestrator) are implemented by core services.
// Outbound ports (LLMClient, TaskRepository, FileWriter, SessionRepository) are implemented by adapters.
package ports

import (
	"context"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// --- Outbound Ports (Driven Adapters) ---

// LLMClient is the port for any language model backend (LM Studio, Ollama, etc.).
type LLMClient interface {
	// Ping reports whether the provider is reachable. Cancelling ctx aborts the probe.
	Ping(ctx context.Context) bool
	ProviderName() string
	// ActiveModel returns the model ID currently loaded or configured on this
	// provider.  Returns empty string when unknown.
	ActiveModel() string
	// BaseURL returns the configured endpoint URL for this provider.
	BaseURL() string
	GetAvailableModels(ctx context.Context) ([]string, error)
	// ContextLimit returns the maximum number of input tokens the currently
	// loaded model can accept.  Returns 0 if unknown; when 0, no pre-flight
	// token check is performed.
	ContextLimit(ctx context.Context) int
	// GenerateCode sends a single prompt and returns generated text.
	// Prefer Chat for multi-turn session-aware generation.
	// Cancelling ctx aborts the in-flight request.
	GenerateCode(ctx context.Context, prompt string) (string, error)
	// Chat sends a full conversation history and returns the assistant reply.
	// Used by OrchestratorService for per-project session isolation.
	// Cancelling ctx aborts the in-flight request.
	Chat(ctx context.Context, messages []domain.Message) (string, error)
}

// ChatStreamer is the optional LLMClient capability of delivering a reply piece by piece.
// ChatStream behaves like Chat and also calls onChunk with each piece as it arrives; the
// returned string is the complete reply. A client without it is called through Chat.
type ChatStreamer interface {
	ChatStream(ctx context.Context, messages []domain.Message, onChunk func(piece string)) (string, error)
}

// UsageReporter is the optional LLMClient capability of reporting what the last call consumed. The
// numbers are the provider's own, taken from its response. LastUsage returns ok=false until a call
// reported any. The engine reads it right after the call it made, one task at a time.
type UsageReporter interface {
	LastUsage() (domain.Usage, bool)
}

// QuotaReporter is the optional LLMClient capability of reporting the plan's own reading of how much of
// its allowance is used (see domain.QuotaReading). It is only available where the provider's client says
// so, today the Claude command-line tool.
type QuotaReporter interface {
	LastQuota() (domain.QuotaReading, bool)
}

// UsageRepository is the outbound port for the usage ledger: one record per model call.
type UsageRepository interface {
	// Record stores one call.
	Record(ctx context.Context, r domain.UsageRecord) error
	// Summarize adds the calls made at or after since up per provider, model and role,
	// largest consumers (input plus output tokens) first.
	Summarize(ctx context.Context, since time.Time) ([]domain.UsageSummary, error)
	// SummarizeForProject adds the calls made at or after since for a specific project.
	SummarizeForProject(ctx context.Context, since time.Time, projectPath string) ([]domain.UsageSummary, error)
}

// UsageQuerier is what the inbound adapters need to read the ledger.
type UsageQuerier interface {
	GetUsage(ctx context.Context, since time.Time) ([]domain.UsageSummary, error)
	GetUsageForProject(ctx context.Context, since time.Time, projectPath string) ([]domain.UsageSummary, error)
}

// UsageRecorder is what the inbound adapters need to write model call records to the ledger.
type UsageRecorder interface {
	RecordUsage(ctx context.Context, r domain.UsageRecord) error
}

// RoutingPreviewer is what the inbound adapters need to show how routing would order the providers for a
// role in a project (the ladder, cooldowns and quota readings applied).
type RoutingPreviewer interface {
	PreviewRouting(ctx context.Context, projectPath, role string) (domain.RoutingPreview, error)
}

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

// TaskRepository is the port for persisting and querying Tasks.
type TaskRepository interface {
	Save(ctx context.Context, t domain.Task) error
	GetByID(ctx context.Context, id string) (domain.Task, error)
	GetPending(ctx context.Context) ([]domain.Task, error)
	ClaimNextQueued(ctx context.Context) (domain.Task, error)
	// GetByProjectPath returns all tasks for the given project path.
	GetByProjectPath(ctx context.Context, projectPath string) ([]domain.Task, error)
	UpdateStatus(ctx context.Context, id string, status domain.TaskStatus) error
	UpdateStatusIfCurrent(ctx context.Context, id string, from, to domain.TaskStatus) (bool, error)
	// UpdateLogs replaces the Logs field on the task identified by id.
	UpdateLogs(ctx context.Context, id, logs string) error
	// GetAll returns every task, ordered by creation time descending.
	GetAll(ctx context.Context) ([]domain.Task, error)
	// GetByProjectPathAndStatus returns tasks for a project filtered by one or more statuses.
	GetByProjectPathAndStatus(ctx context.Context, projectPath string, statuses ...domain.TaskStatus) ([]domain.Task, error)
	// Update persists changes to an existing task's mutable fields.
	Update(ctx context.Context, t domain.Task) error
	// GetTasksBySessionID returns all tasks claimed by the given AI session.
	GetTasksBySessionID(ctx context.Context, sessionID string) ([]domain.Task, error)
	// GetStaleProcessing returns tasks in PROCESSING state longer than threshold.
	GetStaleProcessing(ctx context.Context, threshold time.Duration) ([]domain.Task, error)
}

// TaskOutputRepository persists and retrieves opt-in, immutable single-shot
// task output snapshots. CompleteWithOutput must commit the snapshot and the
// task's COMPLETED status atomically.
type TaskOutputRepository interface {
	CompleteWithOutput(ctx context.Context, output domain.TaskOutput) error
	GetTaskOutput(ctx context.Context, taskID string) (domain.TaskOutput, error)
}

// TaskOutputReader is an optional inbound capability for explicit output
// retrieval. It is separate from Orchestrator to keep existing client adapters
// and test doubles source-compatible.
type TaskOutputReader interface {
	GetTaskOutput(taskID string) (domain.TaskOutput, error)
}

// IdempotencyRecord is the durable result associated with one daemon-wide
// client key. ResultJSON is operation-specific (currently used for promotion).
type IdempotencyRecord struct {
	Operation     string
	RequestSHA256 string
	TaskID        string
	ResultJSON    string
}

// IdempotencyRepository provides atomic task/key persistence. Implementations
// must treat an expired key as absent and commit the task mutation and record
// together.
type IdempotencyRepository interface {
	FindIdempotency(ctx context.Context, key string) (IdempotencyRecord, error)
	SaveTaskWithIdempotency(ctx context.Context, task domain.Task, operation, key, requestSHA256 string, expiresAt time.Time) (IdempotencyRecord, bool, error)
	PromoteWithIdempotency(ctx context.Context, taskID, expectedStatus, key, requestSHA256, resultJSON string, expiresAt time.Time) (IdempotencyRecord, bool, error)
	GetTaskByIdempotencyKey(ctx context.Context, key string) (domain.Task, error)
	CleanupExpiredIdempotency(ctx context.Context, now time.Time) error
}

// IdempotentTaskOperations is an optional inbound capability for clients that
// supply a key. It keeps existing Orchestrator implementations source-compatible.
type IdempotentTaskOperations interface {
	SubmitTaskWithIdempotency(task domain.Task, key string) (taskID string, replayed bool, err error)
	PromoteTaskWithIdempotency(id, key string) (result PromoteResult, replayed bool, err error)
	GetTaskByIdempotencyKey(key string) (domain.Task, error)
}

// FileWriter is the port for reading context from disk and writing generated code back.
type FileWriter interface {
	WriteCodeToFile(projectPath, targetFile, code string) error
	ReadContextFiles(projectPath string, files []string) (string, error)
}

// ProjectExplorer is the optional FileWriter capability of browsing directories and searching files
// inside a project root. Implementations must keep all paths within projectPath.
type ProjectExplorer interface {
	// ListDir returns entry names (directories suffixed with "/") inside relDir under projectPath.
	ListDir(projectPath, relDir string) ([]string, error)
	// SearchFiles returns matching file paths or "path:line: text" hits for query under projectPath.
	SearchFiles(projectPath, query string) ([]string, error)
}

// CommandRunner is the port for executing verification commands within a project directory.
type CommandRunner interface {
	Run(ctx context.Context, dir string, command string) (string, error)
}

// --- Inbound Ports (Driving Adapters) ---

// ProviderInfo summarises the liveness status of a single LLM backend.
type ProviderInfo struct {
	Name             string    `json:"name"`
	Active           bool      `json:"active"`
	ActiveModel      string    `json:"activeModel,omitempty"`
	Models           []string  `json:"models,omitempty"`
	BaseURL          string    `json:"baseURL,omitempty"`
	Error            string    `json:"error,omitempty"`
	ContextLimit     int       `json:"contextLimit,omitempty"`
	TimeoutSec       int       `json:"timeoutSec,omitempty"`
	LastChecked      time.Time `json:"lastChecked"`
	ConsecutiveFails int       `json:"consecutiveFails,omitempty"`
	LatencyMs        int64     `json:"latencyMs,omitempty"`
	// RateLimited is true while the provider is cooling down after a rate limit, an exhausted quota or
	// an overload; RateLimitedUntil says when it is tried again and CooldownReason why.
	RateLimited      bool      `json:"rateLimited,omitempty"`
	RateLimitedUntil time.Time `json:"rateLimitedUntil,omitzero"`
	CooldownReason   string    `json:"cooldownReason,omitempty"`
	// Quota is the plan's own reading of its allowance (window, share used, reset time), where the
	// provider's client reports it; absent otherwise and once its window has reset.
	Quota     *domain.QuotaReading `json:"quota,omitempty"`
	LastError string               `json:"lastError,omitempty"`
}

// SessionRepository is the port for persisting per-project conversation history.
// ProjectPath (filepath.Clean'd) is the isolation key.
type SessionRepository interface {
	Save(ctx context.Context, s domain.Session) error
	// GetByProjectPath returns the session for the given project, or domain.ErrNotFound.
	GetByProjectPath(ctx context.Context, projectPath string) (domain.Session, error)
	// AppendMessage adds a message to the session for projectPath.
	// If no session exists for that path, one is created automatically.
	AppendMessage(ctx context.Context, projectPath string, msg domain.Message) error
}

// RuntimeConfigRepository persists runtime-managed configuration.
type RuntimeConfigRepository interface {
	// GetRuntimeConfig returns the persisted runtime config or domain.ErrNotFound.
	GetRuntimeConfig(ctx context.Context) (domain.RuntimeConfig, error)
	// SaveRuntimeConfig overwrites the persisted runtime config.
	SaveRuntimeConfig(ctx context.Context, cfg domain.RuntimeConfig) error
}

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

// EventType identifies a task lifecycle event.
type EventType string

// The EventType values broadcast to SSE subscribers and the UI.
const (
	EventTaskQueued     EventType = "task.queued"
	EventTaskProcessing EventType = "task.processing"
	EventTaskCompleted  EventType = "task.completed"
	EventTaskFailed     EventType = "task.failed"
	EventTaskCancelled  EventType = "task.cancelled"
	EventTaskTooLarge   EventType = "task.too_large"
	EventTaskNoProvider EventType = "task.no_provider"
	// EventTaskWaiting: every candidate provider is cooling down; the task waits until its reset.
	EventTaskWaiting EventType = "task.waiting"
	EventTaskDraft   EventType = "task.draft"
	EventTaskBacklog EventType = "task.backlog"
	EventTaskUpdated EventType = "task.updated"
	EventTaskStatus  EventType = "task.status"
	// EventTaskChunk carries a piece of the model's reply while it is being generated.
	EventTaskChunk EventType = "task.chunk"
	// EventTaskRestart tells subscribers to discard the text received so far: a new attempt
	// (retry, next provider, next agent turn) starts.
	EventTaskRestart EventType = "task.restart"
)

// TaskEvent is emitted by OrchestratorService on task lifecycle changes.
type TaskEvent struct {
	ID     int64             `json:"id,omitempty"`
	Type   EventType         `json:"type"`
	TaskID string            `json:"taskId"`
	Status domain.TaskStatus `json:"status"`
	// Text is the piece of reply of a task.chunk event.
	Text string `json:"text,omitempty"`
	// Seq numbers the chunks of one attempt from 1, so a subscriber that was too slow can see a gap.
	Seq int `json:"seq,omitempty"`
}

// TaskEventReplay is an ordered page of durable status events and the retained
// range metadata needed to tell a client whether its cursor has a gap.
type TaskEventReplay struct {
	Events   []TaskEvent
	OldestID int64
	LatestID int64
	Gap      bool
}

// TaskEventReplaySource reads the durable status-event log. Chunk/restart
// events are intentionally not part of this source.
type TaskEventReplaySource interface {
	ReplayTaskEvents(ctx context.Context, since int64) (TaskEventReplay, error)
	LatestTaskEventID(ctx context.Context) (int64, error)
}

// EventBroadcaster is the optional outbound port for publishing task lifecycle events.
// It must be safe for concurrent use. Implementations must be non-blocking.
type EventBroadcaster interface {
	Broadcast(event TaskEvent)
	BroadcastAISessionEvent(event domain.AISessionEvent)
}

// TaskEventSource is optionally implemented by an Orchestrator that lets in-process adapters
// follow task events (lifecycle, task.chunk, task.restart) as they happen. The channel is
// buffered and an event is dropped when a subscriber falls behind, so publishing never blocks.
// cancel removes the subscription and closes the channel; calling it again is harmless.
type TaskEventSource interface {
	SubscribeTaskEvents() (events <-chan TaskEvent, cancel func())
}

// SystemScanner scans the local system for AI providers/agents.
type SystemScanner interface {
	Scan(ctx context.Context) ([]domain.DiscoveredProvider, error)
}

// AgentScanner scans the local system for running AI agent tools.
// Distinct from SystemScanner which probes LLM server endpoints.
type AgentScanner interface {
	ScanAgents(ctx context.Context) ([]domain.DiscoveredAgent, error)
	// ScanPlanFiles scans the provided root directories for plan/task/orchestration files.
	ScanPlanFiles(ctx context.Context, rootPaths []string) ([]domain.DiscoveredPlanFile, error)
}

// ProviderConfigRepository is the outbound port for persisting and querying
// provider configuration records across restarts.
type ProviderConfigRepository interface {
	SaveProviderConfig(ctx context.Context, cfg domain.ProviderConfig) error
	ListProviderConfigs(ctx context.Context) ([]domain.ProviderConfig, error)
	GetProviderConfig(ctx context.Context, id string) (domain.ProviderConfig, error)
	DeleteProviderConfig(ctx context.Context, id string) error
}

// AISessionRepository is the outbound port for persisting AI agent session entities.
type AISessionRepository interface {
	SaveAISession(ctx context.Context, s domain.AISession) error
	GetAISessionByID(ctx context.Context, id string) (domain.AISession, error)
	// GetAISessionByExternalID looks up a session by its external identifier.
	// Returns domain.ErrNotFound when no match exists.
	GetAISessionByExternalID(ctx context.Context, externalID string) (domain.AISession, error)
	ListAISessions(ctx context.Context) ([]domain.AISession, error)
	UpdateAISessionStatus(ctx context.Context, id string, status domain.AISessionStatus, lastActivity time.Time) error
	DeleteAISession(ctx context.Context, id string) error
	// AppendRoutedTaskID adds a task ID to the session's routed task list (no duplicates).
	AppendRoutedTaskID(ctx context.Context, sessionID string, taskID string) error
	// PurgeDisconnected deletes all sessions with status "disconnected" whose
	// last_activity is older than olderThan. Returns the number of rows deleted.
	PurgeDisconnected(ctx context.Context, olderThan time.Duration) (int, error)
}

// AISessionMonitor is the optional inbound port for push-based session discovery adapters.
type AISessionMonitor interface {
	RegisterSession(s domain.AISession) error
	ListActive() ([]domain.AISession, error)
}

// DiscoveredPlanFileRepo is the outbound port for persisting and querying discovered plan files.
type DiscoveredPlanFileRepo interface {
	UpsertPlanFile(ctx context.Context, f domain.DiscoveredPlanFile) error
	ListPlanFiles(ctx context.Context, projectPath string) ([]domain.DiscoveredPlanFile, error)
	DeleteStalePlanFiles(ctx context.Context, olderThan time.Duration) (int, error)
}

// ActivityReader is the outbound port for reading AI activity from a single
// passive data source (filesystem logs, network probes, etc.).
type ActivityReader interface {
	// ReadActivities returns activities from this source since the given timestamp.
	ReadActivities(ctx context.Context, since time.Time) ([]domain.AIActivity, error)
	// SourceName identifies this reader (e.g. "claude-jsonl", "continue-sessions").
	SourceName() string
}

// AIActivityRepository is the outbound port for persisting observed AI activities.
type AIActivityRepository interface {
	SaveActivity(ctx context.Context, a domain.AIActivity) error
	ListActivities(ctx context.Context, f domain.ActivityFilter) ([]domain.AIActivity, error)
	PurgeOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
}

// ActivityBroadcaster is an outbound port for broadcasting activity events
// to connected SSE clients.
type ActivityBroadcaster interface {
	BroadcastActivityEvent(a domain.AIActivity)
}

// ModelCapabilityRepository is the outbound port for persisting and querying
// model capability profiles. Built-in profiles can be overridden by user-defined records.
type ModelCapabilityRepository interface {
	Save(ctx context.Context, p domain.ModelCapabilityProfile) error
	GetByModelID(ctx context.Context, modelID string) (domain.ModelCapabilityProfile, error)
	Delete(ctx context.Context, modelID string) error
	GetAll(ctx context.Context) ([]domain.ModelCapabilityProfile, error)
}
