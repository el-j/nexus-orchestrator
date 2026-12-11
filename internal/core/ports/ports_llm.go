package ports

import (
	"context"
	"nexus-orchestrator/internal/core/domain"
	"time"
)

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
