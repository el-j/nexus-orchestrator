package domain

import "time"

// MissionPhase says how far a running task is.
type MissionPhase string

// The phases of a mission.
const (
	// MissionRouting is the time between the claim of a task and the choice of its provider.
	MissionRouting MissionPhase = "routing"
	// MissionWorking is a task whose provider is generating, calling tools or being verified.
	MissionWorking MissionPhase = "working"
)

// MissionVerify is the state of the verification of a mission.
type MissionVerify string

// The verification states of a mission.
const (
	// VerifyNone means no verification has run yet (or the task has none).
	VerifyNone MissionVerify = "none"
	// VerifyRunning means the verification command is running now.
	VerifyRunning MissionVerify = "running"
	// VerifyPassed means the last verification passed.
	VerifyPassed MissionVerify = "passed"
	// VerifyFailed means the last verification failed.
	VerifyFailed MissionVerify = "failed"
)

// Mission is the live snapshot of one task that is being worked on. It is derived by the daemon while the
// task runs, never stored, and dropped when the task ends.
type Mission struct {
	TaskID      string `json:"taskId"`
	Title       string `json:"title"`
	ProjectPath string `json:"projectPath"`
	Role        string `json:"role,omitempty"`
	// Provider, Model and Reason name who works on the task now and why that provider was chosen.
	Provider string       `json:"provider,omitempty"`
	Model    string       `json:"model,omitempty"`
	Reason   string       `json:"reason,omitempty"`
	Phase    MissionPhase `json:"phase"`
	// Turn is the agent turn in progress and MaxTurns the limit; both are zero for a single-shot task.
	Turn          int           `json:"turn,omitempty"`
	MaxTurns      int           `json:"maxTurns,omitempty"`
	Verify        MissionVerify `json:"verify"`
	VerifyAttempt int           `json:"verifyAttempt,omitempty"`
	// Step is the latest tool call, for example "edit_file a.go".
	Step           string    `json:"step,omitempty"`
	StartedAt      time.Time `json:"startedAt"`
	LastActivityAt time.Time `json:"lastActivityAt"`
	// Tail is the last lines of the model's output, at most MissionTailLines.
	Tail []string `json:"tail"`
}

// MissionTailLines is how many lines of output a mission keeps.
const MissionTailLines = 20
