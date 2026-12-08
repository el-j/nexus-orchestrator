package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/core/services"
)

func guardedServer(t *testing.T, key string) http.Handler {
	t.Helper()
	disc := services.NewDiscoveryService(&fakeClient{name: "OpenAI", model: "gpt-4o", alive: true})
	cfg := Config{APIKey: key}
	return NewServer(cfg, NewGateway(cfg, disc)).WithGuard(httpguard.New("127.0.0.1:63991").Middleware).Handler()
}

func get(h http.Handler, host, origin, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "http://"+host+"/v1/models", http.NoBody)
	req.Host = host
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// guarantee: GW4
func TestServer_TheGuardKeepsABrowserPageFromUsingTheProxy(t *testing.T) {
	h := guardedServer(t, "")
	if w := get(h, "127.0.0.1:63991", "https://evil.example", ""); w.Code != http.StatusForbidden {
		t.Errorf("a foreign Origin: HTTP %d, want 403", w.Code)
	}
	if w := get(h, "rebind.evil.example:63991", "", ""); w.Code != http.StatusForbidden {
		t.Errorf("a rebinding Host: HTTP %d, want 403", w.Code)
	}
	if w := get(h, "127.0.0.1:63991", "", ""); w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("a plain client: HTTP %d, CORS %q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
	}
	if w := get(h, "localhost:63991", "http://localhost:5173", ""); w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("a local page: HTTP %d, CORS %q", w.Code, w.Header().Get("Access-Control-Allow-Origin"))
	}
}

// guarantee: GW5
func TestServer_TheKeyMustBeABearerTokenAndExact(t *testing.T) {
	h := guardedServer(t, "secret-key")
	for name, auth := range map[string]string{
		"none": "", "bare key": "secret-key", "wrong": "Bearer secret-kez", "prefix": "Bearer secret", "other scheme": "Basic secret-key",
	} {
		if w := get(h, "127.0.0.1:63991", "", auth); w.Code != http.StatusUnauthorized {
			t.Errorf("%s: HTTP %d, want 401", name, w.Code)
		}
	}
	for _, auth := range []string{"Bearer secret-key", "bearer secret-key"} {
		if w := get(h, "127.0.0.1:63991", "", auth); w.Code != http.StatusOK {
			t.Errorf("%q: HTTP %d, want 200", auth, w.Code)
		}
	}
}
