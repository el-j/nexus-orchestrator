//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// guarantee: S1
// Two projects whose knowledge uses the same words never see each other's content through any read: search,
// context, focused context, file map, list, export and status. Deleting one project's knowledge leaves the
// other whole, and leaves nothing of the first findable.
func TestIsolationSimilarProjectsNeverSeeEachOthersKnowledge(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	alpha, beta := t.TempDir(), t.TempDir()

	store := func(project, kind, topic, content string) {
		t.Helper()
		if code := d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{"projectPath": project, "kind": kind, "topic": topic, "content": content}, nil); code != http.StatusCreated {
			t.Fatalf("store %s: HTTP %d", topic, code)
		}
	}
	// The same topics and near-identical wording; only the marker words differ.
	store(alpha, "architecture", "Authentication flow", "The authentication flow uses sessions. ALPHASECRET marks this project.")
	store(alpha, "learning", "Retry policy", "Retries use exponential backoff. ALPHASECRET again.")
	store(alpha, "file_map", "Layout", "internal/auth/alpha_handler.go\ninternal/billing/alpha_invoice.go")
	store(beta, "architecture", "Authentication flow", "The authentication flow uses tokens. BETASECRET marks this project.")
	store(beta, "learning", "Retry policy", "Retries use linear backoff. BETASECRET again.")
	store(beta, "file_map", "Layout", "internal/auth/beta_handler.go\ninternal/billing/beta_invoice.go")

	q := url.QueryEscape
	type view struct{ name, path string }
	reads := func(project string) []view {
		return []view{
			{"search", "/api/brain/search?projectPath=" + q(project) + "&q=" + q("authentication flow retry backoff")},
			{"list", "/api/brain/knowledge?projectPath=" + q(project)},
			{"export", "/api/brain/export?projectPath=" + q(project)},
			{"file-map", "/api/brain/file-map?projectPath=" + q(project)},
			{"onboarding", "/api/brain/onboarding?projectPath=" + q(project)},
			{"status", "/api/brain/status?projectPath=" + q(project)},
		}
	}
	body := func(path string) string {
		var raw rawJSON
		if code := d.do(http.MethodGet, path, nil, &raw); code != http.StatusOK {
			t.Fatalf("GET %s: HTTP %d\n%s", path, code, d.logs())
		}
		return string(raw)
	}
	posts := func(project string) map[string]map[string]any {
		return map[string]map[string]any{
			"context":         {"projectPath": project, "maxTokens": 2000},
			"focused-context": {"projectPath": project, "question": "how does authentication flow and retry backoff work", "maxTokens": 2000},
		}
	}
	check := func(project, foreign string) {
		t.Helper()
		for _, v := range reads(project) {
			if got := body(v.path); strings.Contains(got, foreign) || strings.Contains(strings.ToLower(got), strings.ToLower(foreign)) {
				t.Errorf("%s of %s leaks %s: %.200s", v.name, project, foreign, got)
			}
		}
		for name, req := range posts(project) {
			var raw rawJSON
			if code := d.do(http.MethodPost, "/api/brain/"+name, req, &raw); code != http.StatusOK {
				t.Fatalf("POST %s: HTTP %d", name, code)
			}
			if strings.Contains(strings.ToLower(string(raw)), strings.ToLower(foreign)) {
				t.Errorf("%s of %s leaks %s: %.200s", name, project, foreign, raw)
			}
		}
	}
	check(alpha, "BETASECRET")
	check(beta, "ALPHASECRET")
	check(alpha, "beta_handler")
	check(beta, "alpha_handler")

	// The projects still see their own.
	if got := body("/api/brain/search?projectPath=" + q(alpha) + "&q=ALPHASECRET"); !strings.Contains(got, "ALPHASECRET") {
		t.Errorf("alpha cannot find its own knowledge: %.200s", got)
	}

	// Deleting alpha's knowledge removes it from every read and leaves beta whole.
	if code := d.do(http.MethodPost, "/api/brain/knowledge/purge", map[string]any{"projectPath": alpha, "all": true}, nil); code != http.StatusOK {
		t.Fatalf("purge: HTTP %d", code)
	}
	for _, v := range reads(alpha) {
		if got := body(v.path); strings.Contains(got, "ALPHASECRET") || strings.Contains(got, "alpha_handler") {
			t.Errorf("%s still holds deleted knowledge: %.200s", v.name, got)
		}
	}
	if got := body("/api/brain/search?projectPath=" + q(beta) + "&q=BETASECRET"); !strings.Contains(got, "BETASECRET") {
		t.Errorf("beta lost its knowledge when alpha's was deleted: %.200s", got)
	}
	var export struct{ Count int }
	d.do(http.MethodGet, "/api/brain/export?projectPath="+q(beta), nil, &export)
	if export.Count != 3 {
		t.Errorf("beta has %d entries, want 3", export.Count)
	}
}

// guarantee: S2
// Tasks, sessions and usage are per project: a project's reads never list another project's tasks.
func TestIsolationTasksAreNeverListedUnderAnotherProject(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	alpha, beta := t.TempDir(), t.TempDir()
	var a, b struct {
		ID string `json:"id"`
	}
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": alpha, "instruction": "shared wording ALPHATASK"}, &a)
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": beta, "instruction": "shared wording BETATASK"}, &b)
	q := url.QueryEscape
	for project, foreign := range map[string]string{alpha: "BETATASK", beta: "ALPHATASK"} {
		for _, path := range []string{
			"/api/tasks/all?projectPath=" + q(project),
			"/api/tasks?projectPath=" + q(project),
			"/api/tasks/backlog?project=" + q(project),
		} {
			var raw rawJSON
			if code := d.do(http.MethodGet, path, nil, &raw); code != http.StatusOK {
				t.Fatalf("GET %s: HTTP %d", path, code)
			}
			if strings.Contains(string(raw), foreign) {
				t.Errorf("%s lists another project's task: %.200s", path, raw)
			}
		}
	}
}

// rawJSON keeps a response body as text so a test can look for a foreign marker anywhere in it.
type rawJSON []byte

// UnmarshalJSON stores the body as it came.
func (r *rawJSON) UnmarshalJSON(b []byte) error { *r = append((*r)[:0], b...); return nil }
