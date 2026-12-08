//go:build e2e

package e2e_test

import (
	"net/http"
	"strings"
	"testing"
)

// guarantee: GW6
// The daemon's guarded mount refuses a request from a foreign web page (Origin) or a rebinding hostname
// (Host) before any handler runs, serves plain clients and local pages, and lets an operator allow one more
// origin explicitly.
func TestDaemonRefusesForeignOriginsAndHostsAndAllowsConfiguredOnes(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_ALLOWED_ORIGINS=https://ops.example"}})
	d.waitHealthy()
	do := func(host, origin string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, d.http+"/api/health", nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	port := d.http[strings.LastIndex(d.http, ":")+1:]
	for name, c := range map[string]struct {
		host, origin string
		want         int
	}{
		"a plain client":          {"", "", http.StatusOK},
		"a local page":            {"", "http://localhost:5173", http.StatusOK},
		"a foreign page":          {"", "https://evil.example", http.StatusForbidden},
		"a sandboxed null origin": {"", "null", http.StatusForbidden},
		"a rebinding host":        {"rebind.evil.example:" + port, "", http.StatusForbidden},
		"an allowed origin":       {"", "https://ops.example", http.StatusOK},
	} {
		if got := do(c.host, c.origin); got != c.want {
			t.Errorf("%s: HTTP %d, want %d", name, got, c.want)
		}
	}
}
