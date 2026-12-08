//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// guarantee: HL1
// A daemon built without the web frontend (the headless image) serves the HTTP API, MCP and the built-in
// dashboard: the root goes to /ui, /app does not exist, and capabilities and tool listing answer.
func TestHeadlessDaemonServesAPIMCPAndTheDashboardWithoutTheFrontend(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()

	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	root, err := noFollow.Get(d.http + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = root.Body.Close()
	if root.StatusCode != http.StatusFound || root.Header.Get("Location") != "/ui" {
		t.Errorf("/ redirects to %q (HTTP %d), want /ui: the binary has no frontend", root.Header.Get("Location"), root.StatusCode)
	}
	for path, want := range map[string]int{"/ui": http.StatusOK, "/app/": http.StatusNotFound, "/api/health": http.StatusOK, "/api/capabilities": http.StatusOK} {
		resp, err := http.Get(d.http + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("GET %s: HTTP %d, want %d", path, resp.StatusCode, want)
		}
	}
	code, resp := d.rpc("tools/list", map[string]any{})
	if code != http.StatusOK || !strings.Contains(string(mustJSON(t, resp)), "submit_task") {
		t.Errorf("MCP tools/list: HTTP %d", code)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
