//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func postTaskWithKey(d *daemon, body map[string]any, key string, setKey bool) (int, map[string]any, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequest(http.MethodPost, d.http+"/api/tasks", bytes.NewReader(raw))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if setKey {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil && err != io.EOF {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, result, nil
}

func taskIDFromJSON(value map[string]any) string {
	for _, field := range []string{"task_id", "id"} {
		if id, ok := value[field].(string); ok && id != "" {
			return id
		}
	}
	return ""
}

func taskRequest(projectPath, instruction string) map[string]any {
	return map[string]any{
		"projectPath": projectPath,
		"instruction": instruction,
	}
}

func startIdempotencyDaemon(t *testing.T, llm *fakeOllama, opts daemonOpts) *daemon {
	t.Helper()
	d := startDaemon(t, llm, opts)
	// Stop before the harness cleanup checks ProcessState; this also keeps the
	// test clean under -race while the harness's Wait goroutine exits.
	t.Cleanup(func() {
		if err := d.stop(); err != nil {
			t.Logf("daemon shutdown returned: %v", err)
		}
	})
	return d
}

func getTaskByKey(d *daemon, key string) (int, map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, d.http+"/api/tasks/by-key/"+url.PathEscape(key), nil)
	if err != nil {
		return 0, nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil && err != io.EOF {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, result, nil
}

// guarantee: I1
func TestIdempotencyRESTSubmitLookupAndRestart(t *testing.T) {
	llm := newFakeOllama(t)
	db := t.TempDir() + "/idempotency.db"
	d := startIdempotencyDaemon(t, llm, daemonOpts{db: db})
	d.waitHealthy()

	projectPath := t.TempDir()
	body := taskRequest(projectPath, "black-box idempotent REST submission")
	const key = "rest-restart-key"

	status, initial, err := postTaskWithKey(d, body, key, true)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusCreated {
		t.Fatalf("first keyed submit: HTTP %d, want 201 (body: %v)", status, initial)
	}
	initialID := taskIDFromJSON(initial)
	if initialID == "" {
		t.Fatalf("first submit did not return a task ID: %v", initial)
	}

	status, replay, err := postTaskWithKey(d, body, key, true)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || taskIDFromJSON(replay) != initialID {
		t.Fatalf("same-key replay = HTTP %d, body %v; want 200 and task %s", status, replay, initialID)
	}

	status, found, err := getTaskByKey(d, key)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || taskIDFromJSON(found) != initialID {
		t.Fatalf("lookup by key = HTTP %d, body %v; want task %s", status, found, initialID)
	}

	conflicting := taskRequest(projectPath, "different instruction")
	status, result, err := postTaskWithKey(d, conflicting, key, true)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusConflict {
		t.Fatalf("same key with different request: HTTP %d, want 409 (body: %v)", status, result)
	}

	if err := d.stop(); err != nil {
		t.Logf("daemon shutdown returned: %v", err)
	}
	d = startIdempotencyDaemon(t, llm, daemonOpts{db: db})
	d.waitHealthy()
	status, found, err = getTaskByKey(d, key)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || taskIDFromJSON(found) != initialID {
		t.Fatalf("lookup after daemon restart = HTTP %d, body %v; want task %s", status, found, initialID)
	}
}

// guarantee: I1
func TestIdempotencyRESTValidationCompatibilityAndConcurrency(t *testing.T) {
	llm := newFakeOllama(t)
	d := startIdempotencyDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	projectPath := t.TempDir()
	body := taskRequest(projectPath, "REST key boundary and compatibility")

	t.Run("128 character key is accepted", func(t *testing.T) {
		key := strings.Repeat("a", 128)
		status, result, err := postTaskWithKey(d, body, key, true)
		if err != nil {
			t.Fatal(err)
		}
		if status != http.StatusCreated || taskIDFromJSON(result) == "" {
			t.Fatalf("128-character key: HTTP %d, body %v; want 201 and task ID", status, result)
		}
	})

	t.Run("invalid characters and overlong keys are rejected", func(t *testing.T) {
		for _, key := range []string{"bad key", strings.Repeat("x", 129)} {
			status, result, err := postTaskWithKey(d, body, key, true)
			if err != nil {
				t.Fatal(err)
			}
			if status != http.StatusBadRequest {
				t.Errorf("key of length %d: HTTP %d, want 400 (body: %v)", len(key), status, result)
			}
		}
	})

	t.Run("unknown key returns not found", func(t *testing.T) {
		status, result, err := getTaskByKey(d, "unknown-key")
		if err != nil {
			t.Fatal(err)
		}
		if status != http.StatusNotFound {
			t.Fatalf("unknown key lookup: HTTP %d, want 404 (body: %v)", status, result)
		}
	})

	t.Run("requests without a key remain independent", func(t *testing.T) {
		one, first, err := postTaskWithKey(d, body, "", false)
		if err != nil {
			t.Fatal(err)
		}
		two, second, err := postTaskWithKey(d, body, "", false)
		if err != nil {
			t.Fatal(err)
		}
		firstID, secondID := taskIDFromJSON(first), taskIDFromJSON(second)
		if one != http.StatusCreated || two != http.StatusCreated || firstID == "" || secondID == "" || firstID == secondID {
			t.Fatalf("unkeyed submits: (%d, %v), (%d, %v); want separate 201 tasks", one, first, two, second)
		}
	})

	t.Run("concurrent duplicate submissions create one task", func(t *testing.T) {
		const count = 12
		type response struct {
			status int
			body   map[string]any
			err    error
		}
		responses := make(chan response, count)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < count; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				code, result, err := postTaskWithKey(d, body, "concurrent-rest-key", true)
				responses <- response{status: code, body: result, err: err}
			}()
		}
		close(start)
		wg.Wait()
		close(responses)

		ids := make(map[string]bool)
		created := 0
		for got := range responses {
			if got.err != nil {
				t.Errorf("concurrent submit failed: %v", got.err)
				continue
			}
			if got.status == http.StatusCreated {
				created++
			} else if got.status != http.StatusOK {
				t.Errorf("concurrent submit returned HTTP %d, body %v; want 200 or one 201", got.status, got.body)
			}
			if id := taskIDFromJSON(got.body); id != "" {
				ids[id] = true
			} else {
				t.Errorf("concurrent submit returned no task ID: %v", got.body)
			}
		}
		if created != 1 || len(ids) != 1 {
			t.Fatalf("concurrent duplicate results: created responses=%d, distinct task IDs=%d; want 1 and 1", created, len(ids))
		}
	})
}

// guarantee: I1
func TestIdempotencyExpiryAndKeyReuse(t *testing.T) {
	llm := newFakeOllama(t)
	d := startIdempotencyDaemon(t, llm, daemonOpts{env: []string{"NEXUS_IDEMPOTENCY_RETENTION=100ms"}})
	d.waitHealthy()
	body := taskRequest(t.TempDir(), "expire and reuse an idempotency key")

	status, initial, err := postTaskWithKey(d, body, "short-retention-key", true)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusCreated {
		t.Fatalf("initial submit: HTTP %d, want 201 (body: %v)", status, initial)
	}
	initialID := taskIDFromJSON(initial)
	time.Sleep(300 * time.Millisecond)

	status, result, err := getTaskByKey(d, "short-retention-key")
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusNotFound {
		t.Fatalf("expired key lookup: HTTP %d, want 404 (body: %v)", status, result)
	}

	status, reused, err := postTaskWithKey(d, body, "short-retention-key", true)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusCreated || taskIDFromJSON(reused) == "" || taskIDFromJSON(reused) == initialID {
		t.Fatalf("submit after expiry: HTTP %d, body %v; want new 201 task", status, reused)
	}
}

func rawMCPToolCall(endpoint string, requestID int, name string, args map[string]any) (int, map[string]any, error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      requestID,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		return 0, nil, err
	}
	resp, err := http.Post(endpoint+"/mcp", "application/json", bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil && err != io.EOF {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, result, nil
}

func mcpToolErrorCode(resp map[string]any) (int, bool) {
	rpcErr, ok := resp["error"].(map[string]any)
	if !ok {
		return 0, false
	}
	code, ok := rpcErr["code"].(float64)
	return int(code), ok
}

func mcpTaskID(resp map[string]any) string {
	result, ok := resp["result"].(map[string]any)
	if !ok {
		return ""
	}
	if id := taskIDFromJSON(result); id != "" {
		return id
	}
	content, ok := result["content"].([]any)
	if !ok {
		return ""
	}
	for _, item := range content {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		text, ok := entry["text"].(string)
		if !ok {
			continue
		}
		var task map[string]any
		if json.Unmarshal([]byte(text), &task) == nil {
			if id := taskIDFromJSON(task); id != "" {
				return id
			}
		}
	}
	return ""
}

// guarantee: I2
func TestIdempotencyMCPSubmitAndConcurrentPromotion(t *testing.T) {
	llm := newFakeOllama(t)
	d := startIdempotencyDaemon(t, llm, daemonOpts{})
	d.waitHealthy()
	projectPath := t.TempDir()

	submitArgs := map[string]any{
		"projectPath":    projectPath,
		"instruction":    "black-box MCP keyed submission",
		"idempotencyKey": "mcp-submit-key",
	}
	_, submitted, err := rawMCPToolCall(d.mcp, 1, "submit_task", submitArgs)
	if err != nil {
		t.Fatal(err)
	}
	if code, isError := mcpToolErrorCode(submitted); isError {
		t.Fatalf("MCP submit returned JSON-RPC error %d: %v", code, submitted)
	}
	submittedID := mcpTaskID(submitted)
	if submittedID == "" {
		t.Fatalf("MCP submit did not return a task ID: %v", submitted)
	}

	_, replay, err := rawMCPToolCall(d.mcp, 2, "submit_task", submitArgs)
	if err != nil {
		t.Fatal(err)
	}
	if got := mcpTaskID(replay); got != submittedID {
		t.Fatalf("MCP same-key replay returned task %q, want %q; response: %v", got, submittedID, replay)
	}

	lookupArgs := map[string]any{"idempotencyKey": "mcp-submit-key"}
	_, found, err := rawMCPToolCall(d.mcp, 3, "get_task_by_key", lookupArgs)
	if err != nil {
		t.Fatal(err)
	}
	if got := mcpTaskID(found); got != submittedID {
		t.Fatalf("MCP lookup returned task %q, want %q; response: %v", got, submittedID, found)
	}

	conflictingArgs := map[string]any{
		"projectPath":    projectPath,
		"instruction":    "a different MCP request",
		"idempotencyKey": "mcp-submit-key",
	}
	_, conflict, err := rawMCPToolCall(d.mcp, 4, "submit_task", conflictingArgs)
	if err != nil {
		t.Fatal(err)
	}
	if code, isError := mcpToolErrorCode(conflict); !isError || code != -32009 {
		t.Fatalf("MCP conflicting request error = %v; want JSON-RPC -32009", conflict)
	}

	_, badKey, err := rawMCPToolCall(d.mcp, 5, "submit_task", map[string]any{
		"projectPath":    projectPath,
		"instruction":    "invalid MCP key",
		"idempotencyKey": "not a valid key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, isError := mcpToolErrorCode(badKey); !isError {
		t.Fatalf("invalid MCP key was accepted: %v", badKey)
	}

	_, draft, err := rawMCPToolCall(d.mcp, 6, "create_draft", map[string]any{
		"projectPath": projectPath,
		"instruction": "draft to promote through the public MCP interface",
		"priority":    2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if code, isError := mcpToolErrorCode(draft); isError {
		t.Fatalf("create_draft returned JSON-RPC error %d: %v", code, draft)
	}
	draftID := mcpTaskID(draft)
	if draftID == "" {
		t.Fatalf("create_draft did not return a task ID: %v", draft)
	}

	// Keys are daemon-wide across submit and promote operations.
	_, crossOperationConflict, err := rawMCPToolCall(d.mcp, 7, "promote_task", map[string]any{
		"id":             draftID,
		"idempotencyKey": "mcp-submit-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if code, isError := mcpToolErrorCode(crossOperationConflict); !isError || code != -32009 {
		t.Fatalf("cross-operation key reuse error = %v; want JSON-RPC -32009", crossOperationConflict)
	}

	const attempts = 10
	type promotionResponse struct {
		status int
		body   map[string]any
		err    error
	}
	responses := make(chan promotionResponse, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start
			status, body, err := rawMCPToolCall(d.mcp, 100+id, "promote_task", map[string]any{
				"id":             draftID,
				"idempotencyKey": "mcp-promote-concurrent",
			})
			responses <- promotionResponse{status: status, body: body, err: err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(responses)

	var originalResult any
	for got := range responses {
		if got.err != nil {
			t.Errorf("concurrent promote request failed: %v", got.err)
			continue
		}
		if got.status != http.StatusOK {
			t.Errorf("concurrent promote returned HTTP %d, want 200 (body: %v)", got.status, got.body)
			continue
		}
		if code, isError := mcpToolErrorCode(got.body); isError {
			t.Errorf("concurrent promote returned JSON-RPC error %d: %v", code, got.body)
			continue
		}
		result := got.body["result"]
		if originalResult == nil {
			originalResult = result
		} else if !reflect.DeepEqual(result, originalResult) {
			t.Errorf("repeated promotion result differs: got %v, original %v", result, originalResult)
		}
	}
	if originalResult == nil {
		t.Fatal("no successful promotion result received")
	}

	// A later retry must continue to replay the original promotion result.
	_, promotionReplay, err := rawMCPToolCall(d.mcp, 200, "promote_task", map[string]any{
		"id":             draftID,
		"idempotencyKey": "mcp-promote-concurrent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if code, isError := mcpToolErrorCode(promotionReplay); isError {
		t.Fatalf("repeated promotion returned JSON-RPC error %d: %v", code, promotionReplay)
	}
	if !reflect.DeepEqual(promotionReplay["result"], originalResult) {
		t.Fatalf("later promotion replay differs: got %v, original %v", promotionReplay["result"], originalResult)
	}

	_, promotedTask, err := rawMCPToolCall(d.mcp, 201, "get_task_by_key", map[string]any{
		"idempotencyKey": "mcp-promote-concurrent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := mcpTaskID(promotedTask); got != draftID {
		t.Fatalf("lookup by promotion key returned task %q, want %q; response: %v", got, draftID, promotedTask)
	}
}
