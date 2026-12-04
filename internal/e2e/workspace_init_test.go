//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestDaemonWorkspaceInitRejectsPolicySymlinkEscape(t *testing.T) {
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
	if code := d.do(http.MethodPost, "/api/brain/init", map[string]string{"projectPath": project}, nil); code != http.StatusForbidden {
		t.Errorf("initialization with escaped policy directory: HTTP %d, want 403", code)
	}
	if _, err := os.Stat(filepath.Join(outside, "policy.json")); !os.IsNotExist(err) {
		t.Fatalf("initialization wrote outside workspace: %v", err)
	}
}

func TestDaemonWorkspaceInitRejectsDocsOutsideWorkspace(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "instructions.md"), []byte("## External\nNot part of this workspace.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, "docs")); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{
		"NEXUS_WORKSPACE_ROOTS=" + root, "NEXUS_INGEST_ALLOWED_DIRS=" + outside,
	}})
	d.waitHealthy()
	if code := d.do(http.MethodPost, "/api/brain/init", map[string]string{"projectPath": project}, nil); code != http.StatusForbidden {
		t.Fatalf("initialization with escaped docs: HTTP %d, want 403", code)
	}
}

func TestDaemonWorkspaceOnboardingRejectsExternalPlanDirectory(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(project, ".claude")); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	if code := d.do(http.MethodGet, "/api/brain/onboarding?projectPath="+url.QueryEscape(project), nil, nil); code != http.StatusForbidden {
		t.Fatalf("onboarding with escaped plan directory: HTTP %d, want 403", code)
	}
}
