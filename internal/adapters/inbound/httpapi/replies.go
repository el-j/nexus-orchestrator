package httpapi

import (
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// The reply types below name the JSON the daemon answers. The handlers send them and the published contract
// (contract_ops.go) describes them, so a consumer that checks replies against a schema sees what is sent.

// purgedReply answers DELETE /api/ai-sessions: how many sessions were removed.
type purgedReply struct {
	Deleted int `json:"deleted"`
}

// delegateReply answers a delegation: the instruction that was queued and the session it came from.
type delegateReply struct {
	Instruction string `json:"instruction"`
	SessionID   string `json:"sessionId"`
}

// autoStoppedReply answers a stopped Auto-Mode run.
type autoStoppedReply struct {
	ID      string `json:"id"`
	Stopped bool   `json:"stopped"`
}

// fileMapReply answers GET /api/brain/file-map.
type fileMapReply struct {
	FilePaths []string `json:"filePaths"`
}

// ingestedReply answers the two brain ingest endpoints: how many sections were stored.
type ingestedReply struct {
	IngestedSections int `json:"ingestedSections"`
}

// onboardingReply answers GET /api/brain/onboarding: the summary and the budget it was cut to.
type onboardingReply struct {
	ProjectPath string `json:"projectPath"`
	MaxTokens   int    `json:"maxTokens"`
	Content     string `json:"content"`
}

// searchReply answers GET /api/brain/search.
type searchReply struct {
	Results []domain.ContextSection `json:"results"`
}

// latestEventReply answers GET /api/events/latest: the cursor to resume a stream from.
type latestEventReply struct {
	ID int64 `json:"id"`
}

// healthReply answers the liveness probe.
type healthReply struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

// draftCreatedReply answers POST /api/tasks/draft.
type draftCreatedReply struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// usageReply answers GET /api/usage: the window, the totals and the rows they add up.
type usageReply struct {
	Since       time.Time             `json:"since"`
	Totals      domain.UsageSummary   `json:"totals"`
	Usage       []domain.UsageSummary `json:"usage"`
	ProjectPath string                `json:"projectPath,omitempty"`
}

// okReply answers a report that only needs acknowledging.
type okReply struct {
	OK bool `json:"ok"`
}

// probeReply answers POST /api/workspaces/probe.
type probeReply struct {
	Matched  bool `json:"matched"`
	Writable bool `json:"writable"`
}
