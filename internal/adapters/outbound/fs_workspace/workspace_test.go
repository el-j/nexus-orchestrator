package fs_workspace_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

func TestWorkspaceResolutionAndStableIdentity(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	w, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	list := w.List()
	if len(list) != 1 || !list[0].Exists || !list[0].Writable || list[0].WorkspaceID == "" {
		t.Fatalf("unexpected workspace: %+v", list)
	}
	again, err := fs_workspace.New([]string{root})
	if err != nil || again.List()[0].WorkspaceID != list[0].WorkspaceID {
		t.Fatalf("workspace ID not stable: %v", err)
	}
	resolved, err := w.Resolve(list[0].WorkspaceID, "project")
	if err != nil {
		t.Fatal(err)
	}
	absolute, err := w.Resolve("", project)
	if err != nil || absolute != resolved {
		t.Fatalf("relative and absolute differ: %q, %q, %v", resolved, absolute, err)
	}
	for _, path := range []string{"../outside", "/absolute", "escape"} {
		if _, err := w.Resolve(list[0].WorkspaceID, path); err == nil {
			t.Errorf("workspace-relative escape accepted: %q", path)
		}
	}
	if _, err := w.Resolve("", outside); err == nil {
		t.Error("outside absolute project accepted")
	}
	if _, err := w.Resolve("unknown", "project"); err == nil {
		t.Error("unknown workspace ID accepted")
	}
}

func TestWorkspaceProbeClientNonce(t *testing.T) {
	root := t.TempDir()
	w, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	id := w.List()[0].WorkspaceID
	const nonce = "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(root, "client-nonce"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.Probe(id, "client-nonce", nonce); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if err := w.Probe(id, "client-nonce", strings.Repeat("x", len(nonce))); err == nil {
		t.Error("mismatched mount accepted")
	}
	if err := w.Probe(id, "../client-nonce", nonce); err == nil {
		t.Error("traversal accepted")
	}
	outside := filepath.Join(t.TempDir(), "nonce")
	if err := os.WriteFile(outside, []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	if err := w.Probe(id, "outside", nonce); err == nil {
		t.Error("symlink escape accepted")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("daemon left probe files: %v", entries)
	}
}

func TestMissingWorkspaceIsReported(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing")
	w, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}

	list := w.List()
	if len(list) != 1 || list[0].Exists || list[0].Writable {
		t.Fatalf("missing workspace reported as available: %+v", list)
	}
	if err := w.Probe(list[0].WorkspaceID, "nonce", "0123456789abcdef0123456789abcdef"); err == nil {
		t.Error("probe of missing workspace succeeded")
	}
}

func TestWorkspaceProbeRejectsReplacedRoot(t *testing.T) {
	parent := t.TempDir()
	path := filepath.Join(parent, "workspace")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	w, err := fs_workspace.New([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	id := w.List()[0].WorkspaceID
	if err := os.Rename(path, filepath.Join(parent, "old")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	const nonce = "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(path, "nonce"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.Probe(id, "nonce", nonce); err == nil {
		t.Fatal("probe accepted a replaced workspace root")
	}
}
