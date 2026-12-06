//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// guarantee: ID1
// Clients that see the same directory at different paths address one project: one names it by workspace ID
// and a relative path, another by the daemon-side path. What either stores, the other reads.
func TestIdentityTwoClientsWithDifferentMountPathsShareOneProject(t *testing.T) {
	root := t.TempDir()
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	project := filepath.Join(root, "agency", "site")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	var spaces []struct {
		WorkspaceID string `json:"workspaceId"`
	}
	if code := d.do(http.MethodGet, "/api/workspaces", nil, &spaces); code != http.StatusOK || len(spaces) != 1 {
		t.Fatalf("workspaces: HTTP %d %+v", code, spaces)
	}
	ws := spaces[0].WorkspaceID
	byID := "workspaceId=" + url.QueryEscape(ws) + "&projectPath=" + url.QueryEscape("agency/site")
	byPath := "projectPath=" + url.QueryEscape(project)

	// Client A (workspace ID and a relative path) stores a task and a knowledge entry.
	var draft struct {
		ID string `json:"id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks/draft", map[string]any{
		"workspaceId": ws, "projectPath": "agency/site", "instruction": "shared work", "targetFile": "a.go",
	}, &draft); code != http.StatusCreated {
		t.Fatalf("draft: HTTP %d\n%s", code, d.logs())
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{
		"workspaceId": ws, "projectPath": "agency/site", "kind": "learning", "topic": "from client A", "content": "stored by workspace id",
	}, nil); code != http.StatusCreated {
		t.Fatalf("knowledge by workspace ID: HTTP %d\n%s", code, d.logs())
	}

	// Client B (the daemon-side path) and client A both read the same project.
	for name, query := range map[string]string{"client B": byPath, "client A": byID} {
		var tasks []struct {
			ID          string `json:"id"`
			ProjectPath string `json:"projectPath"`
		}
		if code := d.do(http.MethodGet, "/api/tasks/all?"+query, nil, &tasks); code != http.StatusOK || len(tasks) != 1 || tasks[0].ID != draft.ID || tasks[0].ProjectPath != project {
			t.Errorf("%s tasks: HTTP %d %+v", name, code, tasks)
		}
		var entries []struct {
			Topic string `json:"topic"`
		}
		if code := d.do(http.MethodGet, "/api/brain/knowledge?kind=learning&"+query, nil, &entries); code != http.StatusOK || len(entries) != 1 || entries[0].Topic != "from client A" {
			t.Errorf("%s knowledge: HTTP %d %+v", name, code, entries)
		}
	}
}

// guarantee: ID2
// A path the daemon is not configured for is refused with 403 on every way of naming it: an unknown
// workspace ID, a relative path that leaves the workspace, an absolute path outside it.
func TestIdentityUnauthorisedPathsAreRefused(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "p"), 0o700); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	var spaces []struct {
		WorkspaceID string `json:"workspaceId"`
	}
	d.do(http.MethodGet, "/api/workspaces", nil, &spaces)
	ws := spaces[0].WorkspaceID
	q := url.QueryEscape
	for name, path := range map[string]string{
		"unknown workspace":  "/api/tasks/all?workspaceId=unknown&projectPath=p",
		"relative escape":    "/api/tasks/all?workspaceId=" + ws + "&projectPath=" + q("../"+filepath.Base(outside)),
		"absolute with id":   "/api/brain/status?workspaceId=" + ws + "&projectPath=" + q(outside),
		"absolute outside":   "/api/brain/status?projectPath=" + q(outside),
		"policy outside":     "/api/policy?projectPath=" + q(outside),
		"relative, no id":    "/api/tasks/all?projectPath=p",
		"sessions outside":   "/api/ai-sessions?projectPath=" + q(outside),
		"knowledge outside":  "/api/brain/knowledge?projectPath=" + q(outside),
		"onboarding outside": "/api/brain/onboarding?projectPath=" + q(outside),
	} {
		if code := d.do(http.MethodGet, path, nil, nil); code != http.StatusForbidden {
			t.Errorf("%s: HTTP %d, want 403", name, code)
		}
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{
		"workspaceId": ws, "projectPath": "../" + filepath.Base(outside), "kind": "learning", "topic": "t", "content": "c",
	}, nil); code != http.StatusForbidden {
		t.Errorf("knowledge written outside: HTTP %d, want 403", code)
	}
}
