package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// CapabilityReporter tells a client what the daemon is and can do. The daemon implements it in process,
// and the HTTP client implements it over REST, so the CLI, the desktop app and the editor extension ask
// the same question the same way.
type CapabilityReporter interface {
	// GetCapabilities reports the build, the contract version, the authentication mode and the
	// capabilities. A non-empty clientContract is the contract version the caller was built against; the
	// reply then carries a verdict on whether the caller can use this daemon.
	GetCapabilities(ctx context.Context, clientContract string) (domain.Capabilities, error)
}
