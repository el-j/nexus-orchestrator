package services

import (
	"context"
	"os"

	"nexus-orchestrator/internal/core/domain"
)

// runtimeConfigSource gives the settings that can hold the API token.
type runtimeConfigSource interface {
	GetRuntimeConfig(ctx context.Context) (domain.RuntimeConfig, error)
}

// workspaceLister gives the configured workspace roots.
type workspaceLister interface {
	List() []domain.Workspace
}

// CapabilityService reports what this daemon is and can do. It implements ports.CapabilityReporter.
type CapabilityService struct {
	build      domain.BuildInfo
	settings   runtimeConfigSource
	workspaces workspaceLister
	brain      bool
}

// NewCapabilityService creates the reporter. settings may be nil (then only NEXUS_API_TOKEN decides the
// authentication mode), workspaces may be nil when no workspace policy is configured, and brain says
// whether the project brain is wired in.
func NewCapabilityService(build domain.BuildInfo, settings runtimeConfigSource, workspaces workspaceLister, brain bool) *CapabilityService {
	return &CapabilityService{build: build, settings: settings, workspaces: workspaces, brain: brain}
}

// GetCapabilities builds the report, with a verdict on clientContract when it is not empty.
func (s *CapabilityService) GetCapabilities(ctx context.Context, clientContract string) (domain.Capabilities, error) {
	out := domain.Capabilities{
		Service:      "nexusOrchestrator",
		Build:        s.build,
		APIVersion:   domain.APIVersion,
		Auth:         domain.AuthInfo{Active: s.authMode(ctx), Modes: []string{"none", "bearer"}},
		Capabilities: s.capabilityList(),
	}
	if clientContract != "" {
		verdict := domain.CheckClientContract(clientContract, domain.APIVersion)
		out.Compatibility = &verdict
	}
	return out, nil
}

// authMode is "bearer" when an API token or any service token is set in the environment or the settings, as
// the REST middleware decides it, and "none" otherwise.
func (s *CapabilityService) authMode(ctx context.Context) string {
	if os.Getenv("NEXUS_API_TOKEN") != "" || os.Getenv("NEXUS_SERVICE_TOKENS") != "" {
		return "bearer"
	}
	if s.settings != nil {
		if cfg, err := s.settings.GetRuntimeConfig(ctx); err == nil && cfg.APIToken != "" {
			return "bearer"
		}
	}
	return "none"
}

// capabilityList lists what the daemon offers and, explicitly, what it does not offer yet.
func (s *CapabilityService) capabilityList() []domain.Capability {
	return []domain.Capability{
		{Name: "idempotent-submit", Supported: true, Detail: "Idempotency-Key header on REST submit and promote, idempotencyKey argument on the MCP tools"},
		{Name: "event-replay", Supported: true, Detail: "GET /api/events with Last-Event-ID or ?since=; GET /api/events/latest returns the cursor"},
		{Name: "captured-output", Supported: true, Detail: "captureOutput on submit; GET /api/tasks/{id}/output and the get_task_output tool"},
		{Name: "task-claims", Supported: true, Detail: "claim and heartbeat endpoints so several agents share one backlog"},
		s.brainCapability(),
		s.workspaceCapability(),
		identityCapability(),
		{Name: "artifact-handoff", Supported: true, Detail: "the task log carries a context manifest (size, sha256, delivery) and the captured result is the result side; see docs/artifact-handoff.md"},
	}
}

// identityCapability reports whether scoped service tokens are in force. The feature ships with the daemon but
// does nothing until NEXUS_SERVICE_TOKENS is set, so the report follows the environment.
func identityCapability() domain.Capability {
	if os.Getenv("NEXUS_SERVICE_TOKENS") != "" {
		return domain.Capability{Name: "per-client-identity", Supported: true, Detail: "scoped service tokens (read, submit, admin) are in force; see docs/scoped-access.md"}
	}
	return domain.Capability{Name: "per-client-identity", Supported: false, Detail: "no service tokens are configured, so all callers share one token; set NEXUS_SERVICE_TOKENS for scoped identities"}
}

// brainCapability reports whether the project brain is wired in.
func (s *CapabilityService) brainCapability() domain.Capability {
	if s.brain {
		return domain.Capability{Name: "project-brain", Supported: true, Detail: "per-project knowledge, search and focused context under /api/brain and the brain MCP tools"}
	}
	return domain.Capability{Name: "project-brain", Supported: false, Detail: "this daemon runs without the project brain"}
}

// workspaceCapability reports whether workspace roots are enforced.
func (s *CapabilityService) workspaceCapability() domain.Capability {
	if s.workspaces != nil && len(s.workspaces.List()) > 0 {
		return domain.Capability{Name: "workspaces", Supported: true, Detail: "projects must lie inside the configured workspace roots; GET /api/workspaces lists them"}
	}
	return domain.Capability{Name: "workspaces", Supported: false, Detail: "no workspace roots are configured, so project paths are not confined; set NEXUS_WORKSPACE_ROOTS"}
}
