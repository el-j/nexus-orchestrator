package fs_writer_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
)

// confinedProject returns a writer limited to a temp root and a project directory inside it.
func confinedProject(t *testing.T) (*fs_writer.Writer, string) {
	t.Helper()
	root := t.TempDir()
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	project := filepath.Join(root, "p")
	if err := os.Mkdir(project, 0o750); err != nil {
		t.Fatal(err)
	}
	w, err := fs_writer.NewWithRoots([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	return w, project
}

func TestConfinedListDir(t *testing.T) {
	w, project := confinedProject(t)
	for _, d := range []string{"src", "node_modules"} {
		if err := os.Mkdir(filepath.Join(project, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "a.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := w.ListDir(project, " ")
	if err != nil || strings.Join(got, ",") != "a.txt,src/" {
		t.Fatalf("list = %v, %v", got, err)
	}
	if _, err := w.ListDir(project, "../.."); err == nil {
		t.Error("escaping directory listed")
	}
	if _, err := w.ListDir(project, "missing"); err == nil {
		t.Error("missing directory listed")
	}
	if _, err := w.ListDir(project, "a.txt"); err == nil {
		t.Error("a file was listed as a directory")
	}
}

func TestConfinedSearch(t *testing.T) {
	w, project := confinedProject(t)
	for _, d := range []string{"node_modules", "src"} {
		if err := os.Mkdir(filepath.Join(project, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{"node_modules/needle.js": "needle", "src/main.go": "line\nthe NEEDLE here\n", "needle.txt": "none"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	big := strings.Repeat("a", 512<<10+1) + "needle"
	if err := os.WriteFile(filepath.Join(project, "big.txt"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("needle.txt", filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	got, err := w.SearchFiles(project, " Needle ")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(got, "|")
	if !strings.Contains(joined, "needle.txt") || !strings.Contains(joined, "src/main.go:2: the NEEDLE here") {
		t.Fatalf("matches = %v", got)
	}
	if strings.Contains(joined, "node_modules") || strings.Contains(joined, "big.txt:") {
		t.Fatalf("skipped content was searched: %v", got)
	}
	if _, err := w.SearchFiles(project, "  "); err == nil {
		t.Error("blank query accepted")
	}
}

func TestConfinedSearchCapsMatches(t *testing.T) {
	w, project := confinedProject(t)
	var sb strings.Builder
	for i := 0; i < 80; i++ {
		sb.WriteString("hit\n")
	}
	if err := os.WriteFile(filepath.Join(project, "many.txt"), []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := w.SearchFiles(project, "hit")
	if err != nil || len(got) != 50 {
		t.Fatalf("matches = %d, %v", len(got), err)
	}
}

func TestConfinedReadAndWriteFailures(t *testing.T) {
	w, project := confinedProject(t)
	if _, err := w.ReadContextFiles(project, []string{"missing.go"}); err == nil {
		t.Error("missing context file read")
	}
	if err := os.WriteFile(filepath.Join(project, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCodeToFile(project, "f/child", "x"); err == nil {
		t.Error("directory created under a file")
	}
	if err := os.Mkdir(filepath.Join(project, "d"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCodeToFile(project, "d", "x"); err == nil {
		t.Error("file written over a directory")
	}
}

func TestConfinedRootLifecycle(t *testing.T) {
	root := filepath.Join(t.TempDir(), "later")
	w, err := fs_writer.NewWithRoots([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteCodeToFile(root, "a.txt", "x"); err != nil {
		t.Fatalf("root created after the writer: %v", err)
	}
	if err := w.WriteCodeToFile(filepath.Join(root, "a.txt"), "b", "x"); err == nil {
		t.Error("a file was used as the project directory")
	}
	restore := fs_writer.SetOpenRoot(func(string) (*os.Root, error) { return nil, errors.New("denied") })
	defer restore()
	if err := w.WriteCodeToFile(root, "c.txt", "x"); err == nil {
		t.Error("an unopenable root was accepted")
	}
}

func TestConfinedRelativeAbsoluteFailures(t *testing.T) {
	w, project := confinedProject(t)
	restore := fs_writer.SetAbsPath(func(string) (string, error) { return "", errors.New("no cwd") })
	defer restore()
	if err := w.WriteCodeToFile(project, "a", "x"); err == nil {
		t.Error("write succeeded without an absolute path")
	}
	if _, err := fs_writer.NewWithRoots([]string{"x"}); err == nil {
		t.Error("root accepted without an absolute path")
	}
}

func TestSearchSkipsUnreadableDirectories(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read every directory")
	}
	w, project := confinedProject(t)
	locked := filepath.Join(project, "locked")
	if err := os.Mkdir(locked, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "ok.txt"), []byte("needle"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(locked, 0o750) }()
	got, err := w.SearchFiles(project, "needle")
	if err != nil || len(got) != 1 {
		t.Fatalf("matches = %v, %v", got, err)
	}
}

func TestNewWithRootsValidation(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := fs_writer.NewWithRoots([]string{file}); err == nil {
		t.Error("a file was accepted as a workspace root")
	}
	if _, err := fs_writer.NewWithRoots([]string{filepath.Join(t.TempDir(), "later")}); err != nil {
		t.Errorf("a root that does not exist yet: %v", err)
	}
	loop := filepath.Join(t.TempDir(), "loop")
	if err := os.Symlink(loop, loop); err == nil {
		if _, err := fs_writer.NewWithRoots([]string{loop}); err == nil {
			t.Error("a symlink loop was accepted as a root")
		}
	}
}

func TestConfinedProjectErrors(t *testing.T) {
	w, project := confinedProject(t)
	if err := w.WriteCodeToFile(filepath.Join(project, "missing"), "a", "x"); err == nil {
		t.Error("missing project accepted")
	}
}

func TestConfinedSearchCapsPathMatches(t *testing.T) {
	w, project := confinedProject(t)
	for i := 0; i < 60; i++ {
		if err := os.WriteFile(filepath.Join(project, fmt.Sprintf("hit%02d.txt", i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := w.SearchFiles(project, "hit")
	if err != nil || len(got) != 50 {
		t.Fatalf("matches = %d, %v", len(got), err)
	}
}
