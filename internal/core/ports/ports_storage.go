package ports

import (
	"context"
	"nexus-orchestrator/internal/core/domain"
	"time"
)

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

// DiscoveredPlanFileRepo is the outbound port for persisting and querying discovered plan files.
type DiscoveredPlanFileRepo interface {
	UpsertPlanFile(ctx context.Context, f domain.DiscoveredPlanFile) error
	ListPlanFiles(ctx context.Context, projectPath string) ([]domain.DiscoveredPlanFile, error)
	DeleteStalePlanFiles(ctx context.Context, olderThan time.Duration) (int, error)
}

// AIActivityRepository is the outbound port for persisting observed AI activities.
type AIActivityRepository interface {
	SaveActivity(ctx context.Context, a domain.AIActivity) error
	ListActivities(ctx context.Context, f domain.ActivityFilter) ([]domain.AIActivity, error)
	PurgeOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
}

// ModelCapabilityRepository is the outbound port for persisting and querying
// model capability profiles. Built-in profiles can be overridden by user-defined records.
type ModelCapabilityRepository interface {
	Save(ctx context.Context, p domain.ModelCapabilityProfile) error
	GetByModelID(ctx context.Context, modelID string) (domain.ModelCapabilityProfile, error)
	Delete(ctx context.Context, modelID string) error
	GetAll(ctx context.Context) ([]domain.ModelCapabilityProfile, error)
}
