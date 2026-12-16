package docscheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// liveToolchainDocs are the files that tell an agent or a contributor how the project is built. They are read
// as instructions, so a stale Go version or Wails major in them misleads. Dated audits, ADRs and task records
// are history and are not checked.
func liveToolchainDocs(t *testing.T) []string {
	t.Helper()
	files := []string{"CLAUDE.md", "README.md", ".claude/orchestrator-index.md", "docs/standalone-clis.md"}
	for _, dir := range []string{".claude/agents", ".claude/commands"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".md") {
				files = append(files, dir+"/"+e.Name())
			}
		}
	}
	return files
}

// A Go version named in a live doc is the one in go.mod, the desktop shell is named as Wails 3 and the Node
// linter is oxlint.
func TestLiveDocsNameTheCurrentToolchain(t *testing.T) {
	mod := regexp.MustCompile(`(?m)^go (1\.\d+)`).FindStringSubmatch(read(t, "go.mod"))
	if mod == nil {
		t.Fatal("go.mod names no Go version")
	}
	goVersion := regexp.MustCompile(`\bGo (1\.\d+)\b`)
	oldWails := regexp.MustCompile(`(?i)wails v2|wails/v2|wails 2\b`)
	oldLimits := regexp.MustCompile(`500 lines|800 lines|500-line|800-line`)
	oldLinter := regexp.MustCompile(`(?i)\beslint\b`)
	for _, file := range liveToolchainDocs(t) {
		text := read(t, file)
		for _, m := range goVersion.FindAllStringSubmatch(text, -1) {
			if m[1] != mod[1] {
				t.Errorf("%s names Go %s, go.mod says %s", file, m[1], mod[1])
			}
		}
		if oldWails.MatchString(text) {
			t.Errorf("%s names Wails 2; the desktop app is on Wails 3", file)
		}
		if oldLinter.MatchString(text) {
			t.Errorf("%s names ESLint; the Node packages are linted with oxlint", file)
		}
		if oldLimits.MatchString(text) {
			t.Errorf("%s names the old file size limits (500/800); the gate is 400 lines for source and 600 for tests", file)
		}
	}
}
