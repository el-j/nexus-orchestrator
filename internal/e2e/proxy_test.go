//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

// proxyURLOf reads proxy_url from the daemon's discovery document ("" when the daemon runs no proxy).
func proxyURLOf(t *testing.T, d *daemon) string {
	t.Helper()
	resp, err := http.Get(d.http + "/.well-known/nexus.json")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var doc struct {
		ProxyURL string `json:"proxy_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	return doc.ProxyURL
}

// NEXUS_PROXY=auto puts a reverse proxy in front of the daemon on port 80 or the next free port, and the
// discovery document says which. Through it the REST API answers to nexus.localhost and the daemon's own
// guard still refuses a foreign Host. Without the setting no proxy runs.
func TestDaemonProxyAutoAnswersOnTheReportedPort(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_PROXY=auto"}})
	d.waitHealthy()
	reported := proxyURLOf(t, d)
	u, err := url.Parse(reported)
	if err != nil || u.Hostname() != "nexus.localhost" {
		t.Fatalf("proxy_url %q: %v", reported, err)
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	status := func(host string) int {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:"+port+"/api/health", nil)
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if got := status("nexus.localhost"); got != http.StatusOK {
		t.Errorf("through the proxy at %s: HTTP %d, want 200", reported, got)
	}
	if got := status("rebind.evil.example"); got != http.StatusForbidden {
		t.Errorf("foreign Host through the proxy: HTTP %d, want 403", got)
	}
}

func TestDaemonWithoutTheProxySettingRunsNoProxy(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	if got := proxyURLOf(t, d); got != "" {
		t.Errorf("proxy_url %q without NEXUS_PROXY", got)
	}
}
