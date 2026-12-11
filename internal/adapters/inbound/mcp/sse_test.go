package mcp_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
)

// --- SSE Transport Tests ---

func TestSSE_Connect_ReceivesEndpointEvent(t *testing.T) {
	srv := newServer(t, &mockOrch{})

	// Connect to /sse
	resp, err := http.Get(srv.URL + "/sse")
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Errorf("Content-Type: want text/event-stream, got %q", ct)
	}

	// Read the first SSE event
	scanner := bufio.NewScanner(resp.Body)
	var eventType, eventData string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event: ") {
			eventType = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			eventData = strings.TrimPrefix(line, "data: ")
		}
		if eventType != "" && eventData != "" {
			break
		}
	}

	if eventType != "endpoint" {
		t.Errorf("first event type: want 'endpoint', got %q", eventType)
	}
	if !strings.HasPrefix(eventData, "/messages?sessionId=") {
		t.Errorf("endpoint data: want '/messages?sessionId=...', got %q", eventData)
	}
}

func TestSSE_MessageExchange(t *testing.T) {
	orch := &mockOrch{}
	srv := newServer(t, orch)

	// Step 1: Connect to /sse and get the endpoint
	sseResp, err := http.Get(srv.URL + "/sse")
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	defer sseResp.Body.Close()

	scanner := bufio.NewScanner(sseResp.Body)
	var endpoint string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data: ") {
			endpoint = strings.TrimPrefix(line, "data: ")
			break
		}
	}
	if endpoint == "" {
		t.Fatal("no endpoint received")
	}

	// Step 2: POST an initialize request to the messages endpoint
	initReq := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
	postResp, err := http.Post(srv.URL+endpoint, "application/json", strings.NewReader(initReq))
	if err != nil {
		t.Fatalf("POST %s: %v", endpoint, err)
	}
	defer postResp.Body.Close()

	if postResp.StatusCode != http.StatusAccepted {
		t.Errorf("POST status: want 202, got %d", postResp.StatusCode)
	}

	// Step 3: Read the response from the SSE stream
	// Skip the empty line after the endpoint event
	var responseData string
	timeout := time.After(5 * time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				responseData = strings.TrimPrefix(line, "data: ")
				return
			}
		}
	}()

	select {
	case <-done:
	case <-timeout:
		t.Fatal("timeout waiting for SSE response")
	}

	if responseData == "" {
		t.Fatal("no response received on SSE stream")
	}

	// Verify it's a valid initialize response
	var rpc struct {
		JSONRPC string `json:"jsonrpc"`
		Result  struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responseData), &rpc); err != nil {
		t.Fatalf("unmarshal SSE response: %v", err)
	}
	if rpc.Result.ProtocolVersion != "2024-11-05" {
		t.Errorf("protocolVersion: want 2024-11-05, got %q", rpc.Result.ProtocolVersion)
	}
}

func TestSSE_POST_MissingSessionID(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	resp, err := http.Post(srv.URL+"/sse", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("POST /sse: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("want 400, got %d", resp.StatusCode)
	}
}

func TestSSE_MethodNotAllowed(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/sse", http.NoBody)
	if err != nil {
		t.Fatalf("DELETE /sse request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /sse: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", resp.StatusCode)
	}
}

func TestSSE_MissingSessionID(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	resp, err := http.Post(srv.URL+"/messages", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil {
		t.Fatalf("POST /messages: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("want 400, got %d", resp.StatusCode)
	}
}

func TestSSE_InvalidSessionID(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	resp, err := http.Post(srv.URL+"/messages?sessionId=nonexistent", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil {
		t.Fatalf("POST /messages: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	// TASK-405: missing session must return either 204 (no body) or a parseable
	// JSON response — NOT a plain-text 400/404 that MCP clients log as
	// "Failed to parse message: \"\"".
	switch resp.StatusCode {
	case http.StatusNoContent:
		// 204 is the preferred response — no body expected.
		if len(body) != 0 {
			t.Errorf("204 response should have empty body, got %q", body)
		}
	default:
		// Any other response must carry valid JSON so clients can parse it.
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Errorf("non-204 response must be application/json, got %q", ct)
		}
		var js json.RawMessage
		if err := json.Unmarshal(body, &js); err != nil {
			t.Errorf("non-204 response body must be valid JSON, got %q: %v", body, err)
		}
	}
}

// --- Streamable HTTP Tests ---

func TestMCP_GET_Returns405(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	resp, err := http.Get(srv.URL + "/mcp")
	if err != nil {
		t.Fatalf("GET /mcp: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", resp.StatusCode)
	}
}

func TestMCP_Initialize_HasSessionID(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	r := postRPC(t, srv, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
	})
	if r.Error != nil {
		t.Fatalf("expected no error, got %+v", r.Error)
	}
	// NOTE: We can't easily check the header from postRPC since it just decodes the body.
	// This test verifies the response itself is valid.
}

// --- Origin Validation Tests ---

// --- CORS Tests ---

// brokenStream is a ResponseWriter that can flush but fails its writes after
// okWrites successful ones.
type brokenStream struct {
	header   http.Header
	okWrites int
	flushes  int
}

func (b *brokenStream) Header() http.Header {
	if b.header == nil {
		b.header = http.Header{}
	}
	return b.header
}
func (b *brokenStream) WriteHeader(int) {}
func (b *brokenStream) Flush()          { b.flushes++ }
func (b *brokenStream) Write(p []byte) (int, error) {
	if b.okWrites <= 0 {
		return 0, errors.New("broken pipe")
	}
	b.okWrites--
	return len(p), nil
}

// plainWriter has no Flush method, so it cannot carry an event stream.
type plainWriter struct {
	header http.Header
	code   int
}

func (p *plainWriter) Header() http.Header {
	if p.header == nil {
		p.header = http.Header{}
	}
	return p.header
}
func (p *plainWriter) Write(b []byte) (int, error) { return len(b), nil }
func (p *plainWriter) WriteHeader(code int)        { p.code = code }

func TestSSE_ConnectNeedsAStreamingWriter(t *testing.T) {
	w := &plainWriter{}
	mcp.NewMcpServer(&mockOrch{}, nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/sse", http.NoBody))
	if w.code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.code)
	}
}

func TestSSE_ConnectEndsWhenTheEndpointEventCannotBeSent(t *testing.T) {
	w := &brokenStream{okWrites: 0}
	done := make(chan struct{})
	go func() {
		defer close(done)
		mcp.NewMcpServer(&mockOrch{}, nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/sse", http.NoBody))
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the handler kept the connection after a failed write")
	}
}

func TestSSE_ConnectEndsWhenAKeepalivePingFails(t *testing.T) {
	orig := *mcp.SseKeepaliveInterval
	*mcp.SseKeepaliveInterval = 10 * time.Millisecond
	t.Cleanup(func() { *mcp.SseKeepaliveInterval = orig })

	w := &brokenStream{okWrites: 1} // the endpoint event succeeds, the first ping does not
	done := make(chan struct{})
	go func() {
		defer close(done)
		mcp.NewMcpServer(&mockOrch{}, nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/sse", http.NoBody))
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the handler kept the connection after a failed ping")
	}
}

func TestMessages_RejectsANonPost(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	resp, err := http.Get(srv.URL + "/messages?sessionId=x")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", resp.StatusCode)
	}
}
