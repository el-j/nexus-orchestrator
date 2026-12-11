package httpapi_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/core/domain"
)

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

func workspaceServer(t *testing.T) (handler http.Handler, root, outside string) {
	t.Helper()
	t.Setenv("NEXUS_API_TOKEN", "")
	root, outside = t.TempDir(), t.TempDir()
	manager, err := fs_workspace.New([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	return httpapi.NewServer(&mockOrchestrator{}, nil, nil).WithWorkspaces(manager).Handler(), root, outside
}

func do(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestWorkspaceMiddlewareJSONBodies(t *testing.T) {
	handler, root, outside := workspaceServer(t)
	// Absolute file paths are compared with the canonical project path, so spell them canonically
	// (on macOS the temp directory is reached through a symlink).
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	abs := func(dir, name string) string { return strings.ReplaceAll(filepath.Join(dir, name), `\`, `\\`) }
	cases := []struct {
		name, method, path, body string
		status                   int // 0 means the middleware lets the request through
		message                  string
	}{
		{"project path is not a string", "POST", "/api/brain/ingest", `{"projectPath": 123}`, 400, "invalid project path"},
		{"file without a project", "POST", "/api/brain/ingest", `{"filePath":"a.md"}`, 403, "workspace project path required"},
		{"wildcard project does not name a workspace", "POST", "/api/brain/ingest", `{"projectPath":"*","filePath":"a.md"}`, 403, "workspace project path required"},
		{"empty project path is skipped", "POST", "/api/brain/ingest", `{"projectPath":"","claudeMDPath":"a.md"}`, 403, "workspace project path required"},
		{"task update may carry a target file", "PUT", "/api/tasks/x", `{"targetFile":"a.go"}`, 0, ""},
		{"absolute file inside the project", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(root, "") + `","filePath":"` + abs(root, "a.md") + `"}`, 0, ""},
		{"absolute file outside the project", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(root, "") + `","filePath":"` + abs(outside, "a.md") + `"}`, 403, "workspace file not allowed"},
		{"file escaping with dots", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(root, "") + `","filePath":"../x.md"}`, 403, "workspace file not allowed"},
		{"absolute target file", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(root, "") + `","targetFile":"` + abs(outside, "a.go") + `"}`, 403, "workspace file not allowed"},
		{"file field is not a string", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(root, "") + `","filePath":42}`, 0, ""},
		{"body is not an object", "POST", "/api/brain/ingest", `[1,2]`, 0, ""},
		{"project outside the workspace", "POST", "/api/brain/ingest", `{"projectPath":"` + abs(outside, "") + `"}`, 403, "workspace path not allowed"},
		{"query wildcard is allowed", "GET", "/api/tasks?projectPath=*&project=", "", 0, ""},
		{"query project outside the workspace", "GET", "/api/tasks?project=" + outside, "", 403, "workspace path not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(handler, tc.method, tc.path, tc.body)
			if tc.status == 0 {
				if rec.Code == http.StatusForbidden || rec.Code == http.StatusRequestEntityTooLarge {
					t.Fatalf("middleware denied the request: %d %s", rec.Code, rec.Body.String())
				}
				return
			}
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.message) {
				t.Fatalf("status = %d body = %s, want %d containing %q", rec.Code, rec.Body.String(), tc.status, tc.message)
			}
		})
	}
}

func TestWorkspaceMiddlewareLeavesOtherPathsAlone(t *testing.T) {
	handler, _, _ := workspaceServer(t)
	for _, path := range []string{"/", "/healthz", "/v1/models"} {
		if rec := do(handler, "GET", path, ""); rec.Code == http.StatusForbidden {
			t.Errorf("%s was denied: %s", path, rec.Body.String())
		}
	}
	if rec := do(handler, "POST", "/api/tasks/draft", `{"projectPath":"/elsewhere","instruction":"i"}`); rec.Code != http.StatusForbidden {
		t.Errorf("draft outside the workspace: %d", rec.Code)
	}
}

func TestWorkspaceMiddlewareUnreadableBody(t *testing.T) {
	handler, _, _ := workspaceServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/brain/ingest", http.NoBody)
	req.Body = io.NopCloser(failingBody{})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestWorkspaceEndpointsWithoutRoots(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	handler := httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler()
	if rec := do(handler, "GET", "/api/workspaces", ""); rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("list: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(handler, "POST", "/api/workspaces/probe", `{"workspaceId":"x"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("probe without roots: %d", rec.Code)
	}
	if rec := do(handler, "POST", "/api/workspaces/probe", `{`); rec.Code != http.StatusBadRequest {
		t.Errorf("probe with invalid JSON: %d", rec.Code)
	}
	if rec := do(handler, "POST", "/api/tasks", `{"workspaceId":"x","projectPath":"/p","instruction":"i"}`); rec.Code != http.StatusForbidden {
		t.Errorf("workspace ID without roots: %d", rec.Code)
	}
}

func TestTaskAdmissionChecksEveryFileAgainstTheWorkspace(t *testing.T) {
	handler, root, outside := workspaceServer(t)
	project := strings.ReplaceAll(root, `\`, `\\`)
	for name, body := range map[string]string{
		"target file escapes":  `{"projectPath":"` + project + `","targetFile":"../x.go","instruction":"i"}`,
		"context file escapes": `{"projectPath":"` + project + `","targetFile":"a.go","contextFiles":["../x.go"],"instruction":"i"}`,
		"project outside":      `{"projectPath":"` + strings.ReplaceAll(outside, `\`, `\\`) + `","instruction":"i"}`,
	} {
		if rec := do(handler, "POST", "/api/tasks", body); rec.Code != http.StatusForbidden {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	ok := `{"projectPath":"` + project + `","targetFile":"a.go","contextFiles":["b.go"],"instruction":"i"}`
	if rec := do(handler, "POST", "/api/tasks", ok); rec.Code == http.StatusForbidden {
		t.Errorf("admitted task refused: %s", rec.Body.String())
	}
}

func TestPathDenialsFromServicesBecomeForbidden(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	deny := &mockBrainService{retInitErr: domain.ErrPathNotAllowed, retOnboardingErr: domain.ErrPathNotAllowed}
	rec := httptest.NewRecorder()
	serveWithBrain(deny, httptest.NewRequest(http.MethodPost, "/api/brain/init", strings.NewReader(`{"projectPath":"/p"}`)), rec)
	if rec.Code != http.StatusForbidden {
		t.Errorf("init: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	serveWithBrain(deny, httptest.NewRequest(http.MethodGet, "/api/brain/onboarding?projectPath=/p", http.NoBody), rec)
	if rec.Code != http.StatusForbidden {
		t.Errorf("onboarding: %d", rec.Code)
	}
	orch := &policyOrchestrator{err: domain.ErrPathNotAllowed}
	server := httptest.NewServer(httpapi.NewServer(orch, nil, nil).Handler())
	defer server.Close()
	resp, err := http.Get(server.URL + "/api/policy?projectPath=/p")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("get policy: %d", resp.StatusCode)
	}
	if code, _ := putPolicy(t, server.URL+"/api/policy?projectPath=/p", `{}`); code != http.StatusForbidden {
		t.Errorf("put policy: %d", code)
	}
}

// A 403 for a path outside the roots names the path and the roots, so a client can see what to change
// (a client that sent /data/nexus-context to a daemon limited to /workspace lost hours to a bare message).
func TestWorkspaceDenialNamesThePathAndTheRoots(t *testing.T) {
	handler, root, outside := workspaceServer(t)
	cases := []struct{ name, method, path, body string }{
		{"task submit", "POST", "/api/tasks", `{"instruction":"i","projectPath":"` + outside + `"}`},
		{"task draft", "POST", "/api/tasks/draft", `{"instruction":"i","projectPath":"` + outside + `"}`},
		{"ai session", "POST", "/api/ai-sessions", `{"projectPath":"` + outside + `"}`},
		{"query project", "GET", "/api/tasks?project=" + outside, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(handler, tc.method, tc.path, tc.body)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}
			var got struct {
				Error string   `json:"error"`
				Path  string   `json:"path"`
				Roots []string `json:"roots"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			wantRoot, _ := filepath.EvalSymlinks(root)
			if got.Error != "workspace path not allowed" || got.Path != outside || len(got.Roots) != 1 || (got.Roots[0] != root && got.Roots[0] != wantRoot) {
				t.Errorf("body = %+v, want the error, path %q and root %q", got, outside, root)
			}
		})
	}
}
