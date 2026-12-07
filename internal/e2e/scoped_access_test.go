//go:build e2e

package e2e_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// guarantee: SC1
// With NEXUS_SERVICE_TOKENS the daemon enforces what each consumer's scopes allow, over real HTTP: a read
// token reads and cannot write, a submit token submits and cannot administer, an admin token administers,
// and an unknown or missing token is refused. Capabilities report that authentication is on.
func TestScopedServiceTokensAreEnforcedByTheDaemon(t *testing.T) {
	const tokens = `[{"name":"watch","token":"tok-watch-123456","scopes":["read"]},` +
		`{"name":"va","token":"tok-va-1234567","scopes":["submit"]},` +
		`{"name":"ops","token":"tok-ops-1234567","scopes":["admin"]}]`
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_SERVICE_TOKENS=" + tokens}})
	d.waitHealthy()
	call := func(method, path, token, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, d.http+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	draft := `{"projectPath":"` + t.TempDir() + `","instruction":"scoped"}`
	cfg := `{"name":"Gw","kind":"openaicompat","baseUrl":"http://127.0.0.1:1/v1","apiKey":"sk-live-EEEE5555secret","enabled":true}`

	for _, c := range []struct {
		name, method, path, token, body string
		want                            int
	}{
		{"read reads the queue", http.MethodGet, "/api/tasks", "tok-watch-123456", "", http.StatusOK},
		{"read cannot create a draft", http.MethodPost, "/api/tasks/draft", "tok-watch-123456", draft, http.StatusForbidden},
		{"submit creates a draft", http.MethodPost, "/api/tasks/draft", "tok-va-1234567", draft, http.StatusCreated},
		{"submit cannot add a provider", http.MethodPost, "/api/providers/config", "tok-va-1234567", cfg, http.StatusForbidden},
		{"submit cannot read provider configs", http.MethodGet, "/api/providers/config", "tok-va-1234567", "", http.StatusForbidden},
		{"admin adds a provider", http.MethodPost, "/api/providers/config", "tok-ops-1234567", cfg, http.StatusCreated},
		{"admin reads the configs", http.MethodGet, "/api/providers/config", "tok-ops-1234567", "", http.StatusOK},
		{"an unknown token", http.MethodGet, "/api/tasks", "tok-nobody-12345", "", http.StatusUnauthorized},
		{"no token", http.MethodGet, "/api/tasks", "", "", http.StatusUnauthorized},
	} {
		if got, body := call(c.method, c.path, c.token, c.body); got != c.want {
			t.Errorf("%s: HTTP %d, want %d (%s)", c.name, got, c.want, body)
		}
	}
	code, body := call(http.MethodPost, "/api/tasks/draft", "tok-watch-123456", draft)
	if code != http.StatusForbidden || !strings.Contains(body, "insufficient_scope") || !strings.Contains(body, `"required":"submit"`) {
		t.Errorf("a refusal names what was missing: HTTP %d %s", code, body)
	}
	var caps struct {
		Auth struct{ Active string } `json:"auth"`
	}
	if code := d.do(http.MethodGet, "/api/capabilities", nil, &caps); code != http.StatusOK || caps.Auth.Active != "bearer" {
		t.Errorf("capabilities: HTTP %d, auth %q", code, caps.Auth.Active)
	}
}
