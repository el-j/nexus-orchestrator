package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
)

func TestWorkspaceHTTPProbeAndAdmission(t *testing.T) {
	root := t.TempDir()
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	server := httpapi.NewServer(&mockOrchestrator{}, nil, nil).WithWorkspaces(manager).Handler()
	list := httptest.NewRecorder()
	server.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/workspaces", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	var workspaces []struct {
		WorkspaceID string `json:"workspaceId"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &workspaces); err != nil || len(workspaces) != 1 {
		t.Fatalf("list response: %s (%v)", list.Body.String(), err)
	}
	const nonce = "0123456789abcdef0123456789abcdef"
	if err := os.WriteFile(filepath.Join(root, "client-nonce"), []byte(nonce), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		nonce string
		want  int
	}{{nonce, http.StatusOK}, {"wrong012345678901234567890123456", http.StatusBadRequest}} {
		body, err := json.Marshal(map[string]string{"workspaceId": workspaces[0].WorkspaceID, "nonceFile": "client-nonce", "nonce": tc.nonce})
		if err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/workspaces/probe", bytes.NewReader(body)))
		if response.Code != tc.want {
			t.Errorf("probe: got %d want %d: %s", response.Code, tc.want, response.Body.String())
		}
	}
	body, _ := json.Marshal(map[string]string{"projectPath": t.TempDir(), "instruction": "test"})
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewReader(body)))
	if response.Code != http.StatusForbidden {
		t.Fatalf("outside admission: got %d: %s", response.Code, response.Body.String())
	}
	for _, path := range []string{"/api/brain/init", "/api/brain/ingest", "/api/auto/start"} {
		response = httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body)))
		if response.Code != http.StatusForbidden {
			t.Errorf("%s outside project: got %d", path, response.Code)
		}
	}
	response = httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/policy?projectPath="+t.TempDir(), nil))
	if response.Code != http.StatusForbidden {
		t.Errorf("policy outside project: got %d", response.Code)
	}
}
