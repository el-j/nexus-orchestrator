package main

import (
	"bytes"
	"net/url"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/bootstrap"
)

func TestDaemon_FormatBanner(t *testing.T) {
	banner := formatBanner("v0.10.0", "127.0.0.1:63987", "127.0.0.1:63988", nil, "", "")
	required := []string{
		"nexusOrchestrator",
		"v0.10.0",
		"HTTP API",
		"http://127.0.0.1:63987",
		"Dashboard",
		"http://127.0.0.1:63987/ui",
		"How-to",
		"http://127.0.0.1:63987/api/howto",
		"Discovery",
		"http://127.0.0.1:63987/.well-known/nexus.json",
		"MCP",
		"http://127.0.0.1:63988/mcp",
	}

	for _, req := range required {
		if !strings.Contains(banner, req) {
			t.Errorf("expected banner to contain %q, got:\n%s", req, banner)
		}
	}
}

// bannerHosts returns the host:port of every URL in the banner.
func bannerHosts(t *testing.T, banner string) []string {
	t.Helper()
	var hosts []string
	for _, f := range strings.Fields(banner) {
		if !strings.HasPrefix(f, "http://") {
			continue
		}
		u, err := url.Parse(f)
		if err != nil {
			t.Fatalf("banner URL %q: %v", f, err)
		}
		hosts = append(hosts, u.Host)
	}
	return hosts
}

func TestFormatBanner_LoopbackBindListsNexusLocalhost(t *testing.T) {
	banner := formatBanner("v1", "127.0.0.1:63987", "127.0.0.1:63988", []string{"vm.orb.local"}, "", "")
	if !strings.Contains(banner, "http://nexus.localhost:63987") {
		t.Errorf("missing nexus.localhost URL:\n%s", banner)
	}
	if strings.Contains(banner, "vm.orb.local") {
		t.Errorf("loopback banner must not list allowed hosts:\n%s", banner)
	}
}

func TestFormatBanner_NonLoopbackListsExactAllowedHostsOnly(t *testing.T) {
	banner := formatBanner("v1", "0.0.0.0:63987", "0.0.0.0:63988", []string{"vm.orb.local", "*.orb.local", "VM.orb.local", " "}, "", "")
	if !strings.Contains(banner, "http://vm.orb.local:63987") {
		t.Errorf("missing exact host URL:\n%s", banner)
	}
	if strings.Contains(banner, "*") || strings.Contains(banner, "nexus.localhost") {
		t.Errorf("unexpected entry in banner:\n%s", banner)
	}
	if n := strings.Count(banner, "vm.orb.local"); n != 1 {
		t.Errorf("vm.orb.local listed %d times, want 1", n)
	}
}

// Every URL the banner lists must pass the guard's Host check.
func TestFormatBanner_NeverListsAHostTheGuardRefuses(t *testing.T) {
	cases := []struct {
		addr  string
		hosts []string
	}{
		{"127.0.0.1:63987", nil},
		{"127.0.0.1:63987", []string{"vm.orb.local", "*.orb.local"}},
		{"localhost:63987", nil},
		{"[::1]:63987", nil},
		{"0.0.0.0:63987", []string{"vm.orb.local"}},
		{":63987", []string{"nexus.example", "*.orb.local"}},
	}
	for _, c := range cases {
		t.Setenv("NEXUS_ALLOWED_HOSTS", strings.Join(c.hosts, ","))
		t.Setenv("NEXUS_ALLOWED_ORIGINS", "")
		policy := httpguard.New(c.addr)
		banner := formatBanner("v1", c.addr, "127.0.0.1:63988", c.hosts, "", "")
		for _, h := range bannerHosts(t, banner) {
			if !policy.HostAllowed(h) {
				t.Errorf("bind %s: banner lists %q, guard refuses it", c.addr, h)
			}
		}
	}
}

// The installer and users run `nexus-daemon --version` to check the binary; it must print the
// version and exit without binding a port or opening a database.
func TestRunMain_PrintsTheVersionAndDoesNotStartTheDaemon(t *testing.T) {
	for _, arg := range []string{"--version", "-version", "version"} {
		var out bytes.Buffer
		if code := runMain([]string{arg}, &out); code != 0 {
			t.Errorf("%s: exit code %d, want 0", arg, code)
		}
		if !strings.HasPrefix(out.String(), "nexus-daemon "+version) {
			t.Errorf("%s: printed %q", arg, out.String())
		}
	}
}

func TestFormatBanner_NamesTheProxyAndWhyItIsNotOnPort80(t *testing.T) {
	plain := formatBanner("v1", "127.0.0.1:63987", "127.0.0.1:63988", nil, "http://nexus.localhost", "")
	if !strings.Contains(plain, "Proxy      →  http://nexus.localhost") || strings.Contains(plain, "(") {
		t.Errorf("banner with the proxy on port 80:\n%s", plain)
	}
	moved := formatBanner("v1", "127.0.0.1:63987", "127.0.0.1:63988", nil, "http://nexus.localhost:8080", "port 80 is in use or not allowed")
	if !strings.Contains(moved, "http://nexus.localhost:8080  (port 80 is in use or not allowed)") {
		t.Errorf("banner with the proxy on another port:\n%s", moved)
	}
	if none := formatBanner("v1", "127.0.0.1:63987", "127.0.0.1:63988", nil, "", ""); strings.Contains(none, "Proxy") {
		t.Errorf("a banner without a proxy mentions one:\n%s", none)
	}
	for _, h := range bannerHosts(t, moved) {
		if !httpguard.New("127.0.0.1:63987").HostAllowed(h) {
			t.Errorf("the banner lists %q, which the guard refuses", h)
		}
	}
}

func TestFormatBanner_IsThePlainBannerWhenThereIsNothingToAdd(t *testing.T) {
	plain := bootstrap.FormatBanner("v1 — ready", "0.0.0.0:63987", "0.0.0.0:63988")
	if got := formatBanner("v1", "0.0.0.0:63987", "0.0.0.0:63988", nil, "", ""); got != plain {
		t.Errorf("a non-loopback bind with no allowed names and no proxy must print the plain banner:\n%s", got)
	}
}
