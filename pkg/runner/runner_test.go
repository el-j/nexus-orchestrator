package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type mockGenerator struct {
	name      string
	responses []string
	errors    []error
	calls     int
	prompts   []string
}

func (m *mockGenerator) Generate(ctx context.Context, prompt string) (string, error) {
	idx := m.calls
	m.calls++
	m.prompts = append(m.prompts, prompt)
	if idx < len(m.errors) && m.errors[idx] != nil {
		return "", m.errors[idx]
	}
	if idx < len(m.responses) {
		return m.responses[idx], nil
	}
	return "default code", nil
}

func (m *mockGenerator) ProviderName() string {
	if m.name != "" {
		return m.name
	}
	return "mock-provider"
}

func TestPolicy_DefaultsAndLoad(t *testing.T) {
	def := DefaultPolicy()
	if def.MaxSourceLines != 500 || def.MaxTestLines != 800 {
		t.Fatalf("unexpected defaults: %+v", def)
	}

	// Empty path returns defaults
	pol, err := LoadPolicy("")
	if err != nil || pol.MaxSourceLines != 500 {
		t.Fatalf("expected default policy for empty path, got %+v, err: %v", pol, err)
	}

	// Non-existent path returns error
	_, err = LoadPolicy("non-existent-policy.json")
	if err == nil {
		t.Fatal("expected error reading non-existent file")
	}

	// Invalid JSON returns error
	tmpDir := t.TempDir()
	badJSON := filepath.Join(tmpDir, "bad.json")
	if err := os.WriteFile(badJSON, []byte("{bad json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = LoadPolicy(badJSON)
	if err == nil {
		t.Fatal("expected JSON parse error")
	}

	// Valid JSON with zeroes should restore defaults
	zeroJSON := filepath.Join(tmpDir, "zero.json")
	if err := os.WriteFile(zeroJSON, []byte(`{"max_source_lines":0,"max_test_lines":-1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	pol, err = LoadPolicy(zeroJSON)
	if err != nil || pol.MaxSourceLines != 500 || pol.MaxTestLines != 800 {
		t.Fatalf("expected defaults for zero limits, got %+v", pol)
	}

	// Custom valid policy
	customJSON := filepath.Join(tmpDir, "custom.json")
	content := `{"max_source_lines":100,"max_test_lines":200,"enforce_test_first":true,"skip_patterns":["vendor/"],"file_extensions":[".go"]}`
	if err := os.WriteFile(customJSON, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	pol, err = LoadPolicy(customJSON)
	if err != nil || pol.MaxSourceLines != 100 || pol.MaxTestLines != 200 || !pol.EnforceTestFirst {
		t.Fatalf("unexpected loaded policy: %+v, err: %v", pol, err)
	}
}

func TestIsTestFileAndShouldSkip(t *testing.T) {
	testFiles := []string{
		"foo_test.go",
		"components/Button.spec.ts",
		"src/index.test.ts",
		"internal/test/helper.go",
		"pkg/testutil/fakes.go",
	}
	for _, f := range testFiles {
		if !IsTestFile(f) {
			t.Errorf("expected %s to be recognized as test file", f)
		}
	}

	srcFiles := []string{
		"main.go",
		"services/orchestrator.go",
		"app.vue",
	}
	for _, f := range srcFiles {
		if IsTestFile(f) {
			t.Errorf("expected %s not to be test file", f)
		}
	}

	skips := []string{"node_modules/", "^dist/", `\.d\.ts$`}
	if !ShouldSkip("node_modules/pkg/index.js", skips) {
		t.Error("expected node_modules to be skipped")
	}
	if !ShouldSkip("dist/bundle.js", skips) {
		t.Error("expected dist to be skipped")
	}
	if !ShouldSkip("types/index.d.ts", skips) {
		t.Error("expected d.ts to be skipped")
	}
	if ShouldSkip("src/main.go", skips) {
		t.Error("expected src/main.go not to be skipped")
	}
}

func TestCountFileLines(t *testing.T) {
	tmpDir := t.TempDir()

	// Missing file error
	_, err := countFileLines(filepath.Join(tmpDir, "none.txt"))
	if err == nil {
		t.Fatal("expected error on missing file")
	}

	// File ending with newline
	f1 := filepath.Join(tmpDir, "f1.txt")
	if err := os.WriteFile(f1, []byte("line 1\nline 2\nline 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c1, err := countFileLines(f1)
	if err != nil || c1 != 3 {
		t.Fatalf("expected 3 lines, got %d, err: %v", c1, err)
	}

	// File ending without newline
	f2 := filepath.Join(tmpDir, "f2.txt")
	if err := os.WriteFile(f2, []byte("line 1\nline 2"), 0o644); err != nil {
		t.Fatal(err)
	}
	c2, err := countFileLines(f2)
	if err != nil || c2 != 2 {
		t.Fatalf("expected 2 lines, got %d, err: %v", c2, err)
	}
}

func TestCheckFileSizes(t *testing.T) {
	tmpDir := t.TempDir()
	pol := DefaultPolicy()
	pol.MaxSourceLines = 3
	pol.MaxTestLines = 4

	// Create oversized source file (4 lines)
	src := filepath.Join(tmpDir, "app.go")
	if err := os.WriteFile(src, []byte("1\n2\n3\n4\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create oversized test file (5 lines)
	tst := filepath.Join(tmpDir, "app_test.go")
	if err := os.WriteFile(tst, []byte("1\n2\n3\n4\n5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create compliant files
	okSrc := filepath.Join(tmpDir, "ok.go")
	if err := os.WriteFile(okSrc, []byte("1\n2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	violations, err := CheckFileSizes(ctx, tmpDir, pol)
	if err != nil {
		t.Fatalf("CheckFileSizes error: %v", err)
	}
	if len(violations) != 2 {
		t.Fatalf("expected 2 violations, got %d: %+v", len(violations), violations)
	}

	// Check specific file paths (relative and absolute)
	relViolations, err := CheckFileSizes(ctx, tmpDir, pol, "app.go", tst)
	if err != nil || len(relViolations) != 2 {
		t.Fatalf("expected 2 violations on specific paths, got %d", len(relViolations))
	}

	// Context cancellation
	cancCtx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = CheckFileSizes(cancCtx, tmpDir, pol)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestCheckTestFirst(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := context.Background()

	// 1. Empty targets and not a git repo: returns nil without error
	v, err := CheckTestFirst(ctx, tmpDir, nil)
	if err != nil || len(v) != 0 {
		t.Fatalf("expected nil violations for empty git directory, got: %v, err: %v", v, err)
	}

	// 2. Only test files provided: compliant
	v, err = CheckTestFirst(ctx, tmpDir, []string{"pkg/foo_test.go"})
	if err != nil || len(v) != 0 {
		t.Fatalf("expected nil violations when test files modified, got: %v", v)
	}

	// 3. Source file provided, corresponding test exists on disk: compliant
	src := filepath.Join(tmpDir, "foo.go")
	tst := filepath.Join(tmpDir, "foo_test.go")
	_ = os.WriteFile(src, []byte("package foo"), 0o644)
	_ = os.WriteFile(tst, []byte("package foo"), 0o644)

	v, err = CheckTestFirst(ctx, tmpDir, []string{"foo.go"})
	if err != nil || len(v) != 0 {
		t.Fatalf("expected 0 violations when test exists on disk, got: %+v", v)
	}

	// 4. Source file provided, test missing on disk: violation
	srcMissing := filepath.Join(tmpDir, "bar.go")
	_ = os.WriteFile(srcMissing, []byte("package bar"), 0o644)
	v, err = CheckTestFirst(ctx, tmpDir, []string{"bar.go"})
	if err != nil || len(v) != 1 {
		t.Fatalf("expected 1 violation for missing test, got: %+v", v)
	}
	if v[0].Rule != "test_first_required" {
		t.Fatalf("unexpected rule: %s", v[0].Rule)
	}

	// 5. TypeScript test convention: bar.test.ts missing
	v, err = CheckTestFirst(ctx, tmpDir, []string{"bar.ts"})
	if err != nil || len(v) != 1 {
		t.Fatalf("expected 1 violation for bar.ts, got: %+v", v)
	}
}

func TestVerificationCommandAndVerify(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	// Empty command passes immediately
	res, err := RunVerificationCommand(ctx, tmpDir, "")
	if err != nil || !res.Passed {
		t.Fatalf("expected empty command to pass, got: %+v", res)
	}

	// Successful command
	successCmd := "echo test-ok"
	res, err = RunVerificationCommand(ctx, tmpDir, successCmd)
	if err != nil || !res.Passed || !strings.Contains(res.Output, "test-ok") {
		t.Fatalf("expected success command to pass, got: %+v", res)
	}

	// Failing command
	failCmd := "exit 42"
	if runtime.GOOS == "windows" {
		failCmd = "exit /b 42"
	}
	res, err = RunVerificationCommand(ctx, tmpDir, failCmd)
	if err != nil || res.Passed || res.ExitCode != 42 {
		t.Fatalf("expected exit code 42, got: %+v, err: %v", res, err)
	}

	// Integrated Verify call
	pol := DefaultPolicy()
	pol.MaxSourceLines = 2
	src := filepath.Join(tmpDir, "viol.go")
	_ = os.WriteFile(src, []byte("1\n2\n3\n4\n"), 0o644)
	pol.VerificationCmd = "echo verify-ran"

	vRes, err := Verify(ctx, tmpDir, pol)
	if err != nil {
		t.Fatalf("Verify error: %v", err)
	}
	if vRes.Passed || len(vRes.Violations) == 0 || !strings.Contains(vRes.Output, "verify-ran") {
		t.Fatalf("expected Verify to fail due to file size violation, got: %+v", vRes)
	}

	// Test-first enabled in Verify
	pol2 := DefaultPolicy()
	pol2.EnforceTestFirst = true
	vRes2, err := Verify(ctx, tmpDir, pol2, "untested.go")
	if err != nil || vRes2.Passed || len(vRes2.Violations) == 0 {
		t.Fatalf("expected test-first violation in Verify, got: %+v", vRes2)
	}
}
