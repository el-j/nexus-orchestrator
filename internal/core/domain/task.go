// Package domain contains the pure domain types for nexusOrchestrator: Task, Session,
// Message, and their associated enumerations. No framework imports.
package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNotFound is returned when a task cannot be found by its ID.
var ErrNotFound = errors.New("task not found")

// ErrIdempotencyConflict means a client reused a live idempotency key for a
// different operation or canonical request.
var ErrIdempotencyConflict = errors.New("idempotency key was already used for a different request")

// ErrIdempotencyUnsupported means the configured task repository cannot
// persist idempotency records.
var ErrIdempotencyUnsupported = errors.New("task idempotency is not supported by this repository")

// ErrInvalidIdempotencyKey means a supplied key is outside the documented format.
var ErrInvalidIdempotencyKey = errors.New("idempotency key must be 1-128 ASCII letters, digits, '.', '_', '~' or '-'")

// MaxIdempotencyKeyLength is the maximum UTF-8 byte length of a client key.
const MaxIdempotencyKeyLength = 128

var idempotencyKeyRe = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)

// ValidateIdempotencyKey accepts non-empty, visible URL-safe ASCII keys only.
// The empty string is reserved to mean that the caller did not supply a key.
func ValidateIdempotencyKey(key string) error {
	if key == "" || !utf8.ValidString(key) || len(key) > MaxIdempotencyKeyLength || !idempotencyKeyRe.MatchString(key) {
		return ErrInvalidIdempotencyKey
	}
	return nil
}

// ErrQueueFull is returned when a task cannot be queued because the number of
// QUEUED tasks has reached the configured queue cap. It is transient: callers
// should back off and retry.
var ErrQueueFull = errors.New("queue is full")

// ErrPathNotAllowed is returned when a client-supplied file path is outside what
// the daemon may read on its behalf (outside the project, a special file, too large,
// or a credentials location).
var ErrPathNotAllowed = errors.New("path not allowed")

// ErrInputTooLarge is returned when caller-supplied content exceeds what the
// daemon accepts (for example markdown uploaded for the project brain).
var ErrInputTooLarge = errors.New("input too large")

// ErrTaskOutputUnavailable means a completed task has no captured output (for
// example, capture was not requested or this is a legacy task).
var ErrTaskOutputUnavailable = errors.New("task output was not captured or is unavailable")

// ErrTaskOutputNotTerminal means a task has not reached a terminal state yet.
var ErrTaskOutputNotTerminal = errors.New("task has not reached a terminal state")

// ErrTaskOutputFailed means the task reached a terminal state without completing.
var ErrTaskOutputFailed = errors.New("task did not complete successfully")

// ErrTaskOutputCancelled means the task was cancelled before it could complete.
var ErrTaskOutputCancelled = errors.New("task was cancelled")

// ErrTaskOutputTooLarge means the final captured output exceeds the explicit byte limit.
var ErrTaskOutputTooLarge = errors.New("task output exceeds the capture limit")

// ErrTaskOutputInvalidUTF8 means generated output is not valid UTF-8.
var ErrTaskOutputInvalidUTF8 = errors.New("task output is not valid UTF-8")

// ErrTaskOutputStorage means a captured output could not be persisted or read.
var ErrTaskOutputStorage = errors.New("task output storage failure")

// ErrTaskOutputUnsupported means durable capture is not supported for the task's execution mode.
var ErrTaskOutputUnsupported = errors.New("durable task output is only supported for single-shot tasks")

// ErrTaskStateChanged means a task left PROCESSING before an atomic completion.
var ErrTaskStateChanged = errors.New("task state changed before completion")

// MaxTaskOutputBytes is the maximum UTF-8 byte length of an opt-in task output snapshot.
const MaxTaskOutputBytes = 1_048_576

// ErrNoPlan is returned when an execute task is submitted but no prior plan exists for the project.
var ErrNoPlan = errors.New("no plan exists; planning required before execution")

// ErrSubsystemNotConfigured is returned when a method is called on a subsystem
// (e.g. plan scanning) that has not been wired into the service. Callers can
// distinguish this from a normal "no results" empty slice.
var ErrSubsystemNotConfigured = errors.New("plan scanning subsystem not configured")

// TaskStatus represents the lifecycle state of a Task.
type TaskStatus string

// The TaskStatus lifecycle values (see docs/api-reference.md, Task Lifecycle).
const (
	StatusQueued     TaskStatus = "QUEUED"
	StatusProcessing TaskStatus = "PROCESSING"
	StatusCompleted  TaskStatus = "COMPLETED"
	StatusFailed     TaskStatus = "FAILED"
	StatusCancelled  TaskStatus = "CANCELLED"
	// StatusTooLarge is set when the assembled prompt exceeds the loaded model's
	// context window.  The task is never sent to the LLM; the user should shorten
	// the instruction or reduce the number of context files.
	StatusTooLarge TaskStatus = "TOO_LARGE"
	// StatusNoProvider is set when no registered LLM provider has the requested
	// model available or all providers are unreachable.  The task is never sent
	// to any LLM; the user should choose a different model or start a provider.
	StatusNoProvider TaskStatus = "NO_PROVIDER"
	// StatusWaiting is set when every candidate provider is cooling down after a rate limit or an
	// exhausted quota: the task is held until the earliest reset (Task.WaitUntil) and then queued
	// again by itself. It is not a failure and does not use up a retry.
	StatusWaiting TaskStatus = "WAITING"
	StatusDraft   TaskStatus = "DRAFT"
	StatusBacklog TaskStatus = "BACKLOG"
)

// String returns the underlying string value of the TaskStatus.
func (s TaskStatus) String() string { return string(s) }

// CommandType classifies a task as planning work, execution work, or auto-routed.
type CommandType string

const (
	// CommandPlan indicates this task is for planning/orchestration (creating plans, task docs).
	CommandPlan CommandType = "plan"
	// CommandExecute indicates this task is for code implementation.
	CommandExecute CommandType = "execute"
	// CommandAuto lets the orchestrator decide (default when empty or unspecified).
	CommandAuto CommandType = "auto"
)

// String returns the underlying string value of the CommandType.
func (c CommandType) String() string { return string(c) }

// IsValid returns true for the three valid command types and empty string (treated as auto).
func (c CommandType) IsValid() bool {
	switch c {
	case CommandPlan, CommandExecute, CommandAuto, "":
		return true
	default:
		return false
	}
}

// Task is the central domain entity that represents a single unit of AI work.
type Task struct {
	ID           string   `json:"id"`
	ProjectPath  string   `json:"projectPath"`
	TargetFile   string   `json:"targetFile"`
	Instruction  string   `json:"instruction"`
	ContextFiles []string `json:"contextFiles"`
	// ModelID constrains which LLM model must process this task.
	// Empty means "use whatever the active provider has loaded".
	ModelID string `json:"modelId,omitempty"`
	// ProviderHint is a preference (provider name) when multiple providers carry
	// the same model.  Empty means no preference.
	ProviderHint string `json:"providerHint,omitempty"`
	// ProviderName is an explicit provider lock. Non-empty means skip discovery
	// and route directly to the named provider. Empty falls back to ProviderHint/ModelID.
	ProviderName string `json:"providerName,omitempty"`
	// Role optionally hints the model tier or persona needed (e.g. "architect", "techlead", "coder", "tester", "linter").
	Role string `json:"role,omitempty"`
	// Agentic switches the task from one-shot generation to a bounded multi-turn
	// tool loop: the model may read and write files inside the project and run the
	// task's verification command before it declares the work finished.
	Agentic bool `json:"agentic,omitempty"`
	// CaptureOutput opts in to storing a durable single-shot result snapshot.
	// Agentic tasks cannot use this option. The output is never embedded in task
	// reads or status events.
	CaptureOutput bool `json:"captureOutput,omitempty"`
	// MaxAgentTurns bounds the loop; zero means the engine default.
	MaxAgentTurns int `json:"maxAgentTurns,omitempty"`
	// Priority controls backlog ordering (1=highest, 2=medium default, 3+=low).
	Priority int `json:"priority,omitempty"`
	// Tags are free-form labels for organising ideas and backlog items.
	Tags []string `json:"tags,omitempty"`
	// DependsOn lists task IDs that must reach COMPLETED before this task may be claimed.
	// If any dependency reaches FAILED or CANCELLED, this task is marked FAILED.
	DependsOn []string `json:"dependsOn,omitempty"`
	// Command classifies the task as planning, execution, or auto-routed.
	// Empty is treated as CommandAuto.
	Command    CommandType `json:"command,omitempty"`
	Status     TaskStatus  `json:"status"`
	CreatedAt  time.Time   `json:"createdAt"`
	UpdatedAt  time.Time   `json:"updatedAt"`
	DurationMs int64       `json:"durationMs,omitempty"`
	RetryCount int         `json:"retryCount,omitempty"`
	// WaitUntil is when a WAITING task is queued again; zero for every other status.
	WaitUntil   time.Time `json:"waitUntil,omitzero"`
	Logs        string    `json:"logs,omitempty"`
	AISessionID string    `json:"aiSessionId,omitempty"`
	// RanBy is the provider that ran the task, read from its log; empty when Nexus did not run it
	// (an agent reported it done, or it has not run yet). It is derived, never stored.
	RanBy string `json:"ranBy,omitempty"`
	// VerificationCommand is an optional shell command (e.g. "go test ./...", "npm test")
	// executed after writing code to verify correctness before marking the task COMPLETED.
	VerificationCommand string `json:"verificationCommand,omitempty"`
	// MaxCorrectionTurns limits how many times the model can attempt to fix its mistakes
	// if the verification command fails. Defaults to 2 when VerificationCommand is set and this is 0.
	MaxCorrectionTurns int `json:"maxCorrectionTurns,omitempty"`
	// VerificationOutput captures the stdout/stderr from the last verification run.
	VerificationOutput string `json:"verificationOutput,omitempty"`
}

// TaskOutput is the immutable, versioned snapshot of a completed single-shot task.
// Content is the exact extracted UTF-8 output written to TargetFile, when present.
type TaskOutput struct {
	TaskID     string    `json:"taskId"`
	Version    int       `json:"version"`
	Content    string    `json:"content"`
	ByteLength int       `json:"byteLength"`
	SHA256     string    `json:"sha256"`
	CapturedAt time.Time `json:"capturedAt"`
}

// IsExecutable returns true if the task can enter the execution queue.
func (t Task) IsExecutable() bool {
	return t.Status == StatusQueued
}

// ComputeDuration sets DurationMs from CreatedAt and UpdatedAt.
func (t *Task) ComputeDuration() {
	if t.CreatedAt.IsZero() || t.UpdatedAt.IsZero() || t.UpdatedAt.Before(t.CreatedAt) {
		return
	}
	t.DurationMs = t.UpdatedAt.Sub(t.CreatedAt).Milliseconds()
}

var ranByRe = regexp.MustCompile(`completed via (.+?) at \d{4}-\d\d-\d\dT|failed via ([^:\n]+?):|completed via (\S+)`)

// RanBy names the provider that ran a task, read from the log the engine writes ("completed via X
// at <time>", "failed via X: <error>"). It is empty for a task Nexus did not run, for example one
// an agent marked done itself.
func RanBy(logs string) string {
	m := ranByRe.FindStringSubmatch(logs)
	for _, g := range m[min(1, len(m)):] {
		if g = strings.TrimSpace(g); g != "" {
			return g
		}
	}
	return ""
}
