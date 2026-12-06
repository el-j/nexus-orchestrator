package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifier_MoreEdges(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	// buildShellCmd windows vs linux
	cmdWin := buildShellCmd(ctx, tmpDir, "dir", "windows")
	if !strings.Contains(cmdWin.Path, "cmd") {
		t.Errorf("expected cmd on windows: %s", cmdWin.Path)
	}
	cmdUnix := buildShellCmd(ctx, tmpDir, "ls", "linux")
	if !strings.Contains(cmdUnix.Path, "sh") {
		t.Errorf("expected sh on unix: %s", cmdUnix.Path)
	}

	// Non-exit error in RunVerificationCommand (e.g. invalid command binary)
	origExec := execCommandContext
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "non-existent-binary-123456")
	}
	res, _ := RunVerificationCommand(ctx, tmpDir, "some cmd")
	execCommandContext = origExec
	if res.Passed || res.ExitCode != 1 {
		t.Fatalf("expected failure and exit code 1, got %+v", res)
	}

	// Verify error branches
	pol := DefaultPolicy()
	origSizes := checkFileSizesFn
	checkFileSizesFn = func(ctx context.Context, root string, pol Policy, filePaths ...string) ([]Violation, error) {
		return nil, errors.New("sizes err")
	}
	_, err := Verify(ctx, tmpDir, pol)
	checkFileSizesFn = origSizes
	if err == nil {
		t.Fatal("expected verify error on checkFileSizes")
	}

	origTestFirst := checkTestFirstFn
	checkTestFirstFn = func(ctx context.Context, root string, files []string) ([]Violation, error) {
		return nil, errors.New("test first err")
	}
	pol.EnforceTestFirst = true
	_, err = Verify(ctx, tmpDir, pol)
	checkTestFirstFn = origTestFirst
	if err == nil {
		t.Fatal("expected verify error on checkTestFirst")
	}

	origCmd := runVerificationCmdFn
	runVerificationCmdFn = func(ctx context.Context, dir string, cmdStr string) (VerificationResult, error) {
		return VerificationResult{}, errors.New("cmd run err")
	}
	pol.EnforceTestFirst = false
	pol.VerificationCmd = "echo test"
	_, err = Verify(ctx, tmpDir, pol)
	runVerificationCmdFn = origCmd
	if err == nil {
		t.Fatal("expected verify error on runVerificationCmd")
	}
}

func TestPolicy_MoreEdges(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	// Empty arrays in JSON policy trigger default resets
	emptyArrJSON := filepath.Join(tmpDir, "empty.json")
	_ = os.WriteFile(emptyArrJSON, []byte(`{"skip_patterns":[], "file_extensions":[]}`), 0o644)
	pol, err := LoadPolicy(emptyArrJSON)
	if err != nil || len(pol.SkipPatterns) == 0 || len(pol.FileExtensions) == 0 {
		t.Fatalf("expected defaults for empty arrays: %+v", pol)
	}

	// scanFiles with directory skipped and file skipped
	skipDir := filepath.Join(tmpDir, "node_modules", "sub")
	_ = os.MkdirAll(skipDir, 0o755)
	_ = os.WriteFile(filepath.Join(skipDir, "a.go"), []byte("package a"), 0o644)
	skipFile := filepath.Join(tmpDir, "test.d.ts")
	_ = os.WriteFile(skipFile, []byte("type X = string;"), 0o644)
	validFile := filepath.Join(tmpDir, "valid.go")
	_ = os.WriteFile(validFile, []byte("package valid"), 0o644)

	files, err := scanFiles(tmpDir, pol)
	if err != nil || len(files) != 1 || !strings.HasSuffix(files[0], "valid.go") {
		t.Fatalf("unexpected scanned files: %v, err: %v", files, err)
	}

	// scanFiles with filepathRel error
	origRel := filepathRel
	filepathRel = func(basepath, targpath string) (string, error) {
		return "", errors.New("rel err")
	}
	filesRel, _ := scanFiles(tmpDir, pol)
	if len(filesRel) == 0 {
		t.Fatal("expected scanFiles to fallback to path on rel err")
	}

	// CheckFileSizes with filepathRel error and scanFilesFn error
	origScan := scanFilesFn
	scanFilesFn = func(root string, pol Policy) ([]string, error) {
		return nil, errors.New("scan err")
	}
	_, err = CheckFileSizes(ctx, tmpDir, pol)
	scanFilesFn = origScan
	if err == nil {
		t.Fatal("expected CheckFileSizes error on scan failure")
	}

	// CheckFileSizes with target file that fails countFileLines
	_, err = CheckFileSizes(ctx, tmpDir, pol, filepath.Join(tmpDir, "non-existent-target.go"))
	filepathRel = origRel
	if err != nil {
		t.Fatalf("expected non-existent file to be skipped, got error: %v", err)
	}

	// gitStatusFiles in a real git repository
	gitDir := filepath.Join(tmpDir, "gitrepo")
	_ = os.MkdirAll(gitDir, 0o755)
	initCmd := exec.CommandContext(ctx, "git", "init")
	initCmd.Dir = gitDir
	_ = initCmd.Run()

	testGitFile := filepath.Join(gitDir, "hello.go")
	_ = os.WriteFile(testGitFile, []byte("package gitrepo"), 0o644)

	stFiles, err := gitStatusFiles(ctx, gitDir)
	if err != nil || len(stFiles) == 0 || !strings.Contains(stFiles[0], "hello.go") {
		t.Fatalf("unexpected git status files: %v, err: %v", stFiles, err)
	}

	// gitStatusFiles in non-git directory returns error
	_, err = gitStatusFiles(ctx, filepath.Join(tmpDir, "not-a-repo"))
	if err == nil {
		t.Fatal("expected error running git status in non-repo")
	}

	// CheckTestFirst using gitStatusRunner
	origGitRunner := gitStatusRunner
	gitStatusRunner = func(ctx context.Context, root string) ([]string, error) {
		return []string{"skip/node_modules/pkg.go", "doc.txt"}, nil
	}
	tfViolations, err := CheckTestFirst(ctx, tmpDir, nil)
	gitStatusRunner = origGitRunner
	if err != nil || len(tfViolations) != 0 {
		t.Fatalf("expected no violations for non-source git files: %+v", tfViolations)
	}
}
