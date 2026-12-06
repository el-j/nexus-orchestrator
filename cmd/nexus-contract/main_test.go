package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// root is the repository root, two levels above this package.
func root(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func TestRun_CheckPassesOnTheCommittedContract(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"-check", "-root", root(t)}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "up to date") {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestRun_CheckFailsAndWriteFixes(t *testing.T) {
	tmp := t.TempDir()
	for _, rel := range []string{"app.go", "vscode-extension/package.json"} {
		b, err := os.ReadFile(filepath.Join(root(t), rel))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(tmp, rel)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tmp, rel), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"-check", "-root", tmp}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "make contract") {
		t.Fatalf("check on an empty tree: exit %d, %q", code, errb.String())
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"-root", tmp}, &out, &errb); code != 0 || !strings.Contains(out.String(), "wrote") {
		t.Fatalf("write: exit %d, %q %q", code, out.String(), errb.String())
	}
	if code := run([]string{"-check", "-root", tmp}, &out, &errb); code != 0 {
		t.Fatalf("check after write: exit %d", code)
	}
}

func TestRun_ReportsErrors(t *testing.T) {
	var out, errb bytes.Buffer
	empty := t.TempDir()
	if code := run([]string{"-root", empty}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "nexus-contract:") {
		t.Errorf("write with no inputs: exit %d, %q", code, errb.String())
	}
	errb.Reset()
	if code := run([]string{"-check", "-root", empty}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "nexus-contract:") {
		t.Errorf("check with no inputs: exit %d, %q", code, errb.String())
	}
	if code := run([]string{"-bogus"}, &out, &errb); code != 2 {
		t.Errorf("a bad flag exits 2, got %d", code)
	}
}
