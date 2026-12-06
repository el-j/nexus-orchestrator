//go:build e2e

package e2e_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The input side of docs/artifact-handoff.md: what a client can know about the context files it handed over.

type manifestEntry struct {
	Path     string `json:"path"`
	Bytes    int    `json:"bytes"`
	SHA256   string `json:"sha256"`
	Delivery string `json:"delivery"`
}

func manifestFromLogs(t *testing.T, logs string) []manifestEntry {
	t.Helper()
	for _, line := range strings.Split(logs, "\n") {
		if rest, ok := strings.CutPrefix(line, "context manifest: "); ok {
			var out []manifestEntry
			if err := json.Unmarshal([]byte(rest), &out); err != nil {
				t.Fatalf("manifest %q: %v", rest, err)
			}
			return out
		}
	}
	t.Fatalf("no context manifest in the task log:\n%s", logs)
	return nil
}

func sha(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func goSource(n int) string {
	var sb strings.Builder
	sb.WriteString("package p\n\n")
	for i := 0; i < n; i++ {
		sb.WriteString("// F is one of many functions.\nfunc F" + strings.Repeat("x", i%7) + string(rune('A'+i%26)) + "() int {\n\ta := 1\n\tb := 2\n\treturn a + b\n}\n\n")
	}
	return sb.String()
}

func runWithContext(t *testing.T, project string, files []string, wantStatus string) apiTask {
	t.Helper()
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "targetFile": "out.go", "instruction": "use the context", "contextFiles": files,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}
	task := d.waitStatus(created.TaskID, wantStatus)
	return task
}

// guarantee: H1
// The task log carries a manifest of the context files in the order they were named, with the exact size and
// sha256 of each file as it was read.
func TestHandoffManifestListsEveryContextFileExactly(t *testing.T) {
	project := t.TempDir()
	a, b := "first file\nwith two lines\n", goSource(3)
	mustWrite(t, filepath.Join(project, "docs", "a.txt"), a)
	mustWrite(t, filepath.Join(project, "b.go"), b)
	task := runWithContext(t, project, []string{"docs/a.txt", "b.go"}, "COMPLETED")
	m := manifestFromLogs(t, task.Logs)
	if len(m) != 2 || m[0].Path != "docs/a.txt" || m[1].Path != "b.go" {
		t.Fatalf("manifest = %+v", m)
	}
	if m[0].Bytes != len(a) || m[0].SHA256 != sha(a) || m[0].Delivery != "full" || m[1].SHA256 != sha(b) || m[1].Bytes != len(b) {
		t.Errorf("manifest = %+v", m)
	}
}

func projectWithPolicy(t *testing.T, policy string) string {
	t.Helper()
	project := t.TempDir()
	mustWrite(t, filepath.Join(project, ".nexus", "policy.json"), policy)
	return project
}

// guarantee: H2
// A context file that was trimmed to fit contextBudget says so in the manifest, and is still described by the
// whole file, so a client can tell it from the copy it holds.
func TestHandoffTrimmingIsVisibleInTheManifest(t *testing.T) {
	project := projectWithPolicy(t, `{"version":1,"contextBudget":200}`)
	big := goSource(80)
	mustWrite(t, filepath.Join(project, "big.go"), big)
	task := runWithContext(t, project, []string{"big.go"}, "COMPLETED")
	m := manifestFromLogs(t, task.Logs)
	if len(m) != 1 || m[0].Delivery == "full" || m[0].SHA256 != sha(big) || m[0].Bytes != len(big) {
		t.Errorf("manifest = %+v, want a trimmed delivery of the whole file's hash", m)
	}
}

// guarantee: H3
// With contextStrict a file that does not fit the budget fails the task before the model is called; nothing
// is written.
func TestHandoffStrictContextFailsInsteadOfTrimming(t *testing.T) {
	project := projectWithPolicy(t, `{"version":1,"contextBudget":200,"contextStrict":true}`)
	mustWrite(t, filepath.Join(project, "big.go"), goSource(80))
	task := runWithContext(t, project, []string{"big.go"}, "FAILED")
	if !strings.Contains(task.Logs, "context does not fit") {
		t.Errorf("logs: %s", task.Logs)
	}
	if _, err := os.Stat(filepath.Join(project, "out.go")); err == nil {
		t.Error("a task that never got its context must not write its target")
	}
}

// guarantee: H4
// A context file that cannot be read fails the task visibly; it is never skipped.
func TestHandoffMissingContextFileFailsTheTask(t *testing.T) {
	project := t.TempDir()
	mustWrite(t, filepath.Join(project, "present.txt"), "here\n")
	task := runWithContext(t, project, []string{"present.txt", "absent.txt"}, "FAILED")
	if !strings.Contains(task.Logs, "failed reading context files") || !strings.Contains(task.Logs, "absent.txt") {
		t.Errorf("logs: %s", task.Logs)
	}
}
