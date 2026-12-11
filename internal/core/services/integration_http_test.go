package services_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"nexus-orchestrator/internal/core/domain"
	"os"
	"testing"
	"time"
)

// TestCancelTaskHTTP submits two tasks through the HTTP API with a blocking LLM,
// cancels the second (still queued) task, and verifies it is marked CANCELLED.
func TestCancelTaskHTTP(t *testing.T) {
	release := make(chan struct{})

	ts := newTestStackWithLLM(t, &blockingMockLLM{releaseCh: release})
	// close(release) must run before ts.cleanup() so the blocking worker goroutine
	// is unblocked and can finish its current task before Stop() waits for it and
	// the database is closed. Defers run LIFO, so register cleanup first (runs last)
	// and release second (runs first).
	defer ts.cleanup()
	defer close(release)

	srv := httptest.NewServer(ts.server.Handler())
	defer srv.Close()

	// Submit task1 — the worker picks it up and blocks in the LLM call.
	task1JSON, _ := json.Marshal(map[string]interface{}{
		"projectPath":  ts.tmpDir,
		"targetFile":   "block.go",
		"instruction":  "blocking task",
		"contextFiles": []string{},
	})
	resp1, err := http.Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(task1JSON))
	if err != nil {
		t.Fatalf("POST task1: %v", err)
	}
	resp1.Body.Close()
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("task1: expected 201, got %d", resp1.StatusCode)
	}

	// Give the worker time to dequeue task1 and block on the LLM.
	time.Sleep(100 * time.Millisecond)

	// Submit task2 — it enters the queue while the worker is busy.
	task2JSON, _ := json.Marshal(map[string]interface{}{
		"projectPath":  ts.tmpDir,
		"targetFile":   "cancel_me.go",
		"instruction":  "task to cancel",
		"contextFiles": []string{},
	})
	resp2, err := http.Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(task2JSON))
	if err != nil {
		t.Fatalf("POST task2: %v", err)
	}
	var created struct {
		TaskID string `json:"task_id"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&created); err != nil {
		t.Fatalf("decode task2 response: %v", err)
	}
	resp2.Body.Close()

	// Cancel task2 via DELETE.
	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/tasks/"+created.TaskID, http.NoBody)
	if err != nil {
		t.Fatalf("build DELETE request: %v", err)
	}
	cancelResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /api/tasks/%s: %v", created.TaskID, err)
	}
	cancelResp.Body.Close()
	if cancelResp.StatusCode != http.StatusNoContent {
		t.Fatalf("cancel: expected 204, got %d", cancelResp.StatusCode)
	}

	// Verify the task status is CANCELLED.
	getResp, err := http.Get(srv.URL + "/api/tasks/" + created.TaskID)
	if err != nil {
		t.Fatalf("GET task: %v", err)
	}
	defer getResp.Body.Close()
	var task domain.Task
	if err := json.NewDecoder(getResp.Body).Decode(&task); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if task.Status != domain.StatusCancelled {
		t.Errorf("expected status CANCELLED, got %s", task.Status)
	}
}

// TestProviderLifecycleHTTP verifies the provider GET endpoints return the mock provider.
func TestProviderLifecycleHTTP(t *testing.T) {
	ts := newTestStack(t)
	defer ts.cleanup()

	srv := httptest.NewServer(ts.server.Handler())
	defer srv.Close()

	// GET /api/providers — should list MockLLM.
	resp, err := http.Get(srv.URL + "/api/providers")
	if err != nil {
		t.Fatalf("GET /api/providers: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var providers []struct {
		Name        string   `json:"name"`
		Active      bool     `json:"active"`
		ActiveModel string   `json:"activeModel"`
		Models      []string `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&providers); err != nil {
		t.Fatalf("decode providers: %v", err)
	}

	found := false
	for _, p := range providers {
		if p.Name == "MockLLM" {
			found = true
			if !p.Active {
				t.Error("expected MockLLM active=true")
			}
			hasModel := false
			for _, m := range p.Models {
				if m == "mock-model" {
					hasModel = true
				}
			}
			if !hasModel {
				t.Errorf("expected MockLLM to have mock-model, got %v", p.Models)
			}
		}
	}
	if !found {
		t.Errorf("MockLLM not found in providers: %+v", providers)
	}

	// GET /api/providers/MockLLM/models — should return ["mock-model"].
	modelsResp, err := http.Get(srv.URL + "/api/providers/MockLLM/models")
	if err != nil {
		t.Fatalf("GET /api/providers/MockLLM/models: %v", err)
	}
	defer modelsResp.Body.Close()
	if modelsResp.StatusCode != http.StatusOK {
		t.Fatalf("models: expected 200, got %d", modelsResp.StatusCode)
	}

	var models []string
	if err := json.NewDecoder(modelsResp.Body).Decode(&models); err != nil {
		t.Fatalf("decode models: %v", err)
	}
	if len(models) != 1 || models[0] != "mock-model" {
		t.Errorf("expected [mock-model], got %v", models)
	}
}

// TestHTTPErrorScenarios is a table-driven test for various error responses.
func TestHTTPErrorScenarios(t *testing.T) {
	ts := newTestStack(t)
	defer ts.cleanup()

	srv := httptest.NewServer(ts.server.Handler())
	defer srv.Close()

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{
			name:       "POST invalid JSON",
			method:     http.MethodPost,
			path:       "/api/tasks",
			body:       `{invalid`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "POST empty body",
			method:     http.MethodPost,
			path:       "/api/tasks",
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "GET nonexistent task",
			method:     http.MethodGet,
			path:       "/api/tasks/00000000-0000-0000-0000-000000000000",
			body:       "",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "DELETE nonexistent task",
			method:     http.MethodDelete,
			path:       "/api/tasks/00000000-0000-0000-0000-000000000000",
			body:       "",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *bytes.Reader
			if tc.body != "" {
				bodyReader = bytes.NewReader([]byte(tc.body))
			}

			var req *http.Request
			var err error
			if bodyReader != nil {
				req, err = http.NewRequest(tc.method, srv.URL+tc.path, bodyReader)
			} else {
				req, err = http.NewRequest(tc.method, srv.URL+tc.path, http.NoBody)
			}
			if err != nil {
				t.Fatalf("build request: %v", err)
			}
			if tc.method == http.MethodPost {
				req.Header.Set("Content-Type", "application/json")
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("%s %s: %v", tc.method, tc.path, err)
			}
			resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("expected %d, got %d", tc.wantStatus, resp.StatusCode)
			}
		})
	}
}

// TestMultipleTasksCompleteHTTP submits 3 tasks and verifies all complete with output files.
func TestMultipleTasksCompleteHTTP(t *testing.T) {
	ts := newTestStack(t)
	defer ts.cleanup()

	srv := httptest.NewServer(ts.server.Handler())
	defer srv.Close()

	targets := []string{"a.go", "b.go", "c.go"}
	taskIDs := make([]string, 0, len(targets))

	for _, target := range targets {
		body, _ := json.Marshal(map[string]interface{}{
			"projectPath":  ts.tmpDir,
			"targetFile":   target,
			"instruction":  "generate code for " + target,
			"contextFiles": []string{},
		})
		resp, err := http.Post(srv.URL+"/api/tasks", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("POST task %s: %v", target, err)
		}
		if resp.StatusCode != http.StatusCreated {
			resp.Body.Close()
			t.Fatalf("task %s: expected 201, got %d", target, resp.StatusCode)
		}
		var created struct {
			TaskID string `json:"task_id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
			resp.Body.Close()
			t.Fatalf("decode task %s: %v", target, err)
		}
		resp.Body.Close()
		taskIDs = append(taskIDs, created.TaskID)
	}

	// Poll all tasks until COMPLETED (timeout 20s).
	deadline := time.Now().Add(20 * time.Second)
	for _, id := range taskIDs {
		for time.Now().Before(deadline) {
			r, err := http.Get(srv.URL + "/api/tasks/" + id)
			if err != nil {
				time.Sleep(250 * time.Millisecond)
				continue
			}
			var task domain.Task
			if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
				r.Body.Close()
				time.Sleep(250 * time.Millisecond)
				continue
			}
			r.Body.Close()
			if task.Status == domain.StatusCompleted {
				break
			}
			if task.Status == domain.StatusFailed {
				t.Fatalf("task %s failed: %s", id, task.Logs)
			}
			time.Sleep(250 * time.Millisecond)
		}
	}

	// Verify output files exist.
	for _, target := range targets {
		path := ts.tmpDir + "/" + target
		content, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("output file %s not written: %v", target, err)
			continue
		}
		if !bytes.Contains(content, []byte("MockLLM")) {
			t.Errorf("file %s: expected 'MockLLM' in content, got: %s", target, content)
		}
	}

	// Verify all 3 tasks are individually retrievable and COMPLETED.
	for i, id := range taskIDs {
		r, err := http.Get(srv.URL + "/api/tasks/" + id)
		if err != nil {
			t.Errorf("GET task %d: %v", i, err)
			continue
		}
		var task domain.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			r.Body.Close()
			t.Errorf("decode task %d: %v", i, err)
			continue
		}
		r.Body.Close()
		if task.Status != domain.StatusCompleted {
			t.Errorf("task %d (%s): expected COMPLETED, got %s", i, id, task.Status)
		}
	}
}
