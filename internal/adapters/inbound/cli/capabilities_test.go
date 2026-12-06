package cli_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

type capabilityScripted struct {
	scriptedOrch
	report domain.Capabilities
	err    error
	asked  string
}

func (c *capabilityScripted) GetCapabilities(_ context.Context, client string) (domain.Capabilities, error) {
	c.asked = client
	if client != "" {
		v := domain.CheckClientContract(client, c.report.APIVersion)
		c.report.Compatibility = &v
	}
	return c.report, c.err
}

func sampleReport() domain.Capabilities {
	return domain.Capabilities{
		Service:    "nexusOrchestrator",
		Build:      domain.BuildInfo{Version: "0.16.0", Commit: "abc", BuildDate: "today"},
		APIVersion: "1.0.0",
		Auth:       domain.AuthInfo{Active: "bearer", Modes: []string{"none", "bearer"}},
		Capabilities: []domain.Capability{
			{Name: "event-replay", Supported: true, Detail: "replay"},
			{Name: "per-client-identity", Supported: false, Detail: "not implemented"},
		},
	}
}

func TestCapabilitiesCmd_PrintsTheReportAndChecksItsOwnContract(t *testing.T) {
	orch := &capabilityScripted{report: sampleReport()}
	out, err := execute(orch, nil, "capabilities")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"0.16.0", "commit abc", "API version: 1.0.0", "Authentication: bearer", "compatible", "yes  event-replay", "no   per-client-identity", "not implemented"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if orch.asked != domain.APIVersion {
		t.Errorf("the CLI announces its own contract version, asked %q", orch.asked)
	}
}

func TestCapabilitiesCmd_IncompatibleClientFailsTheCommand(t *testing.T) {
	orch := &capabilityScripted{report: sampleReport()}
	out, err := execute(orch, nil, "capabilities", "--client-contract", "9.0.0")
	if err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Fatalf("an incompatible client must fail the command, got %v", err)
	}
	if !strings.Contains(out, "INCOMPATIBLE") {
		t.Errorf("the report still prints:\n%s", out)
	}
}

func TestCapabilitiesCmd_SkipCheckAndJSON(t *testing.T) {
	orch := &capabilityScripted{report: sampleReport()}
	out, err := execute(orch, nil, "capabilities", "--client-contract", "", "--json")
	if err != nil || orch.asked != "" {
		t.Fatalf("%v, asked %q", err, orch.asked)
	}
	if !strings.Contains(out, `"apiVersion": "1.0.0"`) || strings.Contains(out, "compatibility") {
		t.Errorf("json:\n%s", out)
	}
	// An incompatible text report (no --json) with the check on also fails; JSON does too.
	if _, err := execute(&capabilityScripted{report: sampleReport()}, nil, "capabilities", "--client-contract", "9.0.0", "--json"); err == nil {
		t.Error("json output must fail on an incompatible client too")
	}
}

func TestCapabilitiesCmd_Errors(t *testing.T) {
	if _, err := execute(&scriptedOrch{}, nil, "capabilities"); err == nil || !strings.Contains(err.Error(), "cannot report") {
		t.Errorf("no reporter: %v", err)
	}
	if _, err := execute(&capabilityScripted{err: errors.New("boom")}, nil, "capabilities"); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("reporter failure: %v", err)
	}
}
