package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"nexus-orchestrator/internal/core/domain"
)

// workspaceDenial is the error response a workspace check wants to send.
type workspaceDenial struct {
	message string
	status  int
	path    string // the rejected path, named in the reply together with the roots
}

var errFileNotAllowed = &workspaceDenial{message: "workspace file not allowed", status: http.StatusForbidden}

// pathDenied is the denial for a project path outside the roots.
func pathDenied(path string) *workspaceDenial {
	return &workspaceDenial{message: "workspace path not allowed", status: http.StatusForbidden, path: path}
}

// writeWorkspaceDenied answers 403 for a project path outside the roots. The reply names the rejected path
// and the configured roots: both are operator or caller input, and "not allowed" alone sends a client
// hunting through the daemon's environment.
func (s *Server) writeWorkspaceDenied(w http.ResponseWriter, path string) {
	s.writeDenial(w, pathDenied(path))
}

// writeTaskDenied answers 403 when the service refused a task's project path (promote, update, claim). The
// service error carries no path, so the reply names the one stored on the task.
func (s *Server) writeTaskDenied(w http.ResponseWriter, id string) {
	task, err := s.orch.GetTask(id)
	if err != nil || task.ProjectPath == "" {
		writeJSONError(w, pathDenied("").message, http.StatusForbidden)
		return
	}
	s.writeWorkspaceDenied(w, task.ProjectPath)
}

// writeDenial sends a workspace denial; one for a path also lists the roots.
func (s *Server) writeDenial(w http.ResponseWriter, d *workspaceDenial) {
	if d.path == "" {
		writeJSONError(w, d.message, d.status)
		return
	}
	roots := []string{}
	if s.workspaces != nil {
		for _, ws := range s.workspaces.List() {
			roots = append(roots, ws.Path)
		}
	}
	writeJSON(w, d.status, map[string]any{"error": d.message, "path": d.path, "roots": roots})
}

// workspaceMiddleware rejects project and file paths outside configured roots.
func (s *Server) workspaceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if denial := s.checkWorkspaceRequest(r); denial != nil {
			s.writeDenial(w, denial)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// checkWorkspaceRequest applies the path-specific workspace check; nil means allowed.
func (s *Server) checkWorkspaceRequest(r *http.Request) *workspaceDenial {
	switch {
	case s.workspaces == nil:
		if r.URL.Query().Get("workspaceId") != "" {
			return &workspaceDenial{message: "workspace ID without configured roots", status: http.StatusBadRequest}
		}
		return nil
	case strings.HasPrefix(r.URL.Path, "/v1/"):
		return s.checkGatewayProject(r)
	case !strings.HasPrefix(r.URL.Path, "/api/"):
		return nil
	}
	if denial := s.checkQueryProjects(r); denial != nil {
		return denial
	}
	if r.Body != nil && r.Method != http.MethodGet && r.URL.Path != "/api/tasks" && r.URL.Path != "/api/tasks/draft" {
		return s.checkBodyPaths(r)
	}
	return nil
}

// checkGatewayProject validates the X-Nexus-Project header of gateway calls.
func (s *Server) checkGatewayProject(r *http.Request) *workspaceDenial {
	project := strings.TrimSpace(r.Header.Get("X-Nexus-Project"))
	if project == "" {
		return nil
	}
	resolved, err := s.workspaces.Resolve("", project)
	if err != nil || s.workspaces.ValidateChild(resolved, ".nexus/policy.json") != nil {
		return pathDenied(project)
	}
	return nil
}

// checkQueryProjects validates project selectors in the query string. With a workspaceId, a selector is a
// path relative to that workspace; it is replaced by the daemon-side path before the handler reads it.
func (s *Server) checkQueryProjects(r *http.Request) *workspaceDenial {
	query := r.URL.Query()
	id := query.Get("workspaceId")
	for _, key := range []string{"projectPath", "project_path", "project"} {
		values := query[key]
		for i, project := range values {
			if project == "" || project == "*" {
				continue
			}
			resolved, err := s.workspaces.Resolve(id, project)
			if err != nil {
				return pathDenied(project)
			}
			values[i] = resolved
		}
	}
	if id != "" {
		query.Del("workspaceId")
		r.URL.RawQuery = query.Encode()
	}
	return nil
}

// checkBodyPaths validates the project and file fields of a JSON body and restores the body.
func (s *Server) checkBodyPaths(r *http.Request) *workspaceDenial {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return &workspaceDenial{message: "request body too large", status: http.StatusRequestEntityTooLarge}
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil
	}
	var id string
	if raw := fields["workspaceId"]; len(raw) > 0 && json.Unmarshal(raw, &id) != nil {
		return &workspaceDenial{message: "invalid workspace ID", status: http.StatusBadRequest}
	}
	project, rewritten, denial := s.resolveProjectFields(fields, id)
	if denial != nil {
		return denial
	}
	if rewritten {
		delete(fields, "workspaceId")
		body, _ = json.Marshal(fields) // fields came from valid JSON
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
	}
	for _, key := range []string{"filePath", "claudeMDPath", "targetFile"} {
		var file string
		if raw := fields[key]; len(raw) == 0 || json.Unmarshal(raw, &file) != nil || file == "" {
			continue
		}
		if denial := s.checkBodyFile(r, project, key, file); denial != nil {
			return denial
		}
	}
	return nil
}

// resolveProjectFields resolves every project path field of the body against the workspace, rewriting
// the field in place. It returns the last project resolved and whether a field was rewritten for a workspace ID.
func (s *Server) resolveProjectFields(fields map[string]json.RawMessage, id string) (project string, rewritten bool, denial *workspaceDenial) {
	for _, key := range []string{"projectPath", "project_path"} {
		raw := fields[key]
		if len(raw) == 0 {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil {
			return "", false, &workspaceDenial{message: "invalid project path", status: http.StatusBadRequest}
		}
		if value == "" || value == "*" {
			continue
		}
		resolved, err := s.workspaces.Resolve(id, value)
		if err != nil {
			return "", false, pathDenied(value)
		}
		project = resolved
		fields[key], _ = json.Marshal(project) // a string always encodes
		rewritten = rewritten || id != ""
	}
	return project, rewritten, nil
}

// checkBodyFile validates one file field against the resolved project.
func (s *Server) checkBodyFile(r *http.Request, project, key, file string) *workspaceDenial {
	if project == "" {
		// Updates have no projectPath; the service validates the stored task.
		if key == "targetFile" && strings.HasPrefix(r.URL.Path, "/api/tasks/") {
			return nil
		}
		return &workspaceDenial{message: "workspace project path required", status: http.StatusForbidden}
	}
	rel := file
	var relErr error
	if filepath.IsAbs(file) && key != "targetFile" {
		rel, relErr = filepath.Rel(project, file)
	}
	if relErr != nil || s.workspaces.ValidateChild(project, rel) != nil {
		return errFileNotAllowed
	}
	return nil
}

// handleListWorkspaces returns the configured workspace roots.
func (s *Server) handleListWorkspaces(w http.ResponseWriter, _ *http.Request) {
	if s.workspaces == nil {
		writeJSON(w, http.StatusOK, []domain.Workspace{})
		return
	}
	writeJSON(w, http.StatusOK, s.workspaces.List())
}

// handleProbeWorkspace compares the client nonce and checks daemon writability.
func (s *Server) handleProbeWorkspace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WorkspaceID string `json:"workspaceId"`
		NonceFile   string `json:"nonceFile"`
		Nonce       string `json:"nonce"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if s.workspaces == nil {
		writeJSONError(w, "workspace roots are not configured", http.StatusBadRequest)
		return
	}
	if err := s.workspaces.Probe(req.WorkspaceID, req.NonceFile, req.Nonce); err != nil {
		writeJSONError(w, "workspace probe failed", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, probeReply{Matched: true, Writable: true})
}

// validateTaskWorkspace resolves and validates a task before admission.
func (s *Server) validateTaskWorkspace(task *domain.Task, id string) error {
	if s.workspaces == nil {
		if id != "" {
			return fmt.Errorf("httpapi: workspace ID without configured roots")
		}
		return nil
	}
	path, err := s.workspaces.Resolve(id, task.ProjectPath)
	if err != nil {
		return fmt.Errorf("httpapi: resolve workspace: %w", err)
	}
	for _, file := range append([]string{task.TargetFile}, task.ContextFiles...) {
		if file != "" {
			if err := s.workspaces.ValidateChild(path, file); err != nil {
				return fmt.Errorf("httpapi: validate task file: %w", err)
			}
		}
	}
	task.ProjectPath = path
	return nil
}
