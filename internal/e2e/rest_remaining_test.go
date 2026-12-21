//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The REST operations no other e2e test reaches: the activity feed, session removal and purge, content
// ingest, the log buffer and the usage report, each against the real daemon.
func TestRealDaemonServesTheRemainingRESTOperations(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	var session struct {
		ID string `json:"id"`
	}
	d.do(http.MethodPost, "/api/ai-sessions", map[string]any{"agentName": "rest-agent", "source": "http", "projectPath": project}, &session)
	if session.ID == "" {
		t.Fatalf("no session\n%s", d.logs())
	}
	var feed []map[string]any
	if code := d.do(http.MethodGet, "/api/activities?limit=10", nil, &feed); code != http.StatusOK {
		t.Errorf("GET /api/activities: HTTP %d", code)
	}
	var timeline []map[string]any
	if code := d.do(http.MethodGet, "/api/activities/timeline", nil, &timeline); code != http.StatusOK || timeline == nil {
		t.Errorf("GET /api/activities/timeline answers a JSON array: HTTP %d %v", code, timeline)
	}

	if code := d.do(http.MethodDelete, "/api/ai-sessions/"+session.ID, nil, nil); code != http.StatusNoContent && code != http.StatusOK {
		t.Errorf("DELETE /api/ai-sessions/{id}: HTTP %d", code)
	}
	var purged struct {
		Deleted *int `json:"deleted"`
	}
	if code := d.do(http.MethodDelete, "/api/ai-sessions", nil, &purged); code != http.StatusOK || purged.Deleted == nil {
		t.Errorf("DELETE /api/ai-sessions: HTTP %d %+v", code, purged)
	}

	var ingested struct {
		IngestedSections int `json:"ingestedSections"`
	}
	body := map[string]any{"projectPath": project, "name": "upload.md", "content": "# Upload\n\nUploaded text about the scheduler.\n"}
	if code := d.do(http.MethodPost, "/api/brain/ingest-content", body, &ingested); code != http.StatusOK || ingested.IngestedSections < 1 {
		t.Errorf("POST /api/brain/ingest-content: HTTP %d %+v\n%s", code, ingested, d.logs())
	}

	if code, _, text := d.raw(http.MethodGet, "/api/logs"); code != http.StatusOK || !json.Valid([]byte(text)) {
		t.Errorf("GET /api/logs: HTTP %d %.80s", code, text)
	}
	report := map[string]any{"projectPath": project, "provider": "outside", "model": "m", "inputTokens": 10, "outputTokens": 5}
	var ok struct {
		OK bool `json:"ok"`
	}
	if code := d.do(http.MethodPost, "/api/usage", report, &ok); code != http.StatusCreated || !ok.OK {
		t.Errorf("POST /api/usage: HTTP %d %+v\n%s", code, ok, d.logs())
	}
}

// Every operation of the published contract is called in an e2e test: a request of that method to a path with
// that prefix. A new operation cannot ship without a black-box call.
func TestEveryRESTOperationIsCalledByAnE2ETest(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "contract", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("*_test.go")
	sources := map[string]string{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		sources[f] = string(b)
	}
	braces := regexp.MustCompile(`\{[^}]*\}`)
	for path, methods := range spec.Paths {
		prefix := braces.Split(path, 2)[0]
		for method := range methods {
			constant := "http.Method" + strings.ToUpper(method[:1]) + method[1:]
			called := false
			for _, src := range sources {
				if regexp.MustCompile(regexp.QuoteMeta(constant) + `[^\n]{0,80}"` + regexp.QuoteMeta(prefix)).MatchString(src) {
					called = true
					break
				}
			}
			if !called {
				t.Errorf("no e2e test calls %s %s", strings.ToUpper(method), path)
			}
		}
	}
}
