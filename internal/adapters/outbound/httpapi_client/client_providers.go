package httpapi_client

import (
	"context"
	"net/http"
	"net/url"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"time"
)

// GetProviders lists the active providers.
func (r *Client) GetProviders() ([]ports.ProviderInfo, error) {
	var out []ports.ProviderInfo
	err := r.send(context.Background(), call{op: "get providers", method: http.MethodGet, path: "/api/providers"}, &out)
	return out, err
}

// GetUsage reads the usage ledger from the daemon: tokens and cost per provider, model and role for the
// calls made at or after since (the zero time means everything).
func (r *Client) GetUsage(ctx context.Context, since time.Time) ([]domain.UsageSummary, error) {
	return r.GetUsageForProject(ctx, since, "")
}

// GetUsageForProject reads the usage ledger filtered by projectPath (or all when empty).
func (r *Client) GetUsageForProject(ctx context.Context, since time.Time, projectPath string) ([]domain.UsageSummary, error) {
	window := "all"
	if !since.IsZero() {
		window = since.UTC().Format(time.RFC3339)
	}
	path := "/api/usage?since=" + url.QueryEscape(window)
	if projectPath != "" {
		path += "&projectPath=" + url.QueryEscape(projectPath)
	}
	var out struct {
		Usage []domain.UsageSummary `json:"usage"`
	}
	err := r.send(ctx, call{op: "get usage", method: http.MethodGet, path: path}, &out)
	return out.Usage, err
}

// PreviewRouting asks the daemon how it would order the providers for a task of role in the project.
func (r *Client) PreviewRouting(ctx context.Context, projectPath, role string) (domain.RoutingPreview, error) {
	var out domain.RoutingPreview
	q := url.Values{"projectPath": {projectPath}}
	if role != "" {
		q.Set("role", role)
	}
	err := r.send(ctx, call{op: "preview routing", method: http.MethodGet, path: "/api/routing?" + q.Encode()}, &out)
	return out, err
}

// GetProjectPolicy reads the project's .nexus/policy.json from the daemon; the bool is false when the
// project has none.
func (r *Client) GetProjectPolicy(ctx context.Context, projectPath string) (domain.ProjectPolicy, bool, error) {
	var out struct {
		Found  bool                 `json:"found"`
		Policy domain.ProjectPolicy `json:"policy"`
	}
	path := "/api/policy?" + url.Values{"projectPath": {projectPath}}.Encode()
	err := r.send(ctx, call{op: "get policy", method: http.MethodGet, path: path}, &out)
	return out.Policy, out.Found, err
}

// SetProjectPolicy asks the daemon to validate and write the project's .nexus/policy.json.
func (r *Client) SetProjectPolicy(ctx context.Context, projectPath string, p domain.ProjectPolicy) error {
	path := "/api/policy?" + url.Values{"projectPath": {projectPath}}.Encode()
	return r.send(ctx, call{op: "set policy", method: http.MethodPut, path: path, body: p}, nil)
}

// RegisterCloudProvider registers an adapter for cfg at runtime.
func (r *Client) RegisterCloudProvider(cfg domain.ProviderConfig) error {
	return r.send(context.Background(), call{op: "register provider", method: http.MethodPost, path: "/api/providers", body: cfg, ok: statusCreated}, nil)
}

// RemoveProvider deregisters the named provider.
func (r *Client) RemoveProvider(name string) error {
	return r.send(context.Background(), call{op: "remove provider", method: http.MethodDelete, path: "/api/providers/" + esc(name), ok: statusNoBody, notFound: true}, nil)
}

// GetProviderModels lists the model catalogue of the named provider.
func (r *Client) GetProviderModels(name string) ([]string, error) {
	var out []string
	err := r.send(context.Background(), call{op: "get provider models", method: http.MethodGet, path: "/api/providers/" + esc(name) + "/models", notFound: true}, &out)
	return out, err
}

// AddProviderConfig persists a new provider configuration.
func (r *Client) AddProviderConfig(ctx context.Context, cfg domain.ProviderConfig) (domain.ProviderConfig, error) {
	var out domain.ProviderConfig
	err := r.send(ctx, call{op: "add provider config", method: http.MethodPost, path: "/api/providers/config", body: cfg, ok: statusCreated}, &out)
	return out, err
}

// UpdateProviderConfig overwrites an existing provider configuration.
func (r *Client) UpdateProviderConfig(ctx context.Context, cfg domain.ProviderConfig) (domain.ProviderConfig, error) {
	var out domain.ProviderConfig
	err := r.send(ctx, call{op: "update provider config", method: http.MethodPut, path: "/api/providers/config/" + esc(cfg.ID), body: cfg, notFound: true}, &out)
	return out, err
}

// RemoveProviderConfig deletes a persisted provider configuration.
func (r *Client) RemoveProviderConfig(ctx context.Context, id string) error {
	return r.send(ctx, call{op: "remove provider config", method: http.MethodDelete, path: "/api/providers/config/" + esc(id), ok: statusNoBody, notFound: true}, nil)
}

// ListProviderConfigs returns all persisted provider configurations.
func (r *Client) ListProviderConfigs(ctx context.Context) ([]domain.ProviderConfig, error) {
	var out []domain.ProviderConfig
	err := r.send(ctx, call{op: "list provider configs", method: http.MethodGet, path: "/api/providers/config"}, &out)
	return out, err
}

// GetDiscoveredProviders returns auto-detected providers that are not yet promoted.
func (r *Client) GetDiscoveredProviders() ([]domain.DiscoveredProvider, error) {
	var out []domain.DiscoveredProvider
	err := r.send(context.Background(), call{op: "get discovered providers", method: http.MethodGet, path: "/api/providers/discovered"}, &out)
	return out, err
}

// TriggerScan asks the daemon to rescan the machine for providers. A 204 reply
// means the scan found nothing and yields an empty (non-nil) slice.
func (r *Client) TriggerScan(ctx context.Context) ([]domain.DiscoveredProvider, error) {
	out := []domain.DiscoveredProvider{}
	err := r.send(ctx, call{op: "trigger scan", method: http.MethodPost, path: "/api/providers/discovered/scan", ok: statusOKOrNil}, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PromoteProvider promotes a discovered provider to a configured one.
func (r *Client) PromoteProvider(ctx context.Context, id string) error {
	return r.send(ctx, call{op: "promote provider", method: http.MethodPost, path: "/api/providers/promote/" + esc(id), ok: statusAny2xx, notFound: true}, nil)
}

// GetRuntimeConfig returns the daemon's runtime configuration. Only the queue
// cap is exposed over GET; tokens are never returned by that endpoint.
func (r *Client) GetRuntimeConfig(ctx context.Context) (domain.RuntimeConfig, error) {
	var out struct {
		QueueCap int `json:"queueCap"`
	}
	err := r.send(ctx, call{op: "get config", method: http.MethodGet, path: "/api/config"}, &out)
	return domain.RuntimeConfig{QueueCap: out.QueueCap}, err
}

// UpdateRuntimeConfig applies a partial update and returns the resulting
// configuration, including any newly rotated tokens.
func (r *Client) UpdateRuntimeConfig(ctx context.Context, update domain.RuntimeConfigUpdate) (domain.RuntimeConfig, error) {
	var out struct {
		QueueCap int    `json:"queueCap"`
		APIToken string `json:"apiToken,omitempty"`
		MCPToken string `json:"mcpToken,omitempty"`
	}
	err := r.send(ctx, call{op: "update config", method: http.MethodPut, path: "/api/config", body: update}, &out)
	return domain.RuntimeConfig{QueueCap: out.QueueCap, APIToken: out.APIToken, MCPToken: out.MCPToken}, err
}
