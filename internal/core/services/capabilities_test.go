package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

type fakeRuntimeConfig struct {
	cfg domain.RuntimeConfig
	err error
}

func (f fakeRuntimeConfig) GetRuntimeConfig(context.Context) (domain.RuntimeConfig, error) {
	return f.cfg, f.err
}

type fakeWorkspaces struct{ n int }

func (f fakeWorkspaces) List() []domain.Workspace { return make([]domain.Workspace, f.n) }

func report(t *testing.T, svc *CapabilityService, client string) domain.Capabilities {
	t.Helper()
	got, err := svc.GetCapabilities(context.Background(), client)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestCapabilityService_ReportsBuildAndVersion(t *testing.T) {
	build := domain.BuildInfo{Version: "0.16.0", Commit: "abc", BuildDate: "2026-12-06"}
	got := report(t, NewCapabilityService(build, fakeRuntimeConfig{}, nil, true), "")
	if got.Build != build || got.APIVersion != domain.APIVersion || got.Service != "nexusOrchestrator" {
		t.Fatalf("got %+v", got)
	}
	if got.Compatibility != nil {
		t.Error("without a client version there is no verdict")
	}
}

func TestCapabilityService_AuthModeFollowsTheTokens(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	cases := []struct {
		name string
		cfg  fakeRuntimeConfig
		env  string
		want string
	}{
		{"open", fakeRuntimeConfig{}, "", "none"},
		{"token in settings", fakeRuntimeConfig{cfg: domain.RuntimeConfig{APIToken: "s"}}, "", "bearer"},
		{"token in environment", fakeRuntimeConfig{}, "e", "bearer"},
		{"settings unreadable", fakeRuntimeConfig{err: errors.New("db")}, "", "none"},
	}
	for _, c := range cases {
		t.Setenv("NEXUS_API_TOKEN", c.env)
		got := report(t, NewCapabilityService(domain.BuildInfo{}, c.cfg, nil, false), "")
		if got.Auth.Active != c.want {
			t.Errorf("%s: active = %q, want %q", c.name, got.Auth.Active, c.want)
		}
		if len(got.Auth.Modes) != 2 || got.Auth.Modes[0] != "none" || got.Auth.Modes[1] != "bearer" {
			t.Errorf("%s: modes = %v", c.name, got.Auth.Modes)
		}
	}
	// Service tokens alone turn authentication on, so the report must not say "none".
	t.Setenv("NEXUS_API_TOKEN", "")
	t.Setenv("NEXUS_SERVICE_TOKENS", `[{"name":"va","token":"tok-va-123456","scopes":["read"]}]`)
	if got := report(t, NewCapabilityService(domain.BuildInfo{}, fakeRuntimeConfig{}, nil, false), ""); got.Auth.Active != "bearer" {
		t.Errorf("service tokens only: %q, want bearer", got.Auth.Active)
	}
	t.Setenv("NEXUS_SERVICE_TOKENS", "")
	// Without any settings source only the environment counts.
	t.Setenv("NEXUS_API_TOKEN", "")
	if got := report(t, NewCapabilityService(domain.BuildInfo{}, nil, nil, false), ""); got.Auth.Active != "none" {
		t.Errorf("no settings source: %q", got.Auth.Active)
	}
}

func TestCapabilityService_SupportedAndUnsupported(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	got := report(t, NewCapabilityService(domain.BuildInfo{}, nil, fakeWorkspaces{2}, true), "")
	for _, name := range []string{"idempotent-submit", "event-replay", "captured-output", "task-claims", "project-brain", "workspaces", "artifact-handoff"} {
		if c, ok := got.Capability(name); !ok || !c.Supported || c.Detail == "" {
			t.Errorf("%s = %+v, %v; want supported with a detail", name, c, ok)
		}
	}
	// Scoped service tokens ship, but they are only in force when configured.
	if c, ok := got.Capability("per-client-identity"); !ok || c.Supported || !strings.Contains(c.Detail, "NEXUS_SERVICE_TOKENS") {
		t.Errorf("per-client-identity without tokens = %+v, %v; want unsupported, naming NEXUS_SERVICE_TOKENS", c, ok)
	}
	t.Setenv("NEXUS_SERVICE_TOKENS", `[{"name":"va","token":"tok-va-123456","scopes":["read"]}]`)
	got = report(t, NewCapabilityService(domain.BuildInfo{}, nil, fakeWorkspaces{2}, true), "")
	if c, ok := got.Capability("per-client-identity"); !ok || !c.Supported || c.Detail == "" {
		t.Errorf("per-client-identity with tokens = %+v, %v; want supported", c, ok)
	}
	seen := map[string]bool{}
	for _, c := range got.Capabilities {
		if seen[c.Name] {
			t.Errorf("%s listed twice", c.Name)
		}
		seen[c.Name] = true
	}
}

func TestCapabilityService_OptionalPartsAreReportedAbsent(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	got := report(t, NewCapabilityService(domain.BuildInfo{}, nil, nil, false), "")
	if c, _ := got.Capability("workspaces"); c.Supported || c.Detail == "" {
		t.Errorf("without a workspace policy: %+v", c)
	}
	if c, _ := got.Capability("project-brain"); c.Supported || c.Detail == "" {
		t.Errorf("without a brain: %+v", c)
	}
	roots := report(t, NewCapabilityService(domain.BuildInfo{}, nil, fakeWorkspaces{0}, false), "")
	if c, _ := roots.Capability("workspaces"); c.Supported {
		t.Errorf("a policy with no roots enforces nothing: %+v", c)
	}
}

func TestCapabilityService_ClientVerdict(t *testing.T) {
	svc := NewCapabilityService(domain.BuildInfo{}, nil, nil, false)
	if got := report(t, svc, "1.0.0"); got.Compatibility == nil || !got.Compatibility.Compatible {
		t.Errorf("same version: %+v", got.Compatibility)
	}
	got := report(t, svc, "9.0.0")
	if got.Compatibility == nil || got.Compatibility.Compatible || got.Compatibility.Reason == "" {
		t.Errorf("a client of another major must be told so: %+v", got.Compatibility)
	}
}
