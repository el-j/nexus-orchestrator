package httpapi

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/adapters/inbound/webui"
	"nexus-orchestrator/internal/core/ports"
)

// shutdownGrace is how long in-flight requests get to finish on shutdown before
// the remaining connections are closed.
const shutdownGrace = 2 * time.Second

// StartServer starts the HTTP API on addr and blocks until ctx is cancelled.
// An optional *LogHub may be passed as the final argument to capture log output via SSE.
func StartServer(ctx context.Context, orch ports.Orchestrator, brain ports.BrainService, addr string, logHub ...*LogHub) error {
	hub := NewHub()
	// Wire broadcaster if orch exposes SetBroadcaster (avoids importing services).
	if bs, ok := orch.(broadcasterSetter); ok {
		bs.SetBroadcaster(hub)
	}
	warnIfExposed(ctx, orch, addr)
	s := NewServer(orch, brain, hub).WithGuard(httpguard.New(addr)).WithUI(webui.Embedded("/app/"))
	if len(logHub) > 0 && logHub[0] != nil {
		s.WithLogHub(logHub[0])
	}
	return runHTTP(ctx, addr, s.Handler(), shutdownGrace)
}

// exposureWarning is the text logged when the API listens beyond this machine with no API token, or empty
// when the address is loopback or a token is configured.
func exposureWarning(tokenSet bool, addr string) string {
	if tokenSet || httpguard.IsLoopbackAddr(addr) {
		return ""
	}
	return "WARNING: the API listens on " + addr + ", not only on this machine, and no API token is set: anyone who can reach the port can use it. Set NEXUS_API_TOKEN, restrict the network and terminate TLS in front (docs/deployment-security.md)."
}

// warnIfExposed logs exposureWarning for the daemon's effective configuration.
func warnIfExposed(ctx context.Context, orch ports.Orchestrator, addr string) {
	cfg, err := orch.GetRuntimeConfig(ctx)
	if w := exposureWarning(err == nil && cfg.APIToken != "", addr); w != "" {
		log.Print(w)
	}
}

// runHTTP serves handler on addr until ctx is cancelled, then gives in-flight requests grace to
// finish before closing the rest.
func runHTTP(ctx context.Context, addr string, handler http.Handler, grace time.Duration) error {
	// Cancelled when shutdown starts so long-lived streams end promptly.
	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()
	srv := &http.Server{
		Addr:         addr,
		BaseContext:  func(net.Listener) context.Context { return baseCtx },
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0, // no write timeout — required for long-lived SSE connections
		IdleTimeout:  60 * time.Second,
	}

	drained := make(chan struct{})
	go func() {
		defer close(drained)
		<-ctx.Done()
		cancelBase()
		shutCtx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			log.Printf("httpapi: shutdown grace period elapsed, closing remaining connections: %v", err)
			_ = srv.Close()
		}
	}()

	log.Printf("httpapi: listening on %s", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err // the address could not be served; nothing is shutting down
	}
	<-drained // wait until the in-flight requests are done
	return nil
}

// activityBroadcasterSetter is satisfied by *services.ActivityService.
// Defined as a local interface to avoid importing the services package from an inbound adapter.
type activityBroadcasterSetter interface {
	SetBroadcaster(ports.ActivityBroadcaster)
}

// StartServerFull is like StartServer but also wires an activity service for
// the activity observatory endpoints and SSE broadcasting of activity events.
func StartServerFull(ctx context.Context, orch ports.Orchestrator, brain ports.BrainService, addr string, actSvc activityQuerier, logHub ...*LogHub) error {
	extras := Extras{Activity: actSvc}
	if len(logHub) > 0 {
		extras.LogHub = logHub[0]
	}
	return StartServerWith(ctx, orch, brain, addr, extras)
}

// Extras are the optional collaborators of StartServerWith.
type Extras struct {
	Activity     activityQuerier          // activity timeline service; nil disables /api/activities
	LogHub       *LogHub                  // log capture for /api/logs; nil disables it
	Gateway      http.Handler             // OpenAI-compatible gateway mounted under /v1; nil disables it
	MCPAddr      string                   // companion MCP server address, advertised by /.well-known/nexus.json
	Workspaces   ports.WorkspacePolicy    // configured workspace roots, nil for legacy behavior
	Capabilities ports.CapabilityReporter // answers /api/capabilities; nil reports a "dev" build
}

// StartServerWith starts the REST API with every optional collaborator in
// Extras. It blocks until ctx is cancelled.
func StartServerWith(ctx context.Context, orch ports.Orchestrator, brain ports.BrainService, addr string, extras Extras) error {
	actSvc, logHub := extras.Activity, extras.LogHub
	hub := NewHub()
	if bs, ok := orch.(broadcasterSetter); ok {
		bs.SetBroadcaster(hub)
	}
	if actSvc != nil {
		if abs, ok := actSvc.(activityBroadcasterSetter); ok {
			abs.SetBroadcaster(hub)
		}
	}
	s := NewServer(orch, brain, hub).WithGuard(httpguard.New(addr)).WithUI(webui.Embedded("/app/")).WithMCPAddr(extras.MCPAddr)
	s.WithWorkspaces(extras.Workspaces)
	if extras.Capabilities != nil {
		s.WithCapabilities(extras.Capabilities)
	}
	if extras.Gateway != nil {
		s.WithGateway(extras.Gateway)
	}
	if logHub != nil {
		s.WithLogHub(logHub)
	}
	if actSvc != nil {
		s.WithActivityService(actSvc)
	}
	// Start periodic background plan discovery scans.
	StartPlanScanWorker(ctx, orch, 5*time.Minute)
	return runHTTP(ctx, addr, s.Handler(), shutdownGrace)
}
