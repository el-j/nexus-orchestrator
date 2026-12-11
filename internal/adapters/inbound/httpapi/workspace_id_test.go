package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
)

// A client names a project by workspace ID and a path relative to it, so it need not know where the
// daemon sees the same directory. Every endpoint that takes a project path accepts that form.

func idServer(t *testing.T) (h http.Handler, id, project string) {
	t.Helper()
	t.Setenv("NEXUS_API_TOKEN", "")
	root := t.TempDir()
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	project = filepath.Join(root, "proj")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	orch := &mockOrchestrator{getQueueResult: []domain.Task{{ID: "t1", ProjectPath: project, Status: domain.StatusQueued}}}
	return httpapi.NewServer(orch, nil, nil).WithWorkspaces(manager).Handler(), manager.List()[0].WorkspaceID, project
}

func ids(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	var tasks []domain.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var out []string
	for _, task := range tasks {
		out = append(out, task.ID)
	}
	return out
}

func TestQueryWorkspaceIDAndRelativePathReachTheSameProjectAsTheAbsolutePath(t *testing.T) {
	h, id, project := idServer(t)
	for name, url := range map[string]string{
		"relative with id": "/api/tasks?workspaceId=" + id + "&projectPath=proj",
		"absolute":         "/api/tasks?projectPath=" + project,
		"project key":      "/api/tasks?workspaceId=" + id + "&project=proj",
	} {
		rec := do(h, "GET", url, "")
		if got := ids(t, rec); len(got) != 1 || got[0] != "t1" {
			t.Errorf("%s: tasks = %v (HTTP %d)", name, got, rec.Code)
		}
	}
}

func TestQueryWorkspaceIDRefusesWhatLeavesTheWorkspace(t *testing.T) {
	h, id, _ := idServer(t)
	for name, url := range map[string]string{
		"dotdot":         "/api/tasks?workspaceId=" + id + "&projectPath=../x",
		"absolute":       "/api/tasks?workspaceId=" + id + "&projectPath=/etc",
		"unknown id":     "/api/tasks?workspaceId=nope&projectPath=proj",
		"missing target": "/api/tasks?workspaceId=" + id + "&projectPath=missing",
	} {
		if rec := do(h, "GET", url, ""); rec.Code != http.StatusForbidden {
			t.Errorf("%s: HTTP %d, want 403", name, rec.Code)
		}
	}
}

func TestBodyWorkspaceIDResolvesTheProjectBeforeTheHandlerSeesIt(t *testing.T) {
	h, id, _ := idServer(t)
	// brain ingest has no orchestrator mock to observe, so the resolved path is read back through a
	// refusal: a file outside the resolved project is refused, one inside is not.
	inside := `{"workspaceId":"` + id + `","projectPath":"proj","filePath":"a.md"}`
	outside := `{"workspaceId":"` + id + `","projectPath":"proj","filePath":"../x.md"}`
	if rec := do(h, "POST", "/api/brain/ingest", inside); rec.Code == http.StatusForbidden {
		t.Errorf("a file inside the project was refused: %s", rec.Body.String())
	}
	if rec := do(h, "POST", "/api/brain/ingest", outside); rec.Code != http.StatusForbidden {
		t.Errorf("a file outside the project: HTTP %d, want 403", rec.Code)
	}
	if rec := do(h, "POST", "/api/brain/ingest", `{"workspaceId":5,"projectPath":"proj"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("a workspace ID that is not a string: HTTP %d, want 400", rec.Code)
	}
	if rec := do(h, "POST", "/api/brain/ingest", `{"workspaceId":"`+id+`","projectPath":"../x"}`); rec.Code != http.StatusForbidden {
		t.Errorf("a project outside the workspace: HTTP %d, want 403", rec.Code)
	}
}

func TestWorkspaceIDWithoutConfiguredRootsIsRefused(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	h := httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler()
	if rec := do(h, "GET", "/api/tasks?workspaceId=x&projectPath=proj", ""); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "workspace ID without configured roots") {
		t.Errorf("HTTP %d %s", rec.Code, rec.Body.String())
	}
}
