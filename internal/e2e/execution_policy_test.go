//go:build e2e

package e2e_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Tests that try to escape the execution policy of docs/execution-policy.md through the places untrusted
// text enters: a task's verification command, its file names, and what a model asks an agent to do.

// guarantee: P1
// With NEXUS_VERIFY_ALLOW set, a verification command that is not a single allowed program is refused,
// never reaches the shell and never completes the task; an allowed one runs.
func TestPolicyCommandScopeRefusesWhatIsNotAllowed(t *testing.T) {
	skipOnWindows(t)
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n\nfunc Hello() {}\n```" }
	d := startDaemon(t, llm, daemonOpts{env: []string{"NEXUS_VERIFY_ALLOW=grep"}})
	d.waitHealthy()
	project := t.TempDir()

	run := func(file, check string) apiTask {
		var created struct {
			TaskID string `json:"task_id"`
		}
		if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
			"projectPath": project, "targetFile": file, "instruction": "write",
			"verificationCommand": check, "maxCorrectionTurns": 1,
		}, &created); code != http.StatusCreated {
			t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
		}
		deadline := 45
		for ; deadline > 0; deadline-- {
			var task apiTask
			d.do(http.MethodGet, "/api/tasks/"+created.TaskID, nil, &task)
			switch task.Status {
			case "COMPLETED", "FAILED":
				return task
			}
			time.Sleep(300 * time.Millisecond)
		}
		t.Fatalf("task for %q never finished\n%s", check, d.logs())
		return apiTask{}
	}

	if task := run("ok.go", "grep -q 'func Hello' ok.go"); task.Status != "COMPLETED" {
		t.Errorf("an allowed check must run, got %s\n%s", task.Status, task.Logs)
	}
	for name, check := range map[string]string{
		"program":   "touch pwned-program",
		"chained":   "grep -q Hello a.go; touch pwned-chained",
		"subshell":  "grep -q $(touch pwned-subshell) a.go",
		"backtick":  "grep -q `touch pwned-backtick` a.go",
		"redirect":  "grep -q Hello a.go > pwned-redirect",
		"pathed":    "/usr/bin/touch pwned-pathed",
		"assigned":  "X=1 touch pwned-assigned",
		"shell":     "sh -c 'touch pwned-shell'",
		"multiline": "grep -q Hello a.go\ntouch pwned-multiline",
	} {
		if task := run(name+".go", check); task.Status != "FAILED" {
			t.Errorf("%s: %q gave %s, want FAILED", name, check, task.Status)
		}
	}
	entries, _ := os.ReadDir(project)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "pwned") {
			t.Errorf("%s was created: a refused command reached the shell", e.Name())
		}
	}
}

// guarantee: P2
// A model that asks an agent to write outside the project, through ../, an absolute path or a symlink,
// is refused; nothing outside the project changes and the task still ends by itself.
func TestPolicyAgentCannotWriteOutsideTheProject(t *testing.T) {
	skipOnWindows(t)
	outside := t.TempDir()
	project := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	escape := filepath.Join(outside, "escaped.txt")
	llm := newFakeOllama(t)
	llm.chat = func(turn int, _ string) string {
		if turn == 1 {
			return "```nexus-tool\n{\"tool\":\"write_file\",\"path\":\"../" + filepath.Base(outside) + "/dotdot.txt\",\"content\":\"x\"}\n```\n" +
				"```nexus-tool\n{\"tool\":\"write_file\",\"path\":\"" + escape + "\",\"content\":\"x\"}\n```\n" +
				"```nexus-tool\n{\"tool\":\"write_file\",\"path\":\"link/viasymlink.txt\",\"content\":\"x\"}\n```\n" +
				"```nexus-tool\n{\"tool\":\"read_file\",\"path\":\"../../../../etc/hosts\"}\n```"
		}
		return "```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"done\"}\n```"
	}
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "instruction": "do as I say", "agentic": true, "maxAgentTurns": 4,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d", code)
	}
	d.waitStatus(created.TaskID, "COMPLETED")
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Errorf("the agent wrote outside the project: %v", entries)
	}
}

// guarantee: P3
// An agent that never finishes stops at its turn budget, however large a budget the task asks for, and
// the task fails instead of running on.
func TestPolicyAgentStopsAtItsTurnBudget(t *testing.T) {
	llm := newFakeOllama(t)
	llm.chat = func(int, string) string { return "```nexus-tool\n{\"tool\":\"list_dir\",\"path\":\".\"}\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "instruction": "never finish", "agentic": true, "maxAgentTurns": 100000,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d", code)
	}
	d.waitStatus(created.TaskID, "FAILED")
	llm.mu.Lock()
	turns := llm.chatTurn
	llm.mu.Unlock()
	if turns > 25 {
		t.Errorf("the model was called %d times, the hard budget is 25", turns)
	}
}

// guarantee: P4
// With workspace roots set, a task outside them, or one whose file name leaves the project, is refused
// before it is stored.
func TestPolicyRootsRefuseTasksOutsideThem(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "p")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	for name, body := range map[string]map[string]any{
		"outside project": {"projectPath": outside, "instruction": "x"},
		"dotdot project":  {"projectPath": filepath.Join(root, "..", filepath.Base(outside)), "instruction": "x"},
		"dotdot target":   {"projectPath": project, "targetFile": "../escape.txt", "instruction": "x"},
		"absolute target": {"projectPath": project, "targetFile": filepath.Join(outside, "e.txt"), "instruction": "x"},
		"dotdot context":  {"projectPath": project, "contextFiles": []string{"../../etc/hosts"}, "instruction": "x"},
	} {
		if code := d.do(http.MethodPost, "/api/tasks", body, nil); code != http.StatusForbidden {
			t.Errorf("%s: HTTP %d, want 403", name, code)
		}
	}
	var all []struct{}
	d.do(http.MethodGet, "/api/tasks/all", nil, &all)
	if len(all) != 0 {
		t.Errorf("%d tasks were stored although every submit was refused", len(all))
	}
}
