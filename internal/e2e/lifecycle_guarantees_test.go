//go:build e2e

package e2e_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// These tests assert the guarantees of docs/task-lifecycle.md that need a real daemon. Each carries a
// "guarantee: <id>" marker; internal/docscheck fails when a guarantee in the page has no test, or a marker
// names a guarantee that is not in the page.

// taskStatus reads a task's status over REST.
func (d *daemon) taskStatus(id string) string {
	d.t.Helper()
	var task apiTask
	if code := d.do(http.MethodGet, "/api/tasks/"+id, nil, &task); code != http.StatusOK {
		d.t.Fatalf("GET /api/tasks/%s: HTTP %d\n%s", id, code, d.logs())
	}
	return task.Status
}

// eventually polls until cond holds or the time is up.
func eventually(t *testing.T, what string, within time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (d *daemon) newDraft(project, instruction string, extra map[string]any) string {
	d.t.Helper()
	body := map[string]any{"projectPath": project, "instruction": instruction, "targetFile": "out.go"}
	for k, v := range extra {
		body[k] = v
	}
	var draft struct {
		ID string `json:"id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks/draft", body, &draft); code != http.StatusCreated || draft.ID == "" {
		d.t.Fatalf("create draft: HTTP %d\n%s", code, d.logs())
	}
	return draft.ID
}

// guarantee: L1
// A submit that answered is stored: the task can be read at once, with what was sent.
func TestLifecycleASubmitThatAnsweredIsReadableAtOnce(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	var created struct {
		TaskID string `json:"task_id"`
		Status string `json:"status"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{"projectPath": t.TempDir(), "targetFile": "a.go", "instruction": "stored first"}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}
	var got struct {
		ID          string `json:"id"`
		Instruction string `json:"instruction"`
		Status      string `json:"status"`
	}
	if code := d.do(http.MethodGet, "/api/tasks/"+created.TaskID, nil, &got); code != http.StatusOK || got.ID != created.TaskID || got.Instruction != "stored first" || got.Status == "" {
		t.Fatalf("the accepted task must be readable at once: HTTP %d %+v", code, got)
	}
}

// guarantee: L2
// A draft and a backlog task are never run by the daemon, even with a provider that could run them.
func TestLifecycleDraftsAndBacklogTasksNeverRunOnTheirOwn(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	id := d.newDraft(project, "do not run me", nil)
	if code := d.do(http.MethodPut, "/api/tasks/"+id, map[string]any{"status": "BACKLOG"}, nil); code != http.StatusOK {
		t.Fatalf("move to backlog: HTTP %d", code)
	}
	time.Sleep(1500 * time.Millisecond)
	if status := d.taskStatus(id); status != "BACKLOG" {
		t.Errorf("status = %s, a backlog task stays where it is", status)
	}
	llm.mu.Lock()
	calls := len(llm.prompts) + len(llm.chats)
	llm.mu.Unlock()
	if calls != 0 {
		t.Errorf("the model was asked %d times for tasks that were never promoted", calls)
	}
	if _, err := os.Stat(filepath.Join(project, "out.go")); err == nil {
		t.Error("a draft must not write its target file")
	}
}

// guarantee: L3
// guarantee: L7
// Promotion moves a draft, a backlog, a failed or a cancelled task to the queue; a finished or running task
// refuses with 409, so a repeated promotion without a key is an error that tells the client to read the task.
func TestLifecyclePromotionAcceptsOnlyTheStatesThatMayBeQueued(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	id := d.newDraft(project, "run once", nil)
	if code := d.do(http.MethodPost, "/api/tasks/"+id+"/promote", nil, nil); code != http.StatusOK {
		t.Fatalf("promote a draft: HTTP %d\n%s", code, d.logs())
	}
	d.waitStatus(id, "COMPLETED")
	if code := d.do(http.MethodPost, "/api/tasks/"+id+"/promote", nil, nil); code != http.StatusConflict {
		t.Errorf("promoting a COMPLETED task must be refused with 409, got %d", code)
	}
	if code := d.do(http.MethodDelete, "/api/tasks/"+id, nil, nil); code != http.StatusConflict {
		t.Errorf("cancelling a COMPLETED task must be refused with 409, got %d", code)
	}
	if status := d.taskStatus(id); status != "COMPLETED" {
		t.Errorf("a terminal task stays terminal, got %s", status)
	}

	// A cancelled task is the other way round: it may be queued again.
	other := d.newDraft(project, "cancel me first", nil)
	if code := d.do(http.MethodDelete, "/api/tasks/"+other, nil, nil); code != http.StatusNoContent {
		t.Fatalf("cancel a draft: HTTP %d", code)
	}
	if code := d.do(http.MethodPost, "/api/tasks/"+other+"/promote", nil, nil); code != http.StatusOK {
		t.Errorf("a cancelled task may be promoted again, got %d", code)
	}
	d.waitStatus(other, "COMPLETED")
}

// guarantee: L4
// guarantee: L5
// The target file is written before the check runs and is left as it is when the check fails; the task
// is COMPLETED only when the check passed.
func TestLifecycleFailedVerificationLeavesTheFileAndNeverCompletes(t *testing.T) {
	skipOnWindows(t)
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```go\npackage main\n\nfunc Written() {}\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	var created struct {
		TaskID string `json:"task_id"`
	}
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "targetFile": "w.go", "instruction": "write it",
		"verificationCommand": "exit 1", "maxCorrectionTurns": 1,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
	}
	task := d.waitStatus(created.TaskID, "FAILED")
	if got := mustRead(t, filepath.Join(project, "w.go")); !contains(got, "func Written") {
		t.Errorf("the file is written before the check and stays: %q", got)
	}
	if task.Status == "COMPLETED" {
		t.Error("a failed check never completes")
	}
}

// guarantee: L6
// Cancelling a task that is not running takes effect at once. Cancelling the running task answers 204 when
// the cancellation is accepted; the generation is then aborted, the task ends CANCELLED and nothing is written.
func TestLifecycleCancellationIsAcceptedFirstAndTheRunningTaskIsStopped(t *testing.T) {
	llm := newFakeOllama(t)
	llm.hold = make(chan struct{})
	llm.reply = func(string) string { return "FIRSTHALF-SECONDHALF" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	submit := func(file string) string {
		var created struct {
			TaskID string `json:"task_id"`
		}
		if code := d.do(http.MethodPost, "/api/tasks", map[string]any{"projectPath": project, "targetFile": file, "instruction": "go"}, &created); code != http.StatusCreated {
			t.Fatalf("submit: HTTP %d\n%s", code, d.logs())
		}
		return created.TaskID
	}
	running := submit("running.txt")
	eventually(t, "the first task to be running", 15*time.Second, func() bool { return d.taskStatus(running) == "PROCESSING" })
	queued := submit("queued.txt") // the worker is busy with the first task, so this one waits

	// Not running: cancelled at once.
	if code := d.do(http.MethodDelete, "/api/tasks/"+queued, nil, nil); code != http.StatusNoContent {
		t.Fatalf("cancel a queued task: HTTP %d", code)
	}
	if status := d.taskStatus(queued); status != "CANCELLED" {
		t.Errorf("a queued task is CANCELLED as soon as the cancel is answered, got %s", status)
	}

	// Running: accepted, then stopped.
	if code := d.do(http.MethodDelete, "/api/tasks/"+running, nil, nil); code != http.StatusNoContent {
		t.Fatalf("cancel the running task: HTTP %d", code)
	}
	d.waitStatus(running, "CANCELLED")
	close(llm.hold)
	time.Sleep(500 * time.Millisecond)
	for _, f := range []string{"running.txt", "queued.txt"} {
		if _, err := os.Stat(filepath.Join(project, f)); err == nil {
			t.Errorf("%s was written although its task was cancelled", f)
		}
	}
	if status := d.taskStatus(running); status != "CANCELLED" {
		t.Errorf("a cancelled task stays CANCELLED, got %s", status)
	}
}

// guarantee: R3
// guarantee: R4
// guarantee: R5
// The calls an agent repeats after a lost response give the answer of the first call and change nothing.
func TestLifecycleRepeatedAgentCallsGiveTheFirstAnswer(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	var session struct {
		ID string `json:"id"`
	}
	if code := d.do(http.MethodPost, "/api/ai-sessions", map[string]any{"agentName": "repeat-agent", "source": "http", "projectPath": project}, &session); code != http.StatusCreated {
		t.Fatalf("register: HTTP %d", code)
	}
	id := d.newDraft(project, "agent work", map[string]any{"targetFile": ""})

	for i := 1; i <= 2; i++ {
		var claimed apiTask
		if code := d.do(http.MethodPost, "/api/tasks/"+id+"/claim", map[string]string{"sessionId": session.ID}, &claimed); code != http.StatusOK || claimed.Status != "PROCESSING" {
			t.Fatalf("claim #%d: HTTP %d %+v", i, code, claimed)
		}
	}
	report := map[string]string{"sessionId": session.ID, "status": "COMPLETED", "logs": "done"}
	for i := 1; i <= 2; i++ {
		var done apiTask
		if code := d.do(http.MethodPut, "/api/tasks/"+id+"/status", report, &done); code != http.StatusOK || done.Status != "COMPLETED" {
			t.Fatalf("report #%d: HTTP %d %+v", i, code, done)
		}
	}
	if code := d.do(http.MethodPut, "/api/tasks/"+id+"/status", map[string]string{"sessionId": session.ID, "status": "FAILED"}, nil); code != http.StatusConflict && code != http.StatusBadRequest {
		t.Errorf("a finished task does not change its outcome, got HTTP %d", code)
	}

	gone := d.newDraft(project, "cancelled twice", nil)
	for i := 1; i <= 2; i++ {
		if code := d.do(http.MethodDelete, "/api/tasks/"+gone, nil, nil); code != http.StatusNoContent {
			t.Fatalf("cancel #%d: HTTP %d", i, code)
		}
	}
}

// guarantee: R1
// guarantee: R2
// Without an Idempotency-Key a repeated submit or draft is a new task: the client must read the task, or
// use a key, before it repeats a call whose answer it lost.
func TestLifecycleUnkeyedRepeatsCreateNewTasksAndRepeatedPromotionIsRefused(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()

	body := map[string]any{"projectPath": project, "targetFile": "a.go", "instruction": "same request"}
	ids := map[string]bool{}
	for i := 0; i < 2; i++ {
		var created struct {
			TaskID string `json:"task_id"`
		}
		if code := d.do(http.MethodPost, "/api/tasks", body, &created); code != http.StatusCreated {
			t.Fatalf("submit #%d: HTTP %d", i+1, code)
		}
		ids[created.TaskID] = true
	}
	if len(ids) != 2 {
		t.Errorf("two unkeyed submits are two tasks, got %d", len(ids))
	}
	if first, second := d.newDraft(project, "twice", nil), d.newDraft(project, "twice", nil); first == second {
		t.Error("two drafts are two tasks")
	}

	id := d.newDraft(project, "promote twice", nil)
	if code := d.do(http.MethodPost, "/api/tasks/"+id+"/promote", nil, nil); code != http.StatusOK {
		t.Fatalf("promote: HTTP %d", code)
	}
	if code := d.do(http.MethodPost, "/api/tasks/"+id+"/promote", nil, nil); code != http.StatusConflict {
		t.Errorf("a repeated promotion without a key is refused with 409, got %d", code)
	}
}
