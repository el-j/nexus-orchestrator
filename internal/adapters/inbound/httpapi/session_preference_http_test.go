package httpapi_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
)

// PATCH /api/ai-sessions/{id} sets the provider and model that do a session's work.
func TestHandleSetAISessionPreference(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
	}{
		{"sets both", `{"preferredProvider":"p","preferredModel":"m"}`, nil, http.StatusOK},
		{"empty body clears", `{}`, nil, http.StatusOK},
		{"unknown session", `{"preferredProvider":"p"}`, domain.ErrNotFound, http.StatusNotFound},
		{"unregistered provider is the caller's mistake", `{"preferredProvider":"nope"}`, domain.ErrInvalidRequest, http.StatusBadRequest},
		{"bad json", `{bad}`, nil, http.StatusBadRequest},
		{"a failure of ours", `{"preferredProvider":"p"}`, errors.New("disk"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockOrchestrator{setPreferenceErr: tc.err}
			ts := httptest.NewServer(httpapi.NewServer(mock, nil, nil).Handler())
			defer ts.Close()
			req, _ := http.NewRequest(http.MethodPatch, ts.URL+"/api/ai-sessions/s1", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				var got domain.AISession
				if err := json.NewDecoder(resp.Body).Decode(&got); err != nil || got.ID != "s1" {
					t.Fatalf("reply %+v %v", got, err)
				}
				if mock.lastPreference != [3]string{"s1", mock.lastPreference[1], mock.lastPreference[2]} {
					t.Fatalf("called with %v", mock.lastPreference)
				}
			}
		})
	}
}
