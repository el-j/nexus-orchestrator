package httpapi_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// capableOrch adds the optional idempotency and task-output capabilities to the mock orchestrator.
type capableOrch struct {
	*mockOrchestrator
	submit  func(domain.Task, string) (string, bool, error)
	promote func(string, string) (ports.PromoteResult, bool, error)
	byKey   func(string) (domain.Task, error)
	output  func(string) (domain.TaskOutput, error)
}

func (c *capableOrch) SubmitTaskWithIdempotency(task domain.Task, key string) (string, bool, error) {
	return c.submit(task, key)
}

func (c *capableOrch) PromoteTaskWithIdempotency(id, key string) (ports.PromoteResult, bool, error) {
	return c.promote(id, key)
}

func (c *capableOrch) GetTaskByIdempotencyKey(key string) (domain.Task, error) { return c.byKey(key) }

func (c *capableOrch) GetTaskOutput(id string) (domain.TaskOutput, error) { return c.output(id) }

func serve(t *testing.T, orch ports.Orchestrator, method, path string, headers map[string]string, body string) *httptest.ResponseRecorder {
	t.Helper()
	t.Setenv("NEXUS_API_TOKEN", "")
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	httpapi.NewServer(orch, nil, nil).Handler().ServeHTTP(rec, req)
	return rec
}

const taskBody = `{"projectPath":"/p","targetFile":"a.go","instruction":"do it"}`

func TestKeyedSubmitErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"path outside workspace", domain.ErrPathNotAllowed, http.StatusForbidden},
		{"invalid key", domain.ErrInvalidIdempotencyKey, http.StatusBadRequest},
		{"conflicting payload", domain.ErrIdempotencyConflict, http.StatusConflict},
		{"store lacks idempotency", domain.ErrIdempotencyUnsupported, http.StatusServiceUnavailable},
		{"output capture unsupported", domain.ErrTaskOutputUnsupported, http.StatusBadRequest},
		{"output storage missing", domain.ErrTaskOutputStorage, http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orch := &capableOrch{mockOrchestrator: &mockOrchestrator{}, submit: func(domain.Task, string) (string, bool, error) {
				return "", false, tc.err
			}}
			rec := serve(t, orch, http.MethodPost, "/api/tasks", map[string]string{"Idempotency-Key": "key-1"}, taskBody)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
	t.Run("without the capability", func(t *testing.T) {
		rec := serve(t, &mockOrchestrator{}, http.MethodPost, "/api/tasks", map[string]string{"Idempotency-Key": "key-1"}, taskBody)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("invalid key header", func(t *testing.T) {
		rec := serve(t, &mockOrchestrator{}, http.MethodPost, "/api/tasks", map[string]string{"Idempotency-Key": "bad key!"}, taskBody)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
		}
	})
	t.Run("plain submit reports output errors too", func(t *testing.T) {
		for err, want := range map[error]int{domain.ErrTaskOutputUnsupported: http.StatusBadRequest, domain.ErrTaskOutputStorage: http.StatusServiceUnavailable} {
			rec := serve(t, &mockOrchestrator{submitTaskErr: err}, http.MethodPost, "/api/tasks", nil, taskBody)
			if rec.Code != want {
				t.Errorf("%v: status = %d, want %d", err, rec.Code, want)
			}
		}
	})
}

func TestKeyedPromote(t *testing.T) {
	headers := map[string]string{"Idempotency-Key": "key-1"}
	t.Run("invalid key", func(t *testing.T) {
		rec := serve(t, &mockOrchestrator{}, http.MethodPost, "/api/tasks/t/promote", map[string]string{"Idempotency-Key": "bad key!"}, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})
	t.Run("without the capability", func(t *testing.T) {
		rec := serve(t, &mockOrchestrator{}, http.MethodPost, "/api/tasks/t/promote", headers, "")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d", rec.Code)
		}
	})
	for name, tc := range map[string]struct {
		err  error
		want int
	}{
		"outside workspace":   {domain.ErrPathNotAllowed, http.StatusForbidden},
		"invalid key":         {domain.ErrInvalidIdempotencyKey, http.StatusBadRequest},
		"conflicting request": {domain.ErrIdempotencyConflict, http.StatusConflict},
		"unsupported store":   {domain.ErrIdempotencyUnsupported, http.StatusServiceUnavailable},
		"missing task":        {domain.ErrNotFound, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			orch := &capableOrch{mockOrchestrator: &mockOrchestrator{}, promote: func(string, string) (ports.PromoteResult, bool, error) {
				return ports.PromoteResult{}, false, tc.err
			}}
			if rec := serve(t, orch, http.MethodPost, "/api/tasks/t/promote", headers, ""); rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestTaskByIdempotencyKeyLookup(t *testing.T) {
	get := func(orch ports.Orchestrator, key string) *httptest.ResponseRecorder {
		return serve(t, orch, http.MethodGet, "/api/tasks/by-key/"+key, nil, "")
	}
	if rec := get(&mockOrchestrator{}, "bad%20key%21"); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid key: %d", rec.Code)
	}
	if rec := get(&mockOrchestrator{}, "key-1"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no capability: %d", rec.Code)
	}
	found := &capableOrch{mockOrchestrator: &mockOrchestrator{}, byKey: func(string) (domain.Task, error) { return domain.Task{ID: "t"}, nil }}
	if rec := get(found, "key-1"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"t"`) {
		t.Errorf("known key: %d %s", rec.Code, rec.Body.String())
	}
	for err, want := range map[error]int{
		domain.ErrNotFound:              http.StatusNotFound,
		domain.ErrInvalidIdempotencyKey: http.StatusBadRequest,
		errors.New("disk on fire"):      http.StatusInternalServerError,
	} {
		orch := &capableOrch{mockOrchestrator: &mockOrchestrator{}, byKey: func(string) (domain.Task, error) { return domain.Task{}, err }}
		if rec := get(orch, "key-1"); rec.Code != want {
			t.Errorf("%v: status = %d, want %d", err, rec.Code, want)
		}
	}
}

func TestTaskOutputEndpoint(t *testing.T) {
	get := func(orch ports.Orchestrator) *httptest.ResponseRecorder {
		return serve(t, orch, http.MethodGet, "/api/tasks/t/output", nil, "")
	}
	rec := get(&mockOrchestrator{})
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "output_storage_failure") {
		t.Errorf("no capability: %d %s", rec.Code, rec.Body.String())
	}
	cases := []struct {
		err  error
		want int
		code string
	}{
		{domain.ErrNotFound, http.StatusNotFound, "task_not_found"},
		{domain.ErrTaskOutputUnavailable, http.StatusNotFound, "output_unavailable"},
		{domain.ErrTaskOutputNotTerminal, http.StatusConflict, "task_not_terminal"},
		{domain.ErrTaskOutputFailed, http.StatusConflict, "task_failed"},
		{domain.ErrTaskOutputCancelled, http.StatusConflict, "task_cancelled"},
		{domain.ErrTaskOutputTooLarge, http.StatusRequestEntityTooLarge, "output_too_large"},
		{domain.ErrTaskOutputInvalidUTF8, http.StatusUnprocessableEntity, "invalid_output_encoding"},
		{errors.New("anything else"), http.StatusInternalServerError, "output_storage_failure"},
	}
	for _, tc := range cases {
		orch := &capableOrch{mockOrchestrator: &mockOrchestrator{}, output: func(string) (domain.TaskOutput, error) { return domain.TaskOutput{}, tc.err }}
		rec := get(orch)
		var body struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != tc.want || body.Code != tc.code {
			t.Errorf("%v: status = %d code = %q, want %d %q", tc.err, rec.Code, body.Code, tc.want, tc.code)
		}
	}
	ok := &capableOrch{mockOrchestrator: &mockOrchestrator{}, output: func(id string) (domain.TaskOutput, error) {
		return domain.TaskOutput{TaskID: id, Content: "hello"}, nil
	}}
	if rec := get(ok); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "hello") {
		t.Errorf("success: %d %s", rec.Code, rec.Body.String())
	}
}

func TestKeyedSubmitReplayIsOKAndNewSubmitIsCreated(t *testing.T) {
	for replayed, want := range map[bool]int{false: http.StatusCreated, true: http.StatusOK} {
		orch := &capableOrch{mockOrchestrator: &mockOrchestrator{}, submit: func(domain.Task, string) (string, bool, error) {
			return "t-1", replayed, nil
		}}
		if rec := serve(t, orch, http.MethodPost, "/api/tasks", map[string]string{"Idempotency-Key": "key-1"}, taskBody); rec.Code != want {
			t.Errorf("replayed=%t: status = %d, want %d", replayed, rec.Code, want)
		}
	}
}
