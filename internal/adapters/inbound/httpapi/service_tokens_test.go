package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequiredScope_ClassifiesEveryRouteByWhatItDoes(t *testing.T) {
	cases := []struct {
		method, path, want string
	}{
		{http.MethodGet, "/api/tasks", scopeRead},
		{http.MethodGet, "/api/tasks/all", scopeRead},
		{http.MethodGet, "/api/brain/search", scopeRead},
		{http.MethodHead, "/api/tasks", scopeRead},
		{http.MethodPost, "/api/tasks", scopeSubmit},
		{http.MethodPost, "/api/tasks/draft", scopeSubmit},
		{http.MethodPut, "/api/tasks/abc", scopeSubmit},
		{http.MethodPost, "/api/tasks/abc/cancel", scopeSubmit},
		{http.MethodPost, "/api/brain/ingest", scopeSubmit},
		{http.MethodGet, "/api/providers/config", scopeAdmin}, // configuration, even masked, is for operators
		{http.MethodGet, "/api/config", scopeAdmin},
		{http.MethodPut, "/api/config", scopeAdmin},
		{http.MethodPost, "/api/providers/config", scopeAdmin},
		{http.MethodPut, "/api/providers/config/x", scopeAdmin},
		{http.MethodPost, "/api/providers", scopeAdmin},
		{http.MethodPost, "/api/providers/promote/x", scopeAdmin},
		{http.MethodPost, "/api/providers/discovered/scan", scopeAdmin},
		{http.MethodPut, "/api/policy", scopeAdmin},
		{http.MethodDelete, "/api/tasks/abc", scopeAdmin},
		{http.MethodDelete, "/api/brain/knowledge/abc", scopeAdmin},
		{http.MethodPost, "/api/brain/knowledge/purge", scopeAdmin},
		{http.MethodPost, "/api/ai-sessions/x/terminate", scopeAdmin},
		{http.MethodDelete, "/api/ai-sessions", scopeAdmin},
		{http.MethodGet, "/v1/models", scopeRead},
		{http.MethodPost, "/v1/chat/completions", scopeSubmit},
	}
	for _, c := range cases {
		if got := requiredScope(c.method, c.path); got != c.want {
			t.Errorf("%s %s needs %q, classified %q", c.method, c.path, c.want, got)
		}
	}
}

func TestScopeAllows_AdminCoversSubmitCoversRead(t *testing.T) {
	for _, c := range []struct {
		have    []string
		need    string
		allowed bool
	}{
		{[]string{scopeRead}, scopeRead, true},
		{[]string{scopeRead}, scopeSubmit, false},
		{[]string{scopeRead}, scopeAdmin, false},
		{[]string{scopeSubmit}, scopeRead, true},
		{[]string{scopeSubmit}, scopeSubmit, true},
		{[]string{scopeSubmit}, scopeAdmin, false},
		{[]string{scopeAdmin}, scopeRead, true},
		{[]string{scopeAdmin}, scopeSubmit, true},
		{[]string{scopeAdmin}, scopeAdmin, true},
		{nil, scopeRead, false},
		{[]string{"bogus"}, scopeRead, false},
	} {
		if got := scopeAllows(c.have, c.need); got != c.allowed {
			t.Errorf("have %v need %s: %v, want %v", c.have, c.need, got, c.allowed)
		}
	}
}

func TestParseServiceTokens(t *testing.T) {
	got, err := parseServiceTokens(`[{"name":"va","token":"tok-va-123456","scopes":["read","submit"]},{"name":"ops","token":"tok-ops-123456","scopes":["admin"]}]`)
	if err != nil || len(got) != 2 || got[0].Name != "va" || got[1].Scopes[0] != scopeAdmin {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got, err := parseServiceTokens(""); err != nil || got != nil {
		t.Errorf("an empty value means none: %+v, %v", got, err)
	}
	for name, bad := range map[string]string{
		"not JSON":        `nope`,
		"short token":     `[{"name":"a","token":"short","scopes":["read"]}]`,
		"no name":         `[{"token":"tok-123456789","scopes":["read"]}]`,
		"no scopes":       `[{"name":"a","token":"tok-123456789","scopes":[]}]`,
		"unknown scope":   `[{"name":"a","token":"tok-123456789","scopes":["root"]}]`,
		"duplicate token": `[{"name":"a","token":"tok-123456789","scopes":["read"]},{"name":"b","token":"tok-123456789","scopes":["read"]}]`,
	} {
		if _, err := parseServiceTokens(bad); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
}

func scopedServer(t *testing.T, apiToken, services string) http.Handler {
	t.Helper()
	t.Setenv("NEXUS_API_TOKEN", apiToken)
	t.Setenv("NEXUS_SERVICE_TOKENS", services)
	s := &Server{}
	return s.tokenAuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
}

func callWith(h http.Handler, method, path, auth string) int {
	req := httptest.NewRequest(method, path, http.NoBody)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code
}

const twoTokens = `[{"name":"va","token":"tok-va-123456","scopes":["read","submit"]},{"name":"watch","token":"tok-watch-12345","scopes":["read"]}]`

func TestServiceTokens_AScopedTokenDoesWhatItsScopesSayAndNothingMore(t *testing.T) {
	h := scopedServer(t, "daemon-token-123", twoTokens)
	for _, c := range []struct {
		name, method, path, auth string
		want                     int
	}{
		{"the daemon token may do everything", http.MethodPut, "/api/config", "Bearer daemon-token-123", http.StatusNoContent},
		{"read reads", http.MethodGet, "/api/tasks", "Bearer tok-watch-12345", http.StatusNoContent},
		{"read cannot submit", http.MethodPost, "/api/tasks", "Bearer tok-watch-12345", http.StatusForbidden},
		{"submit submits", http.MethodPost, "/api/tasks", "Bearer tok-va-123456", http.StatusNoContent},
		{"submit also reads", http.MethodGet, "/api/tasks", "Bearer tok-va-123456", http.StatusNoContent},
		{"submit cannot administer providers", http.MethodPost, "/api/providers/config", "Bearer tok-va-123456", http.StatusForbidden},
		{"submit cannot read the configuration", http.MethodGet, "/api/providers/config", "Bearer tok-va-123456", http.StatusForbidden},
		{"submit cannot delete", http.MethodDelete, "/api/tasks/x", "Bearer tok-va-123456", http.StatusForbidden},
		{"an unknown token", http.MethodGet, "/api/tasks", "Bearer nope-nope-nope", http.StatusUnauthorized},
		{"no token", http.MethodGet, "/api/tasks", "", http.StatusUnauthorized},
		{"a bare token without the scheme", http.MethodGet, "/api/tasks", "tok-va-123456", http.StatusUnauthorized},
		{"health stays public", http.MethodGet, "/api/health", "", http.StatusNoContent},
	} {
		if got := callWith(h, c.method, c.path, c.auth); got != c.want {
			t.Errorf("%s: HTTP %d, want %d", c.name, got, c.want)
		}
	}
}

func TestServiceTokens_TheyAloneTurnAuthenticationOn(t *testing.T) {
	h := scopedServer(t, "", twoTokens)
	if got := callWith(h, http.MethodGet, "/api/tasks", ""); got != http.StatusUnauthorized {
		t.Errorf("without any credential: HTTP %d, want 401", got)
	}
	if got := callWith(h, http.MethodGet, "/api/tasks", "Bearer tok-watch-12345"); got != http.StatusNoContent {
		t.Errorf("with a service token: HTTP %d, want 204", got)
	}
}

func TestServiceTokens_AMalformedValueIsIgnoredAndDoesNotOpenTheDaemonToken(t *testing.T) {
	h := scopedServer(t, "daemon-token-123", `[{"name":"x","token":"short","scopes":["admin"]}]`)
	if got := callWith(h, http.MethodGet, "/api/tasks", "Bearer short"); got != http.StatusUnauthorized {
		t.Errorf("a refused token must not work: HTTP %d", got)
	}
	if got := callWith(h, http.MethodGet, "/api/tasks", "Bearer daemon-token-123"); got != http.StatusNoContent {
		t.Errorf("the daemon token still works: HTTP %d", got)
	}
	open := scopedServer(t, "", `nope`)
	if got := callWith(open, http.MethodGet, "/api/tasks", ""); got != http.StatusNoContent {
		t.Errorf("with nothing valid configured the loopback default stays: HTTP %d", got)
	}
}
