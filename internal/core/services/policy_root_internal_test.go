package services

import (
	"os"
	"path/filepath"
	"testing"
)

func openTestRoot(t *testing.T, files map[string]string) (*os.Root, string) {
	t.Helper()
	dir := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root, dir
}

func TestEnsureProjectPolicyRoot(t *testing.T) {
	t.Run("creates a default policy once", func(t *testing.T) {
		root, dir := openTestRoot(t, map[string]string{"go.mod": "module x\n"})
		if created, err := ensureProjectPolicyRoot(root); err != nil || !created {
			t.Fatalf("first call: created=%t err=%v", created, err)
		}
		if _, err := os.Stat(filepath.Join(dir, ".nexus", "policy.json")); err != nil {
			t.Fatal(err)
		}
		if created, err := ensureProjectPolicyRoot(root); err != nil || created {
			t.Fatalf("second call: created=%t err=%v", created, err)
		}
	})
	t.Run("a file where the policy directory belongs", func(t *testing.T) {
		root, _ := openTestRoot(t, map[string]string{".nexus": "file"})
		if created, err := ensureProjectPolicyRoot(root); err == nil || created {
			t.Fatalf("created=%t err=%v", created, err)
		}
	})
	t.Run("the policy directory cannot be written", func(t *testing.T) {
		root, dir := openTestRoot(t, map[string]string{".nexus/other": "x"})
		if os.Geteuid() == 0 {
			t.Skip("root can write anywhere")
		}
		if err := os.Chmod(filepath.Join(dir, ".nexus"), 0o500); err != nil {
			t.Skip(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, ".nexus"), 0o700) })
		if created, err := ensureProjectPolicyRoot(root); err == nil || created {
			t.Fatalf("created=%t err=%v", created, err)
		}
	})
}
