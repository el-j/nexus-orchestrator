package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
)

func TestWorkspaceAdmissionErrorsAreForbidden(t *testing.T) {
	orch := &mockOrchestrator{
		submitTaskErr: domain.ErrPathNotAllowed, createDraftErr: domain.ErrPathNotAllowed,
		promoteTaskErr: domain.ErrPathNotAllowed, updateTaskErr: domain.ErrPathNotAllowed,
		claimTaskErr: domain.ErrPathNotAllowed,
	}
	handler := httpapi.NewServer(orch, nil, nil).Handler()
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/tasks", `{}`},
		{http.MethodPost, "/api/tasks/draft", `{}`},
		{http.MethodPost, "/api/tasks/task/promote", `{}`},
		{http.MethodPut, "/api/tasks/task", `{}`},
		{http.MethodPost, "/api/tasks/task/claim", `{"sessionId":"s"}`},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body)))
		if recorder.Code != http.StatusForbidden {
			t.Errorf("%s %s: got %d", tc.method, tc.path, recorder.Code)
		}
	}
}

// A refusal that only the service can decide (promote, update, claim) names the task's project path too,
// so the caller does not have to guess which path was meant.
func TestWorkspaceAdmissionErrorsOnATaskNameItsProjectPath(t *testing.T) {
	orch := &mockOrchestrator{
		promoteTaskErr: domain.ErrPathNotAllowed, updateTaskErr: domain.ErrPathNotAllowed, claimTaskErr: domain.ErrPathNotAllowed,
		getTaskResult: domain.Task{ID: "task", ProjectPath: "/outside/project"},
	}
	handler := httpapi.NewServer(orch, nil, nil).Handler()
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/tasks/task/promote", `{}`},
		{http.MethodPut, "/api/tasks/task", `{}`},
		{http.MethodPost, "/api/tasks/task/claim", `{"sessionId":"s"}`},
	} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body)))
		var got struct {
			Error string   `json:"error"`
			Path  string   `json:"path"`
			Roots []string `json:"roots"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil || recorder.Code != http.StatusForbidden ||
			got.Error != "workspace path not allowed" || got.Path != "/outside/project" || got.Roots == nil {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, recorder.Code, recorder.Body.String())
		}
	}
}
