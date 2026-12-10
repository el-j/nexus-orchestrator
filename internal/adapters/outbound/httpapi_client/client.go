// Package httpapi_client provides an HTTP client that implements ports.Orchestrator
// by forwarding calls to a running nexusOrchestrator daemon via its HTTP API.
package httpapi_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// maxErrorBody bounds how much of an error response is read to extract the
// server's message.
const maxErrorBody = 4 << 10

// Compile-time proof that Client satisfies the orchestrator and usage querier ports.
var (
	_ ports.Orchestrator = (*Client)(nil)
	_ ports.UsageQuerier = (*Client)(nil)
)

// Client forwards orchestrator calls to the running nexusOrchestrator HTTP API.
type Client struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewClient returns a new Client that talks to the nexusOrchestrator daemon at baseURL.
// The bearer token, when the daemon requires one, is read from NEXUS_API_TOKEN.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   strings.TrimSpace(os.Getenv("NEXUS_API_TOKEN")),
		client:  http.DefaultClient,
	}
}

// NewClientWithHTTP returns a Client that uses the provided *http.Client for all requests.
// This allows injecting custom timeouts, TLS config, or test transports.
func NewClientWithHTTP(baseURL string, httpClient *http.Client) *Client {
	c := NewClient(baseURL)
	c.client = httpClient
	return c
}

// newRequest builds a request to the daemon and adds the bearer token when one is set.
func (r *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, r.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	return req, nil
}

// call describes one daemon request.
type call struct {
	op       string // short operation name used in error messages, e.g. "submit task"
	method   string
	path     string // request path, including any already-encoded query string
	body     any    // marshalled to JSON when non-nil
	ok       []int  // accepted status codes; defaults to {200}
	notFound bool   // map HTTP 404 to domain.ErrNotFound
}

// fetch performs the call and returns the decoded response as a T.
func fetch[T any](ctx context.Context, r *Client, c call) (T, error) {
	var out T
	err := r.send(ctx, c, &out)
	return out, err
}

// send performs c and, when out is non-nil and the response carries a body,
// decodes the JSON response into out. All failures are wrapped as
// "remote: <op>: ..."; a 404 wraps domain.ErrNotFound when c.notFound is set,
// and any other unexpected status includes the server's {"error": "..."} message.
func (r *Client) send(ctx context.Context, c call, out any) error {
	var reader io.Reader
	if c.body != nil {
		payload, err := json.Marshal(c.body)
		if err != nil {
			return fmt.Errorf("remote: %s: marshal request: %w", c.op, err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := r.newRequest(ctx, c.method, c.path, reader)
	if err != nil {
		return fmt.Errorf("remote: %s: build request: %w", c.op, err)
	}
	if c.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("remote: %s: %w", c.op, err)
	}
	defer resp.Body.Close()

	if c.notFound && resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("remote: %s: %w", c.op, domain.ErrNotFound)
	}
	ok := c.ok
	if len(ok) == 0 {
		ok = []int{http.StatusOK}
	}
	if !slices.Contains(ok, resp.StatusCode) {
		return fmt.Errorf("remote: %s: unexpected status %d%s", c.op, resp.StatusCode, serverMessage(resp.Body))
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("remote: %s: decode response: %w", c.op, err)
	}
	return nil
}

// serverMessage extracts ": <message>" from a {"error":"<message>"} body, or
// returns "" when the body has no such field.
func serverMessage(body io.Reader) string {
	var e struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(body, maxErrorBody)).Decode(&e); err != nil || e.Error == "" {
		return ""
	}
	return ": " + e.Error
}

// query returns "?key=value" with both parts URL-escaped.
func query(key, value string) string {
	return "?" + url.Values{key: {value}}.Encode()
}

// esc escapes a value for use as one URL path segment.
func esc(s string) string { return url.PathEscape(s) }

var (
	statusCreated = []int{http.StatusCreated}
	statusNoBody  = []int{http.StatusNoContent}
	statusOKOrNil = []int{http.StatusOK, http.StatusNoContent}
	statusAny2xx  = []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent}
)

// ── Tasks ────────────────────────────────────────────────────────────────────

// ── Providers ────────────────────────────────────────────────────────────────

// ── Runtime configuration ────────────────────────────────────────────────────

// ── AI sessions and agents ───────────────────────────────────────────────────
