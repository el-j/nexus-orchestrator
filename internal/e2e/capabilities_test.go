//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// capabilities asks the real daemon for its capabilities over REST.
func (d *daemon) capabilities(query, token string) (int, domain.Capabilities) {
	d.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, d.http+"/api/capabilities"+query, http.NoBody)
	if err != nil {
		d.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		d.t.Fatalf("capabilities: %v\n%s", err, d.logs())
	}
	defer resp.Body.Close()
	var out domain.Capabilities
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// A client learns what the daemon is before it relies on it: version, contract version, auth mode and
// the capabilities, including the ones that are not there.
func TestDaemonReportsItsCapabilitiesOverRESTMCPAndTheCLI(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()

	code, got := d.capabilities("?clientContract="+domain.APIVersion, "")
	if code != http.StatusOK || got.APIVersion != domain.APIVersion || got.Service != "nexusOrchestrator" {
		t.Fatalf("REST: %d %+v", code, got)
	}
	if got.Build.Version == "" || got.Auth.Active != "none" {
		t.Errorf("build and auth mode must be reported: %+v %+v", got.Build, got.Auth)
	}
	if got.Compatibility == nil || !got.Compatibility.Compatible {
		t.Errorf("a client of this contract version is compatible: %+v", got.Compatibility)
	}
	if c, ok := got.Capability("idempotent-submit"); !ok || !c.Supported {
		t.Errorf("idempotent-submit: %+v", c)
	}
	if c, ok := got.Capability("per-client-identity"); !ok || c.Supported || c.Detail == "" {
		t.Errorf("an unsupported capability is reported with a reason: %+v", c)
	}
	if c, ok := got.Capability("artifact-handoff"); !ok || !c.Supported {
		t.Errorf("artifact handoff ships and must be reported as supported: %+v", c)
	}

	// An incompatible client is told so, in the reply and not with an error status.
	code, old := d.capabilities("?clientContract=0.1.0", "")
	if code != http.StatusOK || old.Compatibility == nil || old.Compatibility.Compatible || old.Compatibility.Reason == "" {
		t.Errorf("an old client must be reported incompatible: %d %+v", code, old.Compatibility)
	}

	// The same report over MCP.
	_, rpc := d.rpc("tools/call", map[string]any{"name": "get_capabilities", "arguments": map[string]any{"clientContract": "9.0.0"}})
	text := rpc["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	var viaMCP domain.Capabilities
	if err := json.Unmarshal([]byte(text), &viaMCP); err != nil || viaMCP.APIVersion != got.APIVersion || viaMCP.Compatibility == nil || viaMCP.Compatibility.Compatible {
		t.Errorf("MCP: %v %+v", err, viaMCP)
	}

	// And from the CLI, which fails when its contract version does not fit.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin("nexus-cli"), "capabilities")
	cmd.Env = append(os.Environ(), "NEXUS_ADDR="+d.http)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "API version: "+domain.APIVersion) || !strings.Contains(string(out), "no   per-client-identity") {
		t.Errorf("CLI: %v\n%s", err, out)
	}
	cmd = exec.CommandContext(ctx, bin("nexus-cli"), "capabilities", "--client-contract", "9.0.0")
	cmd.Env = append(os.Environ(), "NEXUS_ADDR="+d.http)
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "INCOMPATIBLE") {
		t.Errorf("an incompatible CLI must fail: %v\n%s", err, out)
	}
}

// The report is public, so a client can find out it needs a token without having one.
func TestDaemonReportsItsAuthModeWithoutAToken(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_API_TOKEN=s3cret"}})
	d.waitHealthy()

	code, got := d.capabilities("", "")
	if code != http.StatusOK || got.Auth.Active != "bearer" {
		t.Fatalf("capabilities must be readable without the token and say one is needed: %d %+v", code, got.Auth)
	}
	if status := d.do(http.MethodGet, "/api/tasks", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("the rest of the API still needs the token, got %d", status)
	}
}
