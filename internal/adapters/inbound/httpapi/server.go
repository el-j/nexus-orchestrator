// Package httpapi provides the REST API inbound adapter for nexusOrchestrator.
// It serves task management endpoints under /api/tasks, provider discovery,
// and a Server-Sent Events stream for real-time updates.
package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server holds the HTTP API dependencies.
type Server struct {
	orch          ports.Orchestrator
	hub           *Hub
	logHub        *LogHub
	activitySvc   activityQuerier
	eventReplay   ports.TaskEventReplaySource
	brain         ports.BrainService
	workspaces    ports.WorkspacePolicy
	capabilities  ports.CapabilityReporter // answers GET /api/capabilities
	operations    ports.OperationsReporter // answers GET /api/ops
	guard         *httpguard.Policy
	serviceTokens serviceTokens // scoped consumer tokens from NEXUS_SERVICE_TOKENS
	gateway       http.Handler  // OpenAI-compatible routes served under /v1; nil serves none
	mcpAddr       string        // listen address of the companion MCP server, advertised in discovery
	proxyURL      string        // address of the optional reverse proxy, advertised in discovery
	ui            http.Handler  // the full frontend, served under /app/ (nil: only the built-in dashboard)
}

// WithWorkspaces enables optional workspace root enforcement and discovery.
func (s *Server) WithWorkspaces(policy ports.WorkspacePolicy) *Server {
	s.workspaces = policy
	return s
}

// NewServer constructs a Server. hub may be nil to disable SSE.
func NewServer(orch ports.Orchestrator, brain ports.BrainService, hub *Hub) *Server {
	s := &Server{orch: orch, brain: brain, hub: hub}
	s.capabilities = services.NewCapabilityService(domain.BuildInfo{Version: "dev"}, orch, nil, brain != nil)
	usage, _ := orch.(ports.UsageQuerier)
	s.operations = services.NewOperationsService(orch, orch, usage, brain)
	if source, ok := orch.(ports.TaskEventReplaySource); ok {
		s.eventReplay = source
	}
	return s
}

// WithOperations sets the reporter behind GET /api/ops; the default reads the orchestrator in process.
func (s *Server) WithOperations(reporter ports.OperationsReporter) *Server {
	s.operations = reporter
	return s
}

// WithCapabilities sets the reporter behind GET /api/capabilities; the default reports a "dev" build.
func (s *Server) WithCapabilities(reporter ports.CapabilityReporter) *Server {
	s.capabilities = reporter
	return s
}

// WithEventReplaySource configures durable task-status replay independently of
// the live broadcast hub.
func (s *Server) WithEventReplaySource(source ports.TaskEventReplaySource) *Server {
	s.eventReplay = source
	return s
}

// WithGuard sets the Origin/Host policy applied to every request. Without it
// the handler still rejects foreign browser origins but does not check Host.
func (s *Server) WithGuard(g *httpguard.Policy) *Server {
	s.guard = g
	return s
}

// WithUI serves the full frontend under /app/ and makes the root point there. h is expected to
// answer the whole /app/ subtree (see package webui); nil keeps only the built-in dashboard.
func (s *Server) WithUI(h http.Handler) *Server {
	s.ui = h
	return s
}

// WithGateway mounts an OpenAI-compatible gateway under /v1, behind the same guards and token as /api.
func (s *Server) WithGateway(h http.Handler) *Server {
	s.gateway = h
	return s
}

// WithMCPAddr records the listen address of the companion MCP server so the
// discovery document can advertise where it actually is.
func (s *Server) WithMCPAddr(addr string) *Server {
	s.mcpAddr = addr
	return s
}

// WithProxyURL records the address of the optional reverse proxy so the discovery document can
// advertise it. An empty URL means no proxy runs.
func (s *Server) WithProxyURL(url string) *Server {
	s.proxyURL = url
	return s
}

// WithLogHub configures the Server to capture and stream log entries via SSE.
func (s *Server) WithLogHub(h *LogHub) *Server {
	s.logHub = h
	return s
}

// WithActivityService injects an activity querier for the activity endpoints.
func (s *Server) WithActivityService(svc activityQuerier) *Server {
	s.activitySvc = svc
	return s
}

// broadcasterSetter is satisfied by *services.OrchestratorService. Defined here
// as a local interface to avoid importing the services package from an inbound adapter.
type broadcasterSetter interface {
	SetBroadcaster(ports.EventBroadcaster)
}

// Handler returns the fully configured chi router.
// maxBodySize limits request bodies to 1 MB.
func maxBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next.ServeHTTP(w, r)
	})
}

// securityHeaders sets the headers that keep the dashboard from being framed or sniffed.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware allows requests from the Wails WebView (wails://localhost on macOS and Linux,
// http://wails.localhost on Windows; wails://wails is what Wails 2 used) and the local browser.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "wails://localhost" || origin == "wails://wails" || origin == "wails://wails.localhost" || origin == "http://wails.localhost" || strings.HasPrefix(origin, "http://localhost:") {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// tokenAuthMiddleware requires a bearer token when one is configured: the daemon token (environment or
// settings), which may do everything, or a service token from NEXUS_SERVICE_TOKENS, which may do what its
// scopes say. Without any, the API is open on the loopback.
func (s *Server) tokenAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := os.Getenv("NEXUS_API_TOKEN")
		if token == "" && s.orch != nil {
			if cfg, err := s.orch.GetRuntimeConfig(r.Context()); err == nil {
				token = cfg.APIToken
			}
		}
		service := s.serviceTokens.get()

		// If no token is configured, allow requests (backward compatible default).
		if token == "" && len(service) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		if !requiresToken(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		auth := r.Header.Get("Authorization")
		const prefix = "Bearer "
		given := strings.TrimSpace(strings.TrimPrefix(auth, prefix))
		if !strings.HasPrefix(auth, prefix) {
			writeJSONError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		// Constant-time comparison so response timing does not leak the token.
		if token != "" && subtle.ConstantTimeCompare([]byte(given), []byte(token)) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		svc, ok := s.serviceTokens.match(given)
		if !ok {
			writeJSONError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if need := requiredScope(r.Method, r.URL.Path); !scopeAllows(svc.Scopes, need) {
			log.Printf("httpapi: service token %q lacks the %s scope for %s %s", svc.Name, need, r.Method, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "insufficient scope", "code": "insufficient_scope", "required": need})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Handler returns the server's root http.Handler, with every middleware applied.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(requestID)
	r.Use(accessLog)
	r.Use(middleware.Recoverer)
	guard := s.guard
	if guard == nil {
		guard = httpguard.New("")
	}
	r.Use(guard.Middleware)
	r.Use(corsMiddleware)
	r.Use(s.tokenAuthMiddleware)
	r.Use(maxBodySize)
	r.Use(s.workspaceMiddleware)
	r.Use(securityHeaders)

	s.mount(r)
	return r
}

// mount registers every route of the server on r. Handler and the published contract both use it, so
// the contract lists exactly the routes that are served.
func (s *Server) mount(r chi.Router) {
	s.routeUI(r)
	s.routeTasks(r)
	s.routeProviders(r)
	s.routeSessions(r)
	s.routeSystem(r)
	s.routeBrain(r)
	s.routeGateway(r)
}

// requiresToken reports whether a request path needs the bearer token when one is configured. Only
// /api/* and the gateway under /v1 are guarded; UI routes stay public so the app can load, and health
// the capability report and the discovery documents are public so a client can find out how to authenticate.
func requiresToken(path string) bool {
	if !strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/v1/") {
		return false
	}
	switch path {
	case "/api/health", "/api/howto", "/api/capabilities", "/.well-known/nexus.json":
		return false
	}
	return true
}

// writeJSONError sets Content-Type to application/json, writes the HTTP status
// code, and encodes {"error":"<msg>"} as the response body.
func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": msg}); err != nil {
		log.Printf("httpapi: json encode: %v", err)
	}
}

// writeQueueFull answers 429 with a Retry-After hint: a full queue is a
// transient condition clients should back off from, not a server fault.
func writeQueueFull(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "5")
	writeJSONError(w, "queue is full; retry later", http.StatusTooManyRequests)
}

// writeJSON sets Content-Type to application/json, writes the given HTTP status
// code, and encodes v as the response body.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("httpapi: json encode: %v", err)
	}
}

// handleHealth answers the liveness probe with the service name.
func (*Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthReply{Status: "ok", Service: "nexus-orchestrator"})
}

// handleGetLogs returns a JSON array of buffered log entries from the ring buffer.
func (s *Server) handleGetLogs(w http.ResponseWriter, _ *http.Request) {
	if s.logHub == nil {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
		return
	}
	entries := s.logHub.Buffer()
	writeJSON(w, http.StatusOK, entries)
}

// handleLatestEventID returns the durable task status-event sequence high-water mark.
func (s *Server) handleLatestEventID(w http.ResponseWriter, r *http.Request) {
	if s.eventReplay == nil {
		writeJSONError(w, "event replay not configured", http.StatusServiceUnavailable)
		return
	}
	id, err := s.eventReplay.LatestTaskEventID(r.Context())
	if err != nil {
		writeJSONError(w, "could not read latest task event ID", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, latestEventReply{ID: id})
}
