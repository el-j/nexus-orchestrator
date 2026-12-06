package contract

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repoRoot is the repository root, found from this file's location.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// The committed files in docs/contract/ are exactly what the code generates. This is the test that fails
// when a route, a tool, a command or a payload changes and the contract was not regenerated.
func TestPublishedContractMatchesTheCode(t *testing.T) {
	stale, err := Stale(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("docs/contract/%s is out of date with the code; run `make contract` and commit the result", strings.Join(stale, ", docs/contract/"))
	}
}

func TestBuild_ProducesEveryFileAsJSON(t *testing.T) {
	files, err := Build(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"openapi.json", "mcp-tools.json", "surfaces.json"} {
		b, ok := files[name]
		if !ok || len(b) == 0 || b[len(b)-1] != '\n' {
			t.Errorf("%s missing or without a final newline", name)
		}
	}
	// Generating twice gives the same bytes: the output does not depend on map order.
	again, err := Build(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if !bytes.Equal(again[name], b) {
			t.Errorf("%s differs between two runs", name)
		}
	}
}

func TestWriteThenStale(t *testing.T) {
	root := t.TempDir()
	copyFixture(t, root)
	if stale, _ := Stale(root); len(stale) != 3 {
		t.Fatalf("with nothing written all three files are stale, got %v", stale)
	}
	if err := Write(root); err != nil {
		t.Fatal(err)
	}
	if stale, err := Stale(root); err != nil || len(stale) != 0 {
		t.Fatalf("after Write nothing is stale, got %v, %v", stale, err)
	}
	if err := os.WriteFile(filepath.Join(root, Dir, "openapi.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if stale, _ := Stale(root); len(stale) != 1 || stale[0] != "openapi.json" {
		t.Fatalf("an edited file is stale, got %v", stale)
	}
}

// copyFixture gives a temporary repository root the two inputs Build reads besides the code: the
// desktop app sources and the extension manifest.
func copyFixture(t *testing.T, root string) {
	t.Helper()
	src := repoRoot(t)
	app, err := os.ReadFile(filepath.Join(src, "app.go"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "app.go"), app)
	manifest, err := os.ReadFile(filepath.Join(src, "vscode-extension", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "vscode-extension", "package.json"), manifest)
}

func write(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBuild_FailsClearlyWhenAnInputIsMissing(t *testing.T) {
	empty := t.TempDir()
	if _, err := Build(empty); err == nil || !strings.Contains(err.Error(), "desktop app") {
		t.Errorf("missing app sources: %v", err)
	}
	noManifest := t.TempDir()
	write(t, filepath.Join(noManifest, "app.go"), []byte("package main\n"))
	if _, err := Build(noManifest); err == nil {
		t.Error("a missing extension manifest must fail")
	}
	badManifest := t.TempDir()
	write(t, filepath.Join(badManifest, "app.go"), []byte("package main\n"))
	write(t, filepath.Join(badManifest, "vscode-extension", "package.json"), []byte("{nope"))
	if _, err := Build(badManifest); err == nil || !strings.Contains(err.Error(), "manifest") {
		t.Errorf("a broken manifest must fail, got %v", err)
	}
	badGo := t.TempDir()
	write(t, filepath.Join(badGo, "app.go"), []byte("not go"))
	if _, err := Build(badGo); err == nil {
		t.Error("an unparsable app source must fail")
	}
	if _, err := Stale(empty); err == nil {
		t.Error("Stale must report a Build failure")
	}
	if err := Write(empty); err == nil {
		t.Error("Write must report a Build failure")
	}
}

func TestWailsMethods_OnlyExportedMethodsOfApp(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "app.go"), []byte(`package main

type App struct{}
type Other struct{}

// Hello says hello.
// More text.
func (a *App) Hello() {}
func (a *App) hidden() {}
func (a App) ByValue() {}
func (o *Other) Nope() {}
func Free() {}
func (a *App) NoDoc() {}
`))
	write(t, filepath.Join(root, "app_test.go"), []byte("package main\nfunc (a *App) FromTest() {}\n"))
	got, err := wailsMethods(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (Binding{"Hello", "Hello says hello."}) || got[1] != (Binding{"NoDoc", ""}) {
		t.Fatalf("bindings = %+v", got)
	}
}

func TestBuild_ReportsAnEncodingFailure(t *testing.T) {
	old := marshalIndent
	defer func() { marshalIndent = old }()
	marshalIndent = func(any, string, string) ([]byte, error) { return nil, errors.New("boom") }
	if _, err := Build(repoRoot(t)); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("an encoding failure must be reported, got %v", err)
	}
}

func TestWrite_ReportsFilesystemFailures(t *testing.T) {
	// docs is a file, so the directory cannot be created.
	root := t.TempDir()
	copyFixture(t, root)
	write(t, filepath.Join(root, "docs"), []byte("x"))
	if err := Write(root); err == nil {
		t.Error("Write must fail when docs/contract cannot be created")
	}
	// a file of the contract is a directory, so it cannot be written.
	root = t.TempDir()
	copyFixture(t, root)
	if err := os.MkdirAll(filepath.Join(root, Dir, "openapi.json"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := Write(root); err == nil {
		t.Error("Write must fail when a contract file cannot be written")
	}
}
