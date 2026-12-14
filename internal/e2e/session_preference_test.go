//go:build e2e

package e2e_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

// The operator chooses the provider per agent session: the choice survives a restart, tasks of the session
// that name no provider inherit it, a provider named by the task wins, and a provider that is not
// registered is refused.
func TestDaemonRunsTasksOfASessionOnItsPreferredProvider(t *testing.T) {
	home, db := t.TempDir(), filepath.Join(t.TempDir(), "keep.db")
	llm := newFakeOllama(t)
	d := startDaemon(t, llm, daemonOpts{db: db, home: home})
	d.waitHealthy()

	var providers []struct {
		Name string `json:"name"`
	}
	if code := d.do(http.MethodGet, "/api/providers", nil, &providers); code != http.StatusOK || len(providers) == 0 {
		t.Fatalf("providers: HTTP %d %+v\n%s", code, providers, d.logs())
	}
	provider := providers[0].Name

	var session struct {
		ID                string `json:"id"`
		PreferredProvider string `json:"preferredProvider"`
	}
	if code := d.do(http.MethodPost, "/api/ai-sessions", map[string]any{"agentName": "e2e-agent", "source": "http", "externalId": "e2e-pref"}, &session); code != http.StatusCreated {
		t.Fatalf("register: HTTP %d\n%s", code, d.logs())
	}

	if code := d.do(http.MethodPatch, "/api/ai-sessions/"+session.ID, map[string]string{"preferredProvider": "NoSuchProvider"}, nil); code != http.StatusBadRequest {
		t.Errorf("an unregistered provider: HTTP %d, want 400", code)
	}
	if code := d.do(http.MethodPatch, "/api/ai-sessions/missing", map[string]string{"preferredProvider": provider}, nil); code != http.StatusNotFound {
		t.Errorf("an unknown session: HTTP %d, want 404", code)
	}
	if code := d.do(http.MethodPatch, "/api/ai-sessions/"+session.ID, map[string]string{"preferredProvider": provider, "preferredModel": "fake-coder"}, &session); code != http.StatusOK || session.PreferredProvider != provider {
		t.Fatalf("set: HTTP %d %+v\n%s", code, session, d.logs())
	}

	draft := func(d *daemon, extra map[string]any) string {
		t.Helper()
		body := map[string]any{"projectPath": t.TempDir(), "instruction": "x", "aiSessionId": session.ID}
		for k, v := range extra {
			body[k] = v
		}
		var made map[string]string
		if code := d.do(http.MethodPost, "/api/tasks/draft", body, &made); code != http.StatusCreated {
			t.Fatalf("draft: HTTP %d\n%s", code, d.logs())
		}
		if made["id"] != "" {
			return made["id"]
		}
		return made["task_id"]
	}
	providerOf := func(d *daemon, id string) (string, string) {
		t.Helper()
		var got struct {
			ProviderName string `json:"providerName"`
			ModelID      string `json:"modelId"`
		}
		if code := d.do(http.MethodGet, "/api/tasks/"+id, nil, &got); code != http.StatusOK {
			t.Fatalf("get task: HTTP %d", code)
		}
		return got.ProviderName, got.ModelID
	}

	if p, m := providerOf(d, draft(d, nil)); p != provider || m != "fake-coder" {
		t.Errorf("a task of the session ran on %q/%q, want %q/fake-coder", p, m, provider)
	}
	if p, _ := providerOf(d, draft(d, map[string]any{"providerName": "Explicit"})); p != "Explicit" {
		t.Errorf("an explicit provider was overridden: %q", p)
	}

	if err := d.stop(); err != nil {
		t.Fatalf("stop: %v\n%s", err, d.logs())
	}
	second := startDaemon(t, llm, daemonOpts{db: db, home: home})
	second.waitHealthy()
	if p, _ := providerOf(second, draft(second, nil)); p != provider {
		t.Errorf("the preference did not survive a restart: %q", p)
	}

	// The MCP tool and the command line set and show the same choice.
	if got := second.mustTool("set_ai_session_preference", map[string]any{"session_id": session.ID, "provider": provider, "model": "fake-coder"}); got["preferredModel"] != "fake-coder" {
		t.Errorf("set_ai_session_preference = %v", got)
	}
	if out := runCLI(t, "nexus-cli", second.http, "sessions", "list"); !strings.Contains(out, provider+" / fake-coder") {
		t.Errorf("nexus-cli sessions list does not show the choice:\n%s", out)
	}
	runCLI(t, "nexus-cli", second.http, "sessions", "set", session.ID, "--clear")

	var cleared struct {
		PreferredProvider string `json:"preferredProvider"`
	}
	if code := second.do(http.MethodPatch, "/api/ai-sessions/"+session.ID, map[string]string{}, &cleared); code != http.StatusOK || cleared.PreferredProvider != "" {
		t.Errorf("clear: HTTP %d %+v", code, cleared)
	}
}
