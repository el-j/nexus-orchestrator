package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecutor_Helpers(t *testing.T) {
	// ExtractCode
	fenced := "```go\npackage main\nfunc main() {}\n```"
	if ExtractCode(fenced) != "package main\nfunc main() {}" {
		t.Fatalf("unexpected extract: %q", ExtractCode(fenced))
	}
	unclosed := "```go\nline1\nline2"
	if ExtractCode(unclosed) != "line1\nline2" {
		t.Fatalf("unexpected unclosed extract: %q", ExtractCode(unclosed))
	}
	plain := "package main"
	if ExtractCode(plain) != plain {
		t.Fatalf("unexpected plain extract: %q", ExtractCode(plain))
	}

	// Truncate observation
	short := "short log"
	if truncateObservation(short) != short {
		t.Fatalf("expected short log unchanged")
	}
	long := strings.Repeat("x", 5000)
	if !strings.HasSuffix(truncateObservation(long), "... [truncated]") {
		t.Fatalf("expected long log to be truncated")
	}

	// FormatCorrectionPrompt
	prompt := FormatCorrectionPrompt("make app", "main.go", "code", "go test", "fail error")
	if !strings.Contains(prompt, "Original task instruction") || !strings.Contains(prompt, "main.go") {
		t.Fatalf("unexpected prompt: %s", prompt)
	}

	// readTaskFile
	tmpDir := t.TempDir()
	taskPath := filepath.Join(tmpDir, "task.md")
	content := "title: Build\ntarget: internal/foo/bar.go\nverification: go test ./...\nInstruction body"
	if err := os.WriteFile(taskPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	inst, tgt, vcmd, err := readTaskFile(taskPath)
	if err != nil || tgt != "internal/foo/bar.go" || vcmd != "go test ./..." || !strings.Contains(inst, "Instruction body") {
		t.Fatalf("readTaskFile unexpected: inst=%q, tgt=%q, vcmd=%q, err=%v", inst, tgt, vcmd, err)
	}

	_, _, _, err = readTaskFile(filepath.Join(tmpDir, "none.md"))
	if err == nil {
		t.Fatal("expected error reading non-existent task file")
	}
}

func TestExecuteWithHealing(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	// 1. Task file execution without generator, valid verification
	taskPath := filepath.Join(tmpDir, "task.md")
	_ = os.WriteFile(taskPath, []byte("target: out.txt\nverify: echo ok\nBody"), 0o644)
	res, err := ExecuteWithHealing(ctx, nil, ExecuteConfig{
		TaskFilePath: taskPath,
		ProjectPath:  tmpDir,
	})
	if err != nil || !res.Success {
		t.Fatalf("expected execution without generator to succeed: %+v, err: %v", res, err)
	}

	// 2. Successful turn 1 generation and verification
	mock := &mockGenerator{
		name:      "mock-llm",
		responses: []string{"```txt\nhello world\n```"},
	}
	res, err = ExecuteWithHealing(ctx, mock, ExecuteConfig{
		Instruction:     "write hello",
		TargetFile:      "hello.txt",
		VerificationCmd: "echo pass",
		ProjectPath:     tmpDir,
	})
	if err != nil || !res.Success || res.Turns != 1 {
		t.Fatalf("expected turn 1 success, got %+v, err: %v", res, err)
	}
	saved, _ := os.ReadFile(filepath.Join(tmpDir, "hello.txt"))
	if string(saved) != "hello world" {
		t.Fatalf("unexpected file content: %q", string(saved))
	}

	// 3. Generation failure on turn 1
	failMock := &mockGenerator{
		errors: []error{errors.New("quota exceeded")},
	}
	res, err = ExecuteWithHealing(ctx, failMock, ExecuteConfig{
		Instruction: "fail now",
	})
	if err == nil || res.Success {
		t.Fatalf("expected error on generation failure, got res: %+v", res)
	}

	// 4. Verification fails on turn 1, healed on turn 2
	healMock := &mockGenerator{
		responses: []string{"bad code", "good code"},
	}
	// On turn 1 check fails, on turn 2 file contains "good code" and passes
	verifyCheck := "grep -q 'good code' " + filepath.Join(tmpDir, "target.txt")
	res, err = ExecuteWithHealing(ctx, healMock, ExecuteConfig{
		Instruction:     "write good code",
		TargetFile:      "target.txt",
		VerificationCmd: verifyCheck,
		Heal:            true,
		MaxTurns:        2,
		ProjectPath:     tmpDir,
	})
	if err != nil || !res.Success || res.Turns != 2 {
		t.Fatalf("expected healed on turn 2, got: %+v, err: %v", res, err)
	}

	// 5. Verification fails and correction turns exhausted
	alwaysFailMock := &mockGenerator{
		responses: []string{"bad 1", "bad 2"},
	}
	res, err = ExecuteWithHealing(ctx, alwaysFailMock, ExecuteConfig{
		Instruction:     "fail healing",
		TargetFile:      "bad.txt",
		VerificationCmd: "exit 1",
		Heal:            true,
		MaxTurns:        2,
		ProjectPath:     tmpDir,
	})
	if err != nil || res.Success || res.Turns != 2 {
		t.Fatalf("expected failed after 2 turns, got: %+v, err: %v", res, err)
	}

	// 6. Healing turn generation error
	turn2ErrMock := &mockGenerator{
		responses: []string{"bad 1"},
		errors:    []error{nil, errors.New("mid-heal error")},
	}
	res, err = ExecuteWithHealing(ctx, turn2ErrMock, ExecuteConfig{
		Instruction:     "fail turn 2",
		TargetFile:      "bad2.txt",
		VerificationCmd: "exit 1",
		Heal:            true,
		MaxTurns:        2,
		ProjectPath:     tmpDir,
	})
	if err == nil || res.Success {
		t.Fatalf("expected error on turn 2 generation, got res: %+v", res)
	}

	// 7. Invalid task file path error in ExecuteWithHealing
	_, err = ExecuteWithHealing(ctx, nil, ExecuteConfig{
		TaskFilePath: filepath.Join(tmpDir, "missing-task.md"),
	})
	if err == nil {
		t.Fatal("expected error on missing task file")
	}

	// 8. Write target file failure on turn 1
	origMkdir := osMkdirAll
	osMkdirAll = func(path string, perm os.FileMode) error {
		return errors.New("mkdir failed")
	}
	_, err = ExecuteWithHealing(ctx, mock, ExecuteConfig{
		Instruction: "test mkdir fail",
		TargetFile:  "fail.txt",
		ProjectPath: tmpDir,
	})
	osMkdirAll = origMkdir
	if err == nil {
		t.Fatal("expected write target file failure on turn 1")
	}

	// 9. Write target file failure on healing turn
	origWriteFile := osWriteFile
	healWriteFailMock := &mockGenerator{
		responses: []string{"bad code", "heal code"},
	}
	turnCounter := 0
	osWriteFile = func(path string, data []byte, perm os.FileMode) error {
		turnCounter++
		if turnCounter == 2 {
			return errors.New("write fail turn 2")
		}
		return origWriteFile(path, data, perm)
	}
	_, err = ExecuteWithHealing(ctx, healWriteFailMock, ExecuteConfig{
		Instruction:     "test write fail turn 2",
		TargetFile:      "fail2.txt",
		VerificationCmd: "exit 1",
		Heal:            true,
		MaxTurns:        2,
		ProjectPath:     tmpDir,
	})
	osWriteFile = origWriteFile
	if err == nil {
		t.Fatal("expected write failure on turn 2")
	}

	// 10. Context cancelled during healing turn
	cancCtx, cancel := context.WithCancel(ctx)
	healCancelMock := &mockGenerator{
		responses: []string{"bad code"},
	}
	go func() {
		cancel()
	}()
	_, _ = ExecuteWithHealing(cancCtx, healCancelMock, ExecuteConfig{
		Instruction:     "cancel healing",
		TargetFile:      "canc.txt",
		VerificationCmd: "exit 1",
		Heal:            true,
		MaxTurns:        2,
		ProjectPath:     tmpDir,
	})
}

func TestInspect(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := context.Background()

	// Create a source file and a test file
	_ = os.WriteFile(filepath.Join(tmpDir, "core.go"), []byte("package core\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmpDir, "core_test.go"), []byte("package core\n"), 0o644)

	pol := DefaultPolicy()
	report, err := Inspect(ctx, tmpDir, pol)
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if !report.Passed || report.SourceFiles != 1 || report.TestFiles != 1 || report.TotalFiles != 2 {
		t.Fatalf("unexpected inspection report: %+v", report)
	}

	// Violation in inspect
	polViol := DefaultPolicy()
	polViol.MaxSourceLines = 1
	_ = os.WriteFile(filepath.Join(tmpDir, "core.go"), []byte("line1\nline2\nline3\n"), 0o644)
	repViol, err := Inspect(ctx, tmpDir, polViol)
	if err != nil || repViol.Passed || len(repViol.Violations) == 0 {
		t.Fatalf("expected inspect to report violation, got: %+v", repViol)
	}

	// inspect with EnforceTestFirst
	polTestFirst := DefaultPolicy()
	polTestFirst.EnforceTestFirst = true
	_, err = Inspect(ctx, tmpDir, polTestFirst)
	if err != nil {
		t.Fatalf("Inspect with EnforceTestFirst failed: %v", err)
	}

	// inspect scanFiles error
	origScan := scanFilesFn
	scanFilesFn = func(root string, pol Policy) ([]string, error) {
		return nil, errors.New("scan error")
	}
	_, err = Inspect(ctx, tmpDir, pol)
	scanFilesFn = origScan
	if err == nil {
		t.Fatal("expected inspect scan error")
	}

	// inspect checkFileSizes error
	origSizes := checkFileSizesFn
	checkFileSizesFn = func(ctx context.Context, root string, pol Policy, filePaths ...string) ([]Violation, error) {
		return nil, errors.New("check sizes error")
	}
	_, err = Inspect(ctx, tmpDir, pol)
	checkFileSizesFn = origSizes
	if err == nil {
		t.Fatal("expected inspect check sizes error")
	}

	// inspect checkTestFirst error
	origTestFirst := checkTestFirstFn
	checkTestFirstFn = func(ctx context.Context, root string, files []string) ([]Violation, error) {
		return nil, errors.New("check test first error")
	}
	_, err = Inspect(ctx, tmpDir, polTestFirst)
	checkTestFirstFn = origTestFirst
	if err == nil {
		t.Fatal("expected inspect check test first error")
	}
}
