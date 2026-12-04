//go:build e2e

package e2e_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestDaemonWorkspaceDiscoveryProbeAndSubmission(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	var list []struct {
		WorkspaceID string `json:"workspaceId"`
		Exists      bool   `json:"exists"`
		Writable    bool   `json:"writable"`
	}
	if code := d.do(http.MethodGet, "/api/workspaces", nil, &list); code != http.StatusOK || len(list) != 1 || !list[0].Exists || !list[0].Writable {
		t.Fatalf("workspace discovery: HTTP %d %+v", code, list)
	}
	const nonce = "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(root, "client-nonce"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	probe := map[string]string{"workspaceId": list[0].WorkspaceID, "nonceFile": "client-nonce", "nonce": nonce}
	if code := d.do(http.MethodPost, "/api/workspaces/probe", probe, nil); code != http.StatusOK {
		t.Fatalf("probe: HTTP %d", code)
	}
	probe["nonce"] = "11111111111111111111111111111111"
	if code := d.do(http.MethodPost, "/api/workspaces/probe", probe, nil); code == http.StatusOK {
		t.Fatalf("mismatched probe accepted")
	}
	for _, path := range []string{outside, filepath.Join(root, "..", "escape")} {
		if code := d.do(http.MethodPost, "/api/tasks/draft", map[string]string{"projectPath": path, "instruction": "test"}, nil); code != http.StatusForbidden {
			t.Errorf("outside draft: HTTP %d", code)
		}
	}
	var result map[string]string
	if code := d.do(http.MethodPost, "/api/tasks/draft", map[string]string{"workspaceId": list[0].WorkspaceID, "projectPath": "project", "instruction": "test"}, &result); code != http.StatusCreated {
		t.Fatalf("workspace ID draft: HTTP %d", code)
	}
	var task struct {
		ProjectPath string `json:"projectPath"`
	}
	if code := d.do(http.MethodGet, "/api/tasks/"+result["id"], nil, &task); code != http.StatusOK {
		t.Fatalf("read workspace task: HTTP %d", code)
	}
	realProject, err := filepath.EvalSymlinks(project)
	if err != nil || task.ProjectPath != realProject {
		t.Fatalf("workspace project = %q, want %q (%v)", task.ProjectPath, realProject, err)
	}
	first := map[string]any{"workspaceId": list[0].WorkspaceID, "projectPath": "project", "instruction": "idempotent workspace task"}
	code, created, err := postTaskWithKey(d, first, "workspace-idempotency", true)
	if err != nil || code != http.StatusCreated {
		t.Fatalf("workspace idempotent submit: HTTP %d: %v", code, err)
	}
	second := map[string]any{"projectPath": project, "instruction": "idempotent workspace task"}
	code, replay, err := postTaskWithKey(d, second, "workspace-idempotency", true)
	if err != nil || code != http.StatusOK || taskIDFromJSON(created) != taskIDFromJSON(replay) {
		t.Fatalf("absolute path idempotent replay: HTTP %d, created=%v replay=%v err=%v", code, created, replay, err)
	}
}
