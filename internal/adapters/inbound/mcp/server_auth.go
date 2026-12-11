package mcp

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"
)

// isAllowedOrigin reports whether a browser Origin may call the server: a listed origin, or a listed
// one with any port.
func (s *Server) isAllowedOrigin(origin string) bool {
	if s.allowedOrigins[origin] {
		return true
	}
	// Allow origins with any port on localhost/127.0.0.1.
	for allowed := range s.allowedOrigins {
		if strings.HasPrefix(origin, allowed+":") {
			return true
		}
	}
	return false
}

// writeCORSHeaders answers the CORS preflight and echoes the Origin back only when isAllowedOrigin
// accepts it.
func (s *Server) writeCORSHeaders(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && s.isAllowedOrigin(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Mcp-Session-Id, MCP-Protocol-Version")
	w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
}

// protectedPath reports whether path serves MCP traffic and so needs the bearer token.
func protectedPath(path string) bool {
	switch path {
	case "/mcp", "/sse", "/messages":
		return true
	}
	return false
}

// authorized reports whether the request may proceed: always when no token is configured or the path
// is not an MCP endpoint, otherwise only with the matching bearer token.
func (s *Server) authorized(ctx context.Context, path, authHeader string) bool {
	expected := s.effectiveAuthToken(ctx)
	if expected == "" || !protectedPath(path) {
		return true
	}
	if len(authHeader) < len("Bearer ")+1 {
		return false
	}
	if !strings.EqualFold(authHeader[:len("Bearer ")], "Bearer ") {
		return false
	}
	token := strings.TrimSpace(authHeader[len("Bearer "):]) // an empty token never equals the configured one
	return subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1
}

// effectiveAuthToken is the token a request must carry: the one the server was started with, else the
// one stored in the settings, else none (open).
func (s *Server) effectiveAuthToken(ctx context.Context) string {
	if strings.TrimSpace(s.authToken) != "" {
		return strings.TrimSpace(s.authToken)
	}
	if s.orch == nil {
		return ""
	}
	cfg, err := s.orch.GetRuntimeConfig(ctx)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cfg.MCPToken)
}
