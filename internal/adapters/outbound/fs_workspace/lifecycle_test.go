package fs_workspace_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
)

func canonicalTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}
	return dir
}

func TestNewValidatesRoots(t *testing.T) {
	file := filepath.Join(canonicalTemp(t), "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, root := range map[string]string{"relative": "rel/path", "a file": file, "under a file": filepath.Join(file, "child")} {
		if _, err := fs_workspace.New([]string{root}); err == nil {
			t.Errorf("%s accepted as a root", name)
		}
	}
	if _, err := fs_workspace.New([]string{filepath.Join(canonicalTemp(t), "later")}); err != nil {
		t.Errorf("a missing root must be allowed: %v", err)
	}
}

func TestResolveFailures(t *testing.T) {
	root := canonicalTemp(t)
	w, _ := fs_workspace.New([]string{root})
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"empty": "", "missing": filepath.Join(root, "missing"), "a file": filepath.Join(root, "file")} {
		if _, err := w.Resolve("", path); err == nil {
			t.Errorf("%s resolved", name)
		}
	}
	restore := fs_workspace.SetAbsPath(func(string) (string, error) { return "", errors.New("no cwd") })
	defer restore()
	if _, err := w.Resolve("", "rel"); err == nil {
		t.Error("resolved without an absolute path")
	}
}

func TestOpenProject(t *testing.T) {
	root := canonicalTemp(t)
	project := filepath.Join(root, "p")
	if err := os.Mkdir(project, 0o750); err != nil {
		t.Fatal(err)
	}
	w, _ := fs_workspace.New([]string{root})
	opened, err := w.OpenProject(project)
	if err != nil {
		t.Fatal(err)
	}
	_ = opened.Close()
	if _, err := w.OpenProject(canonicalTemp(t)); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Errorf("outside project: %v", err)
	}
}

func TestListReportsMissingAndReplacedRoots(t *testing.T) {
	parent := canonicalTemp(t)
	missing := filepath.Join(parent, "missing")
	w, _ := fs_workspace.New([]string{missing})
	if l := w.List(); len(l) != 1 || l[0].Exists || l[0].Writable {
		t.Fatalf("missing root: %+v", l)
	}
	if err := os.Mkdir(missing, 0o750); err != nil {
		t.Fatal(err)
	}
	if l := w.List(); !l[0].Exists || !l[0].Writable {
		t.Fatalf("created root: %+v", l)
	}
}

func TestValidateChild(t *testing.T) {
	root := canonicalTemp(t)
	outside := canonicalTemp(t)
	project := filepath.Join(root, "p")
	if err := os.Mkdir(project, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, link := range map[string][2]string{"escape": {outside, "escape"}, "loop": {"loop", "loop"}} {
		if err := os.Symlink(link[0], filepath.Join(project, link[1])); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	w, _ := fs_workspace.New([]string{root})
	allowed := []string{"file", "new/dir/file.go"}
	denied := []string{"../x", "/abs", "escape/x", "loop", "file/child"}
	for _, c := range allowed {
		if err := w.ValidateChild(project, c); err != nil {
			t.Errorf("%q refused: %v", c, err)
		}
	}
	for _, c := range denied {
		if err := w.ValidateChild(project, c); err == nil {
			t.Errorf("%q accepted", c)
		}
	}
	if err := w.ValidateChild(outside, "x"); err == nil {
		t.Error("project outside the roots accepted")
	}
}

func TestProbeFailures(t *testing.T) {
	root := canonicalTemp(t)
	w, _ := fs_workspace.New([]string{root})
	id := w.List()[0].WorkspaceID
	nonce := strings.Repeat("n", 40)
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ok"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][3]string{
		"unknown workspace": {"nope", "ok", nonce},
		"short nonce":       {id, "ok", "short"},
		"escaping path":     {id, "../ok", nonce},
		"missing file":      {id, "gone", nonce},
		"directory":         {id, "dir", nonce},
		"wrong nonce":       {id, "ok", strings.Repeat("x", 40)},
	} {
		if err := w.Probe(args[0], args[1], args[2]); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if err := w.Probe(id, "ok", nonce); err != nil {
		t.Errorf("valid probe: %v", err)
	}
}

type failingFile struct{ writeErr, closeErr error }

func (f failingFile) Write(p []byte) (int, error) { return 0, f.writeErr }
func (f failingFile) Close() error                { return f.closeErr }

func TestProbeVerdict(t *testing.T) {
	boom := errors.New("boom")
	want := []byte("abc")
	cases := map[string]error{
		"write":    fs_workspace.VerifyProbe(boom, want, want, nil, nil),
		"read":     fs_workspace.VerifyProbe(nil, nil, want, boom, nil),
		"mismatch": fs_workspace.VerifyProbe(nil, []byte("xyz"), want, nil, nil),
		"remove":   fs_workspace.VerifyProbe(nil, want, want, nil, boom),
	}
	for name, err := range cases {
		if err == nil {
			t.Errorf("%s failure not reported", name)
		}
	}
	if err := fs_workspace.VerifyProbe(nil, want, want, nil, nil); err != nil {
		t.Errorf("healthy probe: %v", err)
	}
	if err := fs_workspace.WriteAll(failingFile{closeErr: boom}, want); !errors.Is(err, boom) {
		t.Errorf("close failure: %v", err)
	}
	if err := fs_workspace.WriteAll(failingFile{writeErr: boom}, want); !errors.Is(err, boom) {
		t.Errorf("write failure: %v", err)
	}
}

func TestResolveWithSeveralRootsAndAReplacedRoot(t *testing.T) {
	first, second := canonicalTemp(t), canonicalTemp(t)
	for _, d := range []string{first, second} {
		if err := os.Mkdir(filepath.Join(d, "p"), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	w, _ := fs_workspace.New([]string{first, second})
	ids := w.List()
	if got, err := w.Resolve(ids[1].WorkspaceID, "p"); err != nil || got != filepath.Join(second, "p") {
		t.Fatalf("second workspace: %q, %v", got, err)
	}
	parent := canonicalTemp(t)
	root := filepath.Join(parent, "ws")
	if err := os.MkdirAll(filepath.Join(root, "p"), 0o750); err != nil {
		t.Fatal(err)
	}
	replaceable, _ := fs_workspace.New([]string{root})
	if _, err := replaceable.Resolve("", filepath.Join(root, "p")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(root, filepath.Join(parent, "old")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "p"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := replaceable.Resolve("", filepath.Join(root, "p")); !errors.Is(err, domain.ErrPathNotAllowed) {
		t.Fatalf("replaced root: %v", err)
	}
}
