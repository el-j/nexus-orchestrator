//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Failure-injection scenarios against the real daemon binary: the process is killed with no chance to clean
// up, answers are lost, and event streams are cut. Each carries the guarantee of docs/task-lifecycle.md it
// proves.

// guarantee: F1
// A task that was running when the daemon was killed is queued again and run once more; it is never
// COMPLETED by the crash, and its check runs exactly once after the restart.
func TestFailureKilledWhileRunningTheTaskRunsAgainAndCompletesOnce(t *testing.T) {
	skipOnWindows(t)
	llm := newFakeOllama(t)
	llm.hold = make(chan struct{})
	llm.reply = func(string) string { return "```go\npackage main\n\nfunc Crash() {}\n```" }
	db, home, project := filepath.Join(t.TempDir(), "nexus.db"), t.TempDir(), t.TempDir()

	first := startDaemon(t, llm, daemonOpts{db: db, home: home})
	first.waitHealthy()
	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := first.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "targetFile": "crash.go", "instruction": "write it",
		"verificationCommand": "echo ran >> checks.log",
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, first.logs())
	}
	eventually(t, "the task to be running", 15*time.Second, func() bool { return first.taskStatus(created.TaskID) == "PROCESSING" })
	first.kill()
	close(llm.hold) // the model answers after the restart

	second := startDaemon(t, llm, daemonOpts{db: db, home: home})
	second.waitHealthy()
	second.waitStatus(created.TaskID, "COMPLETED")
	if got := mustRead(t, filepath.Join(project, "crash.go")); !contains(got, "func Crash") {
		t.Errorf("file = %q", got)
	}
	if runs := strings.Count(mustRead(t, filepath.Join(project, "checks.log")), "ran"); runs != 1 {
		t.Errorf("the check ran %d times, want once after the restart", runs)
	}
}

// guarantee: F2
// A keyed submit whose answer was lost with the process returns the first task after the restart; only
// one task exists.
func TestFailureLostAnswerAcrossAKillIsAnsweredByTheKey(t *testing.T) {
	db, home, project := filepath.Join(t.TempDir(), "nexus.db"), t.TempDir(), t.TempDir()
	body := map[string]any{"projectPath": project, "targetFile": "k.go", "instruction": "keyed"}
	send := func(d *daemon) (int, string) {
		var out struct {
			TaskID string `json:"task_id"`
		}
		code := d.doWithHeader(http.MethodPost, "/api/tasks", body, map[string]string{"Idempotency-Key": "lost-answer-1"}, &out)
		return code, out.TaskID
	}

	first := startDaemon(t, nil, daemonOpts{db: db, home: home})
	first.waitHealthy()
	code, id := send(first)
	if code != http.StatusCreated || id == "" {
		t.Fatalf("first submit: HTTP %d", code)
	}
	first.kill() // the client never saw the answer

	second := startDaemon(t, nil, daemonOpts{db: db, home: home})
	second.waitHealthy()
	code, again := send(second)
	if code != http.StatusOK || again != id {
		t.Errorf("repeat = HTTP %d, task %q; want 200 and %q", code, again, id)
	}
	var all []struct {
		ID string `json:"id"`
	}
	second.do(http.MethodGet, "/api/tasks/all", nil, &all)
	if len(all) != 1 {
		t.Errorf("%d tasks exist, want 1", len(all))
	}
}

// guarantee: F3
// A subscriber that was cut off, even by a killed daemon, reconnects with Last-Event-ID and gets every
// status event it missed, once and in order.
func TestFailureEventStreamResumesAfterADisconnectAndAKill(t *testing.T) {
	db, home, project := filepath.Join(t.TempDir(), "nexus.db"), t.TempDir(), t.TempDir()
	first := startDaemon(t, nil, daemonOpts{db: db, home: home})
	first.waitHealthy()

	draft := first.newDraft(project, "events", nil)
	live := metadataStream(t, first, 0)
	first.do(http.MethodPut, "/api/tasks/"+draft, map[string]any{"status": "BACKLOG"}, nil)
	seen := nextMetadataEvent(t, live, draft)

	// The subscriber goes away; more happens while it is away; then the daemon is killed.
	first.do(http.MethodPost, "/api/tasks/"+draft+"/promote", nil, nil)
	eventually(t, "the task to be parked", 15*time.Second, func() bool { return first.taskStatus(draft) == "NO_PROVIDER" })
	first.do(http.MethodDelete, "/api/tasks/"+draft, nil, nil)
	first.kill()

	second := startDaemon(t, nil, daemonOpts{db: db, home: home})
	second.waitHealthy()
	replay := metadataStream(t, second, seen.ID)
	last := seen.ID
	var types []string
	for {
		ev := nextMetadataEvent(t, replay, draft)
		if ev.ID <= last {
			t.Fatalf("event %d is not after %d: events must arrive once and in order", ev.ID, last)
		}
		last = ev.ID
		types = append(types, ev.Status)
		if ev.Status == "CANCELLED" {
			break
		}
	}
	if types[len(types)-1] != "CANCELLED" || types[0] != "QUEUED" {
		t.Errorf("replayed statuses = %v, want QUEUED ... CANCELLED", types)
	}
}

// guarantee: F4
// A task cancelled before a kill is not run again after the restart: no file, never COMPLETED.
func TestFailureCancelledTaskStaysCancelledAcrossAKill(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n```" }
	db, home, project := filepath.Join(t.TempDir(), "nexus.db"), t.TempDir(), t.TempDir()

	first := startDaemon(t, nil, daemonOpts{db: db, home: home}) // no provider: the task cannot run
	first.waitHealthy()
	id := first.newDraft(project, "cancel me", map[string]any{"targetFile": "never.go"})
	if code := first.do(http.MethodDelete, "/api/tasks/"+id, nil, nil); code != http.StatusNoContent {
		t.Fatalf("cancel: HTTP %d", code)
	}
	first.kill()

	second := startDaemon(t, llm, daemonOpts{db: db, home: home}) // a provider is there now
	second.waitHealthy()
	time.Sleep(2 * time.Second)
	if status := second.taskStatus(id); status != "CANCELLED" {
		t.Errorf("status = %s, a cancelled task stays cancelled", status)
	}
	if _, err := os.Stat(filepath.Join(project, "never.go")); err == nil {
		t.Error("a cancelled task wrote its file after the restart")
	}
}

// doWithHeader is do with extra request headers.
func (d *daemon) doWithHeader(method, path string, body any, headers map[string]string, out any) int {
	d.t.Helper()
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(context.Background(), method, d.http+path, bytes.NewReader(b))
	if err != nil {
		d.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		d.t.Fatalf("%s %s: %v\n%s", method, path, err, d.logs())
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			d.t.Fatalf("%s %s: decode %q: %v", method, path, raw, err)
		}
	}
	return resp.StatusCode
}
