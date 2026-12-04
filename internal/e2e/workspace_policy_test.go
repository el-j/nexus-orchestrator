//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestDaemonWorkspacePolicyRejectsSymlinkEscape(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, ".nexus")); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	if code := d.do(http.MethodPut, "/api/policy?projectPath="+url.QueryEscape(project), map[string]any{"version": 1}, nil); code != http.StatusForbidden {
		t.Errorf("policy write with escaped directory: HTTP %d, want 403", code)
	}
	if code := d.do(http.MethodGet, "/api/brain/onboarding?projectPath="+url.QueryEscape(project), nil, nil); code != http.StatusForbidden {
		t.Errorf("onboarding with escaped policy directory: HTTP %d, want 403", code)
	}
	if _, err := os.Stat(filepath.Join(outside, "policy.json")); !os.IsNotExist(err) {
		t.Fatalf("policy write escaped workspace: %v", err)
	}
}
