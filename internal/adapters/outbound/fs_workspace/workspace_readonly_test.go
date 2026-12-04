package fs_workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

func TestWorkspaceProbeReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses Unix directory write permissions")
	}
	root := t.TempDir()
	const nonce = "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(root, "nonce"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	w, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o700) })
	info := w.List()[0]
	if info.Writable {
		t.Error("read-only workspace reported writable")
	}
	if err := w.Probe(info.WorkspaceID, "nonce", nonce); err == nil {
		t.Error("probe accepted a read-only workspace")
	}
}
