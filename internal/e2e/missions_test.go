//go:build e2e

package e2e_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// GET /api/missions shows a task while it is worked on, with its provider and the tail of the output the
// model has produced so far, and nothing once the task is done.
func TestDaemonListsTheMissionOfARunningTask(t *testing.T) {
	llm := newFakeOllama(t)
	llm.hold = make(chan struct{})
	llm.reply = func(string) string { return "```go\npackage main\n\nfunc Mission() {}\n```" }
	d := startDaemon(t, llm, daemonOpts{db: t.TempDir() + "/m.db", home: t.TempDir()})
	d.waitHealthy()

	type mission struct {
		TaskID   string   `json:"taskId"`
		Title    string   `json:"title"`
		Provider string   `json:"provider"`
		Phase    string   `json:"phase"`
		Verify   string   `json:"verify"`
		Tail     []string `json:"tail"`
	}
	var idle []mission
	if code := d.do(http.MethodGet, "/api/missions", nil, &idle); code != http.StatusOK || len(idle) != 0 {
		t.Fatalf("idle daemon: HTTP %d %+v\n%s", code, idle, d.logs())
	}

	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "targetFile": "m.go", "instruction": "write the mission",
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}

	var running []mission
	eventually(t, "the mission to show the streamed output", 15*time.Second, func() bool {
		running = nil
		d.do(http.MethodGet, "/api/missions", nil, &running)
		return len(running) == 1 && strings.Contains(strings.Join(running[0].Tail, "\n"), "package main")
	})
	if m := running[0]; m.TaskID != created.TaskID || m.Title != "write the mission" || m.Provider == "" || m.Phase != "working" || m.Verify != "none" {
		t.Errorf("mission = %+v", m)
	}

	if text, errMsg := d.tool("get_missions", nil); errMsg != "" || !strings.Contains(text, created.TaskID) {
		t.Errorf("get_missions over MCP: %q %q", text, errMsg)
	}

	close(llm.hold)
	d.waitStatus(created.TaskID, "COMPLETED")
	var done []mission
	if code := d.do(http.MethodGet, "/api/missions", nil, &done); code != http.StatusOK || len(done) != 0 {
		t.Errorf("a finished task must leave the board: HTTP %d %+v", code, done)
	}
}
