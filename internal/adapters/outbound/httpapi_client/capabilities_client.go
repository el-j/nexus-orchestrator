package httpapi_client

import (
	"context"
	"net/http"
	"net/url"

	"nexus-orchestrator/internal/core/domain"
)

// getReport reads one report from the daemon: GET path, with the optional query parameter name=value.
func getReport[T any](ctx context.Context, r *Client, op, path, name, value string) (T, error) {
	if value != "" {
		path += "?" + url.Values{name: {value}}.Encode()
	}
	var out T
	err := r.send(ctx, call{op: op, method: http.MethodGet, path: path}, &out)
	return out, err
}

// GetCapabilities asks a running daemon what it is and can do (GET /api/capabilities). It implements
// ports.CapabilityReporter, so the CLI and the desktop app ask a remote daemon the way they ask the
// in-process one.
func (r *Client) GetCapabilities(ctx context.Context, clientContract string) (domain.Capabilities, error) {
	return getReport[domain.Capabilities](ctx, r, "get capabilities", "/api/capabilities", "clientContract", clientContract)
}
