//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// guarantee: VA1
// The reference workflow of the agency transition, as Virtual Agency runs it against a daemon with scoped
// service tokens: an exact artifact handoff (context in with a manifest, captured output back), optional
// retrieval from the project brain, and a provider migration done by an operator token while the agency's
// own token cannot do it.
func TestAgencyWorkflowHandoffRetrievalAndProviderMigration(t *testing.T) {
	const tokens = `[{"name":"agency","token":"tok-agency-1234567","scopes":["submit"]},{"name":"operator","token":"tok-operator-12345","scopes":["admin"]}]`
	old := newFakeOllama(t)
	old.reply = func(string) string { return "ANSWER FROM THE OLD PROVIDER" }
	migrated := newAnsweringOpenAI(t, "ANSWER FROM THE MIGRATED PROVIDER")
	d := startDaemon(t, old, daemonOpts{env: []string{"NEXUS_SERVICE_TOKENS=" + tokens}})
	d.waitHealthy()
	d.bearer = "tok-agency-1234567" // polling the agency's tasks is a read
	agency := map[string]string{"Authorization": "Bearer tok-agency-1234567"}
	operator := map[string]string{"Authorization": "Bearer tok-operator-12345"}
	project := t.TempDir()
	spec := "the brief the agency hands over\nsecond line\n"
	mustWrite(t, filepath.Join(project, "docs", "brief.md"), spec)

	// 1. Exact handoff in: the context goes in by path, the manifest says exactly what was read.
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.doWithHeader(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "instruction": "answer from the brief", "contextFiles": []string{"docs/brief.md"}, "captureOutput": true,
	}, agency, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}
	task := d.waitStatus(created.TaskID, "COMPLETED")
	if m := manifestFromLogs(t, task.Logs); len(m) != 1 || m[0].SHA256 != sha(spec) || m[0].Bytes != len(spec) {
		t.Errorf("manifest = %+v", m)
	}
	// ... and exact handoff out: the captured output is exactly the answer.
	var out struct {
		Content string `json:"content"`
	}
	if code := d.doWithHeader(http.MethodGet, "/api/tasks/"+created.TaskID+"/output", nil, agency, &out); code != http.StatusOK || !strings.Contains(out.Content, "ANSWER FROM THE OLD PROVIDER") {
		t.Errorf("output: HTTP %d %q", code, out.Content)
	}

	// 2. Optional retrieval: the agency stores a decision and finds it again; nothing else depends on it.
	if code := d.doWithHeader(http.MethodPost, "/api/brain/knowledge", map[string]any{"projectPath": project, "kind": "learning", "topic": "tone", "content": "RETRIEVALMARKER use plain language"}, agency, nil); code != http.StatusCreated {
		t.Fatalf("ingest: HTTP %d", code)
	}
	var found rawJSON
	d.doWithHeader(http.MethodGet, "/api/brain/search?projectPath="+project+"&q=RETRIEVALMARKER", nil, agency, &found)
	if !strings.Contains(string(found), "RETRIEVALMARKER") {
		t.Errorf("retrieval: %.200s", found)
	}

	// 3. Provider migration: only the operator can add the new provider; then the agency's work moves to it.
	cfg := map[string]any{"name": "migrated", "kind": "openaicompat", "baseUrl": migrated.URL + "/v1", "model": "migrated-model", "enabled": true}
	if code := d.doWithHeader(http.MethodPost, "/api/providers/config", cfg, agency, nil); code != http.StatusForbidden {
		t.Errorf("the agency token must not administer providers: HTTP %d", code)
	}
	if code := d.doWithHeader(http.MethodPost, "/api/providers/config", cfg, operator, nil); code != http.StatusCreated {
		t.Fatalf("operator adds the provider: HTTP %d\n%s", code, d.logs())
	}
	var moved struct {
		TaskID string `json:"task_id"`
	}
	if code := d.doWithHeader(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "instruction": "answer again", "providerName": "migrated", "captureOutput": true,
	}, agency, &moved); code != http.StatusCreated {
		t.Fatalf("submit to the migrated provider: HTTP %d", code)
	}
	d.waitStatus(moved.TaskID, "COMPLETED")
	var after struct {
		Content string `json:"content"`
	}
	if code := d.doWithHeader(http.MethodGet, "/api/tasks/"+moved.TaskID+"/output", nil, agency, &after); code != http.StatusOK || !strings.Contains(after.Content, "MIGRATED PROVIDER") {
		t.Errorf("the migrated provider must answer: HTTP %d %q", code, after.Content)
	}
}

// newAnsweringOpenAI is an OpenAI-compatible server whose every chat answer is the given text.
func newAnsweringOpenAI(t *testing.T, answer string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"data":[{"id":"migrated-model"}]}`) })
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", answer)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":3}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}
