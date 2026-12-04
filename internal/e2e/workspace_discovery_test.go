//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDaemonWorkspacePlanDiscoveryDoesNotReadOutsideRoot(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	const secret = "external-discovery-marker"
	if err := os.WriteFile(filepath.Join(outside, "CLAUDE.md"), []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "CLAUDE.md"), filepath.Join(project, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, ".claude")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "PLAN.md"), []byte("# Local plan"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	var files []struct {
		Path    string `json:"path"`
		Summary string `json:"summary"`
	}
	code := d.do(http.MethodPost, "/api/plans/discovered/scan?projectPath="+url.QueryEscape(project), nil, &files)
	if code == http.StatusForbidden {
		return
	}
	if code != http.StatusOK {
		t.Fatalf("plan discovery: HTTP %d", code)
	}
	foundLocal := false
	for _, file := range files {
		if strings.Contains(file.Summary, secret) {
			t.Errorf("plan discovery read outside workspace: %q", file.Path)
		}
		if filepath.Base(file.Path) == "PLAN.md" {
			foundLocal = true
		}
	}
	if !foundLocal {
		t.Error("plan discovery omitted the local plan")
	}
}
