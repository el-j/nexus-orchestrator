//go:build e2e

package e2e_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type taskOutputResponse struct {
	Version    int    `json:"version"`
	TaskID     string `json:"taskId"`
	ByteLength int    `json:"byteLength"`
	SHA256     string `json:"sha256"`
	Content    string `json:"content"`
}

// guarantee: H5
func TestDaemonPersistsExactOptInOutputAcrossRestart(t *testing.T) {
	llm := newFakeOllama(t)
	llm.chat = func(turn int, _ string) string {
		if turn == 1 {
			return "```go\npackage main\nfunc First() {}\n```"
		}
		return "```go\npackage main\nfunc Corrected() {}\n```"
	}
	home, db := t.TempDir(), filepath.Join(t.TempDir(), "output.db")
	project := t.TempDir()
	first := startDaemon(t, llm, daemonOpts{db: db, home: home})
	first.waitHealthy()

	var created map[string]string
	if code := first.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "targetFile": "result.go", "instruction": "write Corrected",
		"verificationCommand": "grep -q Corrected result.go", "maxCorrectionTurns": 1,
		"captureOutput": true,
	}, &created); code != http.StatusCreated {
		t.Fatalf("create opt-in task: HTTP %d", code)
	}
	id := created["task_id"]
	first.waitStatus(id, "COMPLETED")

	// Ordinary task reads remain small and never contain the captured payload.
	var polled json.RawMessage
	if code := first.do(http.MethodGet, "/api/tasks/"+id, nil, &polled); code != http.StatusOK {
		t.Fatalf("poll task: HTTP %d", code)
	}
	if contains(string(polled), "func Corrected") {
		t.Fatalf("ordinary task response leaked captured output: %s", polled)
	}
	var taskList []json.RawMessage
	if code := first.do(http.MethodGet, "/api/tasks/all", nil, &taskList); code != http.StatusOK {
		t.Fatalf("list tasks: HTTP %d", code)
	}
	for _, task := range taskList {
		if contains(string(task), "func Corrected") {
			t.Fatal("ordinary REST task list leaked captured output")
		}
	}
	for _, tool := range []string{"get_task", "wait_for_task", "get_all_tasks"} {
		_, response := first.rpc("tools/call", map[string]any{
			"name": tool, "arguments": map[string]any{"id": id, "timeoutSeconds": 1},
		})
		raw, _ := json.Marshal(response)
		if contains(string(raw), "func Corrected") {
			t.Fatalf("ordinary MCP %s response leaked captured output", tool)
		}
	}
	_, metadataReply := first.rpc("tools/call", map[string]any{
		"name": "get_task_output", "arguments": map[string]any{"id": id},
	})
	var outputMetadata map[string]any
	if err := json.Unmarshal([]byte(mcpToolText(t, metadataReply)), &outputMetadata); err != nil {
		t.Fatal(err)
	}
	if _, hasContent := outputMetadata["content"]; hasContent {
		t.Fatal("metadata-only MCP output request returned content")
	}
	_, contentReply := first.rpc("tools/call", map[string]any{
		"name": "get_task_output", "arguments": map[string]any{
			"id": id, "includeContent": true, "maxBytes": len("package main\nfunc Corrected() {}"),
		},
	})
	var mcpOutput taskOutputResponse
	if err := json.Unmarshal([]byte(mcpToolText(t, contentReply)), &mcpOutput); err != nil {
		t.Fatal(err)
	}
	if mcpOutput.Content != "package main\nfunc Corrected() {}" {
		t.Fatalf("explicit MCP output = %q", mcpOutput.Content)
	}
	_, boundedReply := first.rpc("tools/call", map[string]any{
		"name": "get_task_output", "arguments": map[string]any{
			"id": id, "includeContent": true, "maxBytes": len(mcpOutput.Content) - 1,
		},
	})
	boundedError, ok := boundedReply["error"].(map[string]any)
	if !ok || boundedError["code"] != float64(-32010) {
		t.Fatalf("undersized MCP content bound did not return output-too-large: %v", boundedReply)
	}
	if got := mustRead(t, filepath.Join(project, "result.go")); got != "package main\nfunc Corrected() {}" {
		t.Fatalf("target file = %q", got)
	}
	if err := first.stop(); err != nil {
		t.Fatalf("stop first daemon: %v", err)
	}

	// The stored value is independent of the later workspace file state.
	mustWrite(t, filepath.Join(project, "result.go"), "workspace changed")
	second := startDaemon(t, llm, daemonOpts{db: db, home: home})
	second.waitHealthy()
	var got taskOutputResponse
	if code := second.do(http.MethodGet, "/api/tasks/"+id+"/output", nil, &got); code != http.StatusOK {
		t.Fatalf("get captured output after restart: HTTP %d", code)
	}
	want := "package main\nfunc Corrected() {}"
	sum := sha256.Sum256([]byte(want))
	if got.Version != 1 || got.TaskID != id || got.Content != want ||
		got.ByteLength != len([]byte(want)) || got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("captured output metadata/content = %+v, want exact output %q", got, want)
	}
	// Retrieval remains valid after the target is deleted, and it makes no provider call.
	// Remove only the generated file; the directory is an isolated temporary workspace.
	if err := os.Remove(filepath.Join(project, "result.go")); err != nil {
		t.Fatal(err)
	}
	var again taskOutputResponse
	if code := second.do(http.MethodGet, "/api/tasks/"+id+"/output", nil, &again); code != http.StatusOK || again.Content != want {
		t.Fatalf("get after deleting workspace output: HTTP %d, content %q", code, again.Content)
	}
	llm.mu.Lock()
	calls := llm.chatTurn
	llm.mu.Unlock()
	if calls != 2 {
		t.Errorf("provider calls = %d, want initial generation plus one correction", calls)
	}
}

func TestDaemonCapturedOutputWithoutTargetUsesFenceExtraction(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "```text\nexact answer\n```" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()

	var created map[string]string
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "instruction": "return an answer", "captureOutput": true,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit no-target capture: HTTP %d", code)
	}
	d.waitStatus(created["task_id"], "COMPLETED")
	var got taskOutputResponse
	if code := d.do(http.MethodGet, "/api/tasks/"+created["task_id"]+"/output", nil, &got); code != http.StatusOK {
		t.Fatalf("retrieve no-target output: HTTP %d", code)
	}
	if got.Content != "exact answer" {
		t.Fatalf("no-target captured output = %q, want extracted answer", got.Content)
	}
}

// guarantee: H6
func TestDaemonCapturedOutputLimitCountsUTF8BytesWithoutTruncation(t *testing.T) {
	const maxOutputBytes = 1_048_576
	boundary := strings.Repeat("é", maxOutputBytes/2)
	oversized := strings.Repeat("é", maxOutputBytes/2+1)
	llm := newFakeOllama(t)
	llm.chat = func(_ int, prompt string) string {
		if strings.Contains(prompt, "OVERSIZE-REQUEST") {
			return oversized
		}
		return boundary
	}
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()

	submit := func(instruction string) string {
		t.Helper()
		var created map[string]string
		if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
			"projectPath": t.TempDir(), "instruction": instruction, "captureOutput": true,
		}, &created); code != http.StatusCreated {
			t.Fatalf("submit capture task: HTTP %d", code)
		}
		return created["task_id"]
	}
	exactID := submit("RETURN-BOUNDARY-REQUEST")
	d.waitStatus(exactID, "COMPLETED")
	var got taskOutputResponse
	if code := d.do(http.MethodGet, "/api/tasks/"+exactID+"/output", nil, &got); code != http.StatusOK {
		t.Fatalf("retrieve exact-boundary output: HTTP %d", code)
	}
	if got.ByteLength != maxOutputBytes || len(got.Content) != maxOutputBytes || got.Content != boundary {
		t.Fatalf("boundary output length/content mismatch: bytes=%d chars=%d", got.ByteLength, len(got.Content))
	}

	largeID := submit("OVERSIZE-REQUEST")
	failed := waitForTaskStatus(t, d, largeID, "FAILED")
	if !strings.Contains(failed.Logs, "exceeds the 1048576-byte limit") {
		t.Fatalf("oversize failure was not explicit in task logs")
	}
	if strings.Contains(failed.Logs, oversized[:64]) {
		t.Fatal("oversized output was copied into task logs")
	}
	var result map[string]string
	if code := d.do(http.MethodGet, "/api/tasks/"+largeID+"/output", nil, &result); code != http.StatusConflict || result["code"] != "task_failed" {
		t.Fatalf("oversized output retrieval = HTTP %d (%q), want task_failed", code, result["code"])
	}
}

func TestDaemonOversizeCaptureStillWritesAndVerifiesTarget(t *testing.T) {
	skipOnWindows(t)
	const maxOutputBytes = 1_048_576
	oversized := strings.Repeat("x", maxOutputBytes+1)
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return oversized }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()

	project := t.TempDir()
	var created map[string]string
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": project, "targetFile": "result.txt", "instruction": "write the result",
		"verificationCommand": "test -s result.txt && touch verified.marker", "captureOutput": true,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit oversized output: HTTP %d", code)
	}
	failed := waitForTaskStatus(t, d, created["task_id"], "FAILED")
	if !strings.Contains(failed.Logs, "exceeds the 1048576-byte limit") {
		t.Fatalf("oversized capture failure was not explicit: %q", failed.Logs)
	}
	target, err := os.ReadFile(filepath.Join(project, "result.txt"))
	if err != nil || len(target) != maxOutputBytes+1 {
		t.Fatalf("target output was not preserved: bytes=%d error=%v", len(target), err)
	}
	if _, err := os.Stat(filepath.Join(project, "verified.marker")); err != nil {
		t.Fatalf("verification was skipped: %v", err)
	}
}

// guarantee: H7
func TestDaemonOutputErrorsAndUnsupportedCaptureModes(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "private result" }
	d := startDaemon(t, llm, daemonOpts{})
	d.waitHealthy()

	var missing map[string]string
	if code := d.do(http.MethodGet, "/api/tasks/missing/output", nil, &missing); code != http.StatusNotFound || missing["code"] != "task_not_found" {
		t.Fatalf("missing output = HTTP %d (%q)", code, missing["code"])
	}
	var draft map[string]string
	if code := d.do(http.MethodPost, "/api/tasks/draft", map[string]any{
		"projectPath": t.TempDir(), "instruction": "draft",
	}, &draft); code != http.StatusCreated {
		t.Fatalf("create draft: HTTP %d", code)
	}
	var response map[string]string
	if code := d.do(http.MethodGet, "/api/tasks/"+draft["id"]+"/output", nil, &response); code != http.StatusConflict || response["code"] != "task_not_terminal" {
		t.Fatalf("draft output = HTTP %d (%q)", code, response["code"])
	}

	for _, body := range []map[string]any{
		{"projectPath": t.TempDir(), "instruction": "agentic", "agentic": true, "captureOutput": true},
		{"projectPath": t.TempDir(), "instruction": "auto-agentic", "verificationCommand": "true", "captureOutput": true},
	} {
		if code := d.do(http.MethodPost, "/api/tasks", body, &response); code != http.StatusBadRequest {
			t.Errorf("unsupported capture mode returned HTTP %d, want 400", code)
		}
	}

	// An ordinary completed task is intentionally unavailable through the
	// captured-output endpoint, even though its logs contain lifecycle details.
	var created map[string]string
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "targetFile": "ordinary.txt", "instruction": "ordinary task",
	}, &created); code != http.StatusCreated {
		t.Fatalf("create ordinary task: HTTP %d", code)
	}
	d.waitStatus(created["task_id"], "COMPLETED")
	if code := d.do(http.MethodGet, "/api/tasks/"+created["task_id"]+"/output", nil, &response); code != http.StatusNotFound || response["code"] != "output_unavailable" {
		t.Fatalf("uncaptured output = HTTP %d (%q)", code, response["code"])
	}

	// A dependency that cannot complete leaves a deterministic queued task for
	// the not-terminal and cancellation cases.
	var waiting map[string]string
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "instruction": "blocked", "captureOutput": true, "dependsOn": []string{"missing-dependency"},
	}, &waiting); code != http.StatusCreated {
		t.Fatalf("create blocked task: HTTP %d", code)
	}
	if code := d.do(http.MethodGet, "/api/tasks/"+waiting["task_id"]+"/output", nil, &response); code != http.StatusConflict || response["code"] != "task_not_terminal" {
		t.Fatalf("queued output = HTTP %d (%q)", code, response["code"])
	}
	if code := d.do(http.MethodDelete, "/api/tasks/"+waiting["task_id"], nil, nil); code != http.StatusNoContent {
		t.Fatalf("cancel blocked task: HTTP %d", code)
	}
	if code := d.do(http.MethodGet, "/api/tasks/"+waiting["task_id"]+"/output", nil, &response); code != http.StatusConflict || response["code"] != "task_cancelled" {
		t.Fatalf("cancelled output = HTTP %d (%q)", code, response["code"])
	}

	// File-write failure must fail closed and never return a result snapshot.
	var denied map[string]string
	if code := d.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "targetFile": "../outside.txt", "instruction": "permission failure",
		"captureOutput": true,
	}, &denied); code != http.StatusCreated {
		t.Fatalf("create write-failure task: HTTP %d", code)
	}
	waitForTaskStatus(t, d, denied["task_id"], "FAILED")
	if code := d.do(http.MethodGet, "/api/tasks/"+denied["task_id"]+"/output", nil, &response); code != http.StatusConflict || response["code"] != "task_failed" {
		t.Fatalf("failed output = HTTP %d (%q)", code, response["code"])
	}
}

func TestTaskOutputEndpointRequiresConfiguredBearerToken(t *testing.T) {
	const token = "task-output-test-token"
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_API_TOKEN=" + token}})
	d.waitHealthy()

	unauthenticated, err := http.Get(d.http + "/api/tasks/unknown/output")
	if err != nil {
		t.Fatal(err)
	}
	_ = unauthenticated.Body.Close()
	if unauthenticated.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated output request = HTTP %d", unauthenticated.StatusCode)
	}

	req, err := http.NewRequest(http.MethodGet, d.http+"/api/tasks/unknown/output", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound || body["code"] != "task_not_found" {
		t.Fatalf("authorized output request = HTTP %d (%q)", resp.StatusCode, body["code"])
	}
}

func TestDaemonCorruptOutputStorageReturnsErrorWithoutPayload(t *testing.T) {
	llm := newFakeOllama(t)
	llm.reply = func(string) string { return "private result" }
	home, db := t.TempDir(), filepath.Join(t.TempDir(), "corrupt.db")
	first := startDaemon(t, llm, daemonOpts{db: db, home: home})
	first.waitHealthy()
	var created map[string]string
	if code := first.do(http.MethodPost, "/api/tasks", map[string]any{
		"projectPath": t.TempDir(), "instruction": "capture", "captureOutput": true,
	}, &created); code != http.StatusCreated {
		t.Fatalf("submit task: HTTP %d", code)
	}
	first.waitStatus(created["task_id"], "COMPLETED")
	if err := first.stop(); err != nil {
		t.Fatalf("stop daemon: %v", err)
	}

	store, err := sql.Open("sqlite3", db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Exec(`UPDATE task_outputs SET content = 'corrupted' WHERE task_id = ?`, created["task_id"]); err != nil {
		_ = store.Close()
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	second := startDaemon(t, nil, daemonOpts{db: db, home: home})
	second.waitHealthy()
	var response map[string]string
	if code := second.do(http.MethodGet, "/api/tasks/"+created["task_id"]+"/output", nil, &response); code != http.StatusInternalServerError || response["code"] != "output_storage_failure" {
		t.Fatalf("corrupted output response = HTTP %d (%q)", code, response["code"])
	}
	if response["content"] != "" {
		t.Fatal("storage failure returned content")
	}
}

func mcpToolText(t *testing.T, response map[string]any) string {
	t.Helper()
	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatalf("MCP response has no result: %v", response)
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("MCP result has invalid content: %v", result)
	}
	item, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("MCP content item is invalid: %v", content[0])
	}
	text, ok := item["text"].(string)
	if !ok {
		t.Fatalf("MCP content text is invalid: %v", item)
	}
	return text
}

func waitForTaskStatus(t *testing.T, d *daemon, id, want string) apiTask {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	var task apiTask
	for time.Now().Before(deadline) {
		if code := d.do(http.MethodGet, "/api/tasks/"+id, nil, &task); code != http.StatusOK {
			t.Fatalf("get task %s: HTTP %d", id, code)
		}
		if task.Status == want {
			return task
		}
		switch task.Status {
		case "COMPLETED", "FAILED", "CANCELLED", "TOO_LARGE", "NO_PROVIDER":
			t.Fatalf("task %s ended %s, want %s", id, task.Status, want)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("task %s did not reach %s", id, want)
	return task
}
