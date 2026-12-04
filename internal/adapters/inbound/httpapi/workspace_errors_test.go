package httpapi_test

import (
	"bytes"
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
