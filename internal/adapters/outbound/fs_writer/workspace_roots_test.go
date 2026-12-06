package fs_writer_test

import (
	"os"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
)

func TestWorkspaceRootsWriter(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "context"), []byte("inside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "context"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "context"), filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	w, err := fs_writer.NewWithRoots([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCodeToFile(project, "new/file", "ok"); err != nil {
		t.Fatalf("inside root: %v", err)
	}
	if _, err := w.ReadContextFiles(project, []string{"context"}); err != nil {
		t.Fatalf("inside context: %v", err)
	}
	for _, path := range []string{outside, filepath.Join(root, "escape")} {
		if err := w.WriteCodeToFile(path, "bad", "bad"); err == nil {
			t.Errorf("write outside root %q succeeded", path)
		}
		if _, err := w.ReadContextFiles(path, []string{"context"}); err == nil {
			t.Errorf("read outside root %q succeeded", path)
		}
		if _, err := w.ReadContextFiles(path, nil); err == nil {
			t.Errorf("empty context outside root %q succeeded", path)
		}
		if _, err := w.ListDir(path, "."); err == nil {
			t.Errorf("list outside root %q succeeded", path)
		}
		if _, err := w.SearchFiles(path, "context"); err == nil {
			t.Errorf("search outside root %q succeeded", path)
		}
	}
	for _, path := range []string{"../bad", filepath.Join(outside, "bad")} {
		if err := w.WriteCodeToFile(project, path, "bad"); err == nil {
			t.Errorf("write target %q succeeded", path)
		}
		if _, err := w.ReadContextFiles(project, []string{path}); err == nil {
			t.Errorf("read target %q succeeded", path)
		}
	}
	if _, err := w.ReadContextFiles(project, []string{"link"}); err == nil {
		t.Error("context symlink escape succeeded")
	}
	if err := w.WriteCodeToFile(project, "link", "bad"); err == nil {
		t.Error("target symlink escape succeeded")
	}
}

func TestWorkspaceRootsUnsetWriterCompatibility(t *testing.T) {
	if err := fs_writer.New().WriteCodeToFile(t.TempDir(), "file", "ok"); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceRootsWriterRejectsInvalidRoots(t *testing.T) {
	_, err := fs_writer.NewWithRoots([]string{""})
	if err == nil {
		t.Fatal("empty root accepted")
	}
}

func TestWorkspaceRootsWriterRejectsReplacedRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "workspace")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	w, err := fs_writer.NewWithRoots([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, filepath.Join(parent, "original")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCodeToFile(root, "escaped", "must not write"); err == nil {
		t.Fatal("writer accepted replacement workspace")
	}
	if _, err := w.ListDir(root, "."); err == nil {
		t.Error("listing accepted replacement workspace")
	}
	if _, err := w.SearchFiles(root, "secret"); err == nil {
		t.Error("search accepted replacement workspace")
	}
	if _, err := os.Stat(filepath.Join(root, "escaped")); !os.IsNotExist(err) {
		t.Fatalf("replacement workspace was modified: %v", err)
	}
}
