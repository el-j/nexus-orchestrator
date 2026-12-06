package mcp_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestSSE_TokenAuth_RejectsMissingBearer(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOKEN", "secret-token")
	srv := newServer(t, &mockOrch{})
	resp, err := http.Get(srv.URL + "/sse")
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: want 401, got %d", resp.StatusCode)
	}
}

func TestSSE_TokenAuth_AllowsValidBearer(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOKEN", "secret-token")
	srv := newServer(t, &mockOrch{})
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/sse", http.NoBody)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /sse with auth: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: want 200, got %d", resp.StatusCode)
	}
}

func TestMessages_TokenAuth_RejectsMissingBearer(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOKEN", "secret-token")
	srv := newServer(t, &mockOrch{})
	resp, err := http.Post(srv.URL+"/messages?sessionId=nonexistent", "application/json", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil {
		t.Fatalf("POST /messages: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", resp.StatusCode)
	}
}

func TestMCP_OriginValidation_NoOrigin_Passes(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	// No Origin header
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden {
		t.Error("requests without Origin should not be blocked")
	}
}

func TestMCP_OriginValidation_Localhost_Passes(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden {
		t.Error("localhost origin should be allowed")
	}
}

func TestMCP_OriginValidation_ForeignOrigin_Blocked(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	req, _ := http.NewRequest("POST", srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example.com")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("foreign origin should be blocked, got %d", resp.StatusCode)
	}
}

func TestMCP_CORS_Preflight(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	req, _ := http.NewRequest("OPTIONS", srv.URL+"/mcp", http.NoBody)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("OPTIONS: want 204, got %d", resp.StatusCode)
	}
	if allow := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(allow, "POST") {
		t.Errorf("Allow-Methods: want POST, got %q", allow)
	}
	if allow := resp.Header.Get("Access-Control-Allow-Headers"); !strings.Contains(allow, "Authorization") {
		t.Errorf("Allow-Headers: want Authorization, got %q", allow)
	}
}

func TestAuth_OnlyAWellFormedMatchingBearerTokenPasses(t *testing.T) {
	t.Setenv("NEXUS_MCP_TOKEN", "secret-token")
	srv := newServer(t, &mockOrch{})
	for header, want := range map[string]int{
		"":                       http.StatusUnauthorized,
		"Bearer":                 http.StatusUnauthorized, // too short to hold a token
		"Bearer ":                http.StatusUnauthorized,
		"Basic secret-token":     http.StatusUnauthorized, // wrong scheme
		"Bearer     ":            http.StatusUnauthorized, // blank token
		"Bearer wrong-token":     http.StatusUnauthorized,
		"Bearer secret-token":    http.StatusOK,
		"bearer  secret-token  ": http.StatusOK, // scheme is case-insensitive, whitespace is trimmed
	} {
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		if err != nil {
			t.Fatal(err)
		}
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Authorization %q: status %d, want %d", header, resp.StatusCode, want)
		}
	}
}

func TestOrigin_AnyPortOnAnAllowedHostPasses_AForeignOriginDoesNot(t *testing.T) {
	srv := newServer(t, &mockOrch{})
	for origin, want := range map[string]int{
		"http://localhost:5173":    http.StatusOK,
		"http://127.0.0.1:63987":   http.StatusOK,
		"http://localhost.evil.io": http.StatusForbidden,
		"https://evil.example":     http.StatusForbidden,
	} {
		req, err := http.NewRequest(http.MethodGet, srv.URL+"/health", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", origin)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("Origin %q: status %d, want %d", origin, resp.StatusCode, want)
		}
	}
}
