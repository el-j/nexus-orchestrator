package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// What the config sets wins over the task file; the task file only fills what the config leaves empty.
func TestResolveTaskInputs_ConfigBeatsTaskFile(t *testing.T) {
	dir := t.TempDir()
	taskFile := filepath.Join(dir, "TASK.md")
	if err := os.WriteFile(taskFile, []byte("from file\ntarget: file.go\nverify: go test ./file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	instruction, target, verify, err := resolveTaskInputs(ExecuteConfig{TaskFilePath: taskFile})
	if err != nil {
		t.Fatal(err)
	}
	if target != "file.go" || verify != "go test ./file" || instruction == "" {
		t.Fatalf("task file should fill every empty field, got %q %q %q", instruction, target, verify)
	}

	instruction, target, verify, err = resolveTaskInputs(ExecuteConfig{
		TaskFilePath: taskFile, Instruction: "mine", TargetFile: "mine.go", VerificationCmd: "go vet",
	})
	if err != nil {
		t.Fatal(err)
	}
	if instruction != "mine" || target != "mine.go" || verify != "go vet" {
		t.Fatalf("config values should win, got %q %q %q", instruction, target, verify)
	}
}
