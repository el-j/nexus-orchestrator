package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
)

func getCapabilities(t *testing.T, base, query string, header http.Header) (int, domain.Capabilities) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/api/capabilities"+query, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out domain.Capabilities
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestCapabilities_ReportsTheDaemonWithoutAToken(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler())
	t.Cleanup(ts.Close)

	code, got := getCapabilities(t, ts.URL, "", nil)
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if got.APIVersion != domain.APIVersion || got.Service != "nexusOrchestrator" || got.Build.Version != "dev" {
		t.Errorf("got %+v", got)
	}
	if got.Auth.Active != "none" {
		t.Errorf("auth = %+v", got.Auth)
	}
	if c, ok := got.Capability("event-replay"); !ok || !c.Supported {
		t.Errorf("event-replay = %+v", c)
	}
	if got.Compatibility != nil {
		t.Errorf("no client version, no verdict: %+v", got.Compatibility)
	}
}

func TestCapabilities_IsPublicEvenWhenATokenIsRequired(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "secret")
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler())
	t.Cleanup(ts.Close)

	code, got := getCapabilities(t, ts.URL, "", nil)
	if code != http.StatusOK || got.Auth.Active != "bearer" {
		t.Fatalf("a client must learn the auth mode without a token: %d %+v", code, got.Auth)
	}
}

func TestCapabilities_ReportsAnIncompatibleClient(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler())
	t.Cleanup(ts.Close)

	_, ok := getCapabilities(t, ts.URL, "?clientContract="+domain.APIVersion, nil)
	if ok.Compatibility == nil || !ok.Compatibility.Compatible {
		t.Errorf("same version: %+v", ok.Compatibility)
	}
	code, bad := getCapabilities(t, ts.URL, "?clientContract=9.0.0", nil)
	if code != http.StatusOK || bad.Compatibility == nil || bad.Compatibility.Compatible || bad.Compatibility.Reason == "" {
		t.Errorf("an incompatible client is reported, not rejected: %d %+v", code, bad.Compatibility)
	}
}

type failingReporter struct{}

func (failingReporter) GetCapabilities(context.Context, string) (domain.Capabilities, error) {
	return domain.Capabilities{}, errors.New("boom")
}

func TestCapabilities_ReporterFailureIsA500WithoutLeakingTheCause(t *testing.T) {
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).WithCapabilities(failingReporter{}).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Get(ts.URL + "/api/capabilities")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != http.StatusInternalServerError || body["error"] != "internal server error" {
		t.Errorf("got %d %v", resp.StatusCode, body)
	}
}
