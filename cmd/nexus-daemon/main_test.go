package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDaemon_FormatBanner(t *testing.T) {
	banner := formatBanner("v0.10.0", "127.0.0.1:63987", "127.0.0.1:63988")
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
