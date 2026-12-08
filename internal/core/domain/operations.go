package domain

import "time"

// Operations is the operator's view of a running daemon: is it ready, what waits, what failed, how routing
// stands and what the model calls cost. It carries no prompt text, no file contents and no secrets.
type Operations struct {
	// GeneratedAt is when the report was made.
	GeneratedAt time.Time `json:"generatedAt"`
	// Ready is true when every service in Services is ready.
	Ready bool `json:"ready"`
	// Services is the readiness of each part of the daemon.
	Services []ServiceReadiness `json:"services"`
	// Backlog counts tasks by status (QUEUED, PROCESSING, WAITING, DRAFT, BACKLOG, FAILED and so on).
	Backlog map[string]int `json:"backlog"`
	// Errors summarises recent failures.
	Errors ErrorSummary `json:"errors"`
	// Routing says how many providers there are and how many can take work now.
	Routing RoutingSummary `json:"routing"`
	// Cost adds up the model calls of the last CostWindowHours.
	Cost CostSummary `json:"cost"`
	// Ingestion is the state of the project brain for the project asked about; nil when none was asked for.
	Ingestion *BrainStatus `json:"ingestion,omitempty"`
}

// ServiceReadiness is whether one part of the daemon can do its job.
type ServiceReadiness struct {
	Name   string `json:"name"`
	Ready  bool   `json:"ready"`
	Detail string `json:"detail,omitempty"`
}

// ErrorSummary counts failed tasks and lists the latest ones.
type ErrorSummary struct {
	// Failed is the number of tasks in the FAILED state.
	Failed int `json:"failed"`
	// Recent lists up to RecentFailureLimit failed tasks, newest first.
	Recent []RecentFailure `json:"recent"`
}

// RecentFailure is one failed task: its ID, project and the last log line, with secrets removed.
type RecentFailure struct {
	TaskID      string    `json:"taskId"`
	ProjectPath string    `json:"projectPath,omitempty"`
	At          time.Time `json:"at"`
	Reason      string    `json:"reason,omitempty"`
}

// RoutingSummary counts providers by what they can do now.
type RoutingSummary struct {
	Providers   int      `json:"providers"`
	Active      int      `json:"active"`
	RateLimited int      `json:"rateLimited"`
	Unavailable []string `json:"unavailable"`
}

// CostSummary is the model usage in a time window.
type CostSummary struct {
	WindowHours  int     `json:"windowHours"`
	Calls        int     `json:"calls"`
	InputTokens  int     `json:"inputTokens"`
	OutputTokens int     `json:"outputTokens"`
	CostUSD      float64 `json:"costUSD"`
}

// CostWindowHours is the window of the cost summary.
const CostWindowHours = 24

// RecentFailureLimit caps the failures an operations report lists.
const RecentFailureLimit = 5
