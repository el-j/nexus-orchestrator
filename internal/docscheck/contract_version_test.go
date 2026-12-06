package docscheck

import (
	"regexp"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// The frontend and the editor extension each announce the contract version they were built against. It
// must be the one the daemon serves, or every client reports itself as incompatible (or, worse, never
// notices that it is). Bumping domain.APIVersion means bumping both, and this test says so.
func TestClientsAnnounceTheServedContractVersion(t *testing.T) {
	pattern := regexp.MustCompile(`CONTRACT_VERSION\s*=\s*'([^']+)'`)
	for _, file := range []string{"frontend/src/types/domain.ts", "vscode-extension/src/nexusTypes.ts"} {
		m := pattern.FindStringSubmatch(read(t, file))
		if m == nil {
			t.Errorf("%s declares no CONTRACT_VERSION", file)
			continue
		}
		if m[1] != domain.APIVersion {
			t.Errorf("%s announces contract %s but the daemon serves %s (domain.APIVersion); update it", file, m[1], domain.APIVersion)
		}
	}
}
