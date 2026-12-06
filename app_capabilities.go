package main

import (
	"context"
	"errors"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// withCapabilities injects the reporter behind GetCapabilities: the in-process one when the app runs
// the daemon itself, the REST client when it attaches to a daemon that is already running.
func (a *App) withCapabilities(r ports.CapabilityReporter) *App {
	a.capabilities = r
	return a
}

// GetCapabilities reports the daemon's build, API version, authentication mode and capabilities. A
// non-empty clientContract is the contract version the frontend was built against; the reply then says
// whether it can use this daemon.
func (a *App) GetCapabilities(clientContract string) (domain.Capabilities, error) {
	if a.capabilities == nil {
		return domain.Capabilities{}, errors.New("the daemon cannot report its capabilities")
	}
	return a.capabilities.GetCapabilities(context.Background(), clientContract)
}
