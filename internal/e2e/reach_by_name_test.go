//go:build e2e

package e2e_test

import (
	"net/http"
	"strings"
	"testing"
)

// The daemon answers to nexus.localhost (RFC 6761 loopback name) on a loopback bind, and still refuses a
// foreign Host.
func TestDaemonIsReachableByTheNexusLocalhostName(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	port := d.http[strings.LastIndex(d.http, ":")+1:]
	status := func(host string) int {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, d.http+"/api/health", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if got := status("nexus.localhost:" + port); got != http.StatusOK {
		t.Errorf("nexus.localhost: HTTP %d, want 200", got)
	}
	if got := status("rebind.evil.example:" + port); got != http.StatusForbidden {
		t.Errorf("foreign host: HTTP %d, want 403", got)
	}
}
