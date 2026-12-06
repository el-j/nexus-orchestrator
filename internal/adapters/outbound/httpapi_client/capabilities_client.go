package httpapi_client

import (
	"context"
	"net/http"
	"net/url"

	"nexus-orchestrator/internal/core/domain"
)

// GetCapabilities asks a running daemon what it is and can do (GET /api/capabilities). It implements
// ports.CapabilityReporter, so the CLI and the desktop app ask a remote daemon the way they ask the
// in-process one.
func (r *Client) GetCapabilities(ctx context.Context, clientContract string) (domain.Capabilities, error) {
	path := "/api/capabilities"
	if clientContract != "" {
		path += "?" + url.Values{"clientContract": {clientContract}}.Encode()
	}
	var out domain.Capabilities
	err := r.send(ctx, call{op: "get capabilities", method: http.MethodGet, path: path}, &out)
	return out, err
}
