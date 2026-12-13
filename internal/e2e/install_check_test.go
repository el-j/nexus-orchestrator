//go:build e2e

package e2e_test

import (
	"strings"
	"testing"
)

// scripts/install.sh runs `<binary> --version` on every binary it installs. Each one must answer and exit
// by itself; a binary that starts a server instead hangs the installer on a clean machine.
func TestInstalledBinariesAnswerVersionAndExit(t *testing.T) {
	buildBinaries(t)
	for _, name := range []string{"nexus-cli", "nexus-daemon", "nexus-submit", "nexus-brain", "nexus-router", "nexus-runner"} {
		out, code := runBin(t, name, nil, t.TempDir(), "", "--version")
		if code != 0 || !strings.Contains(out, "dev") {
			t.Errorf("%s --version: exit %d, printed %q", name, code, out)
		}
	}
}
