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
}

var (
	errPathNotAllowed = &workspaceDenial{"workspace path not allowed", http.StatusForbidden}
	errFileNotAllowed = &workspaceDenial{"workspace file not allowed", http.StatusForbidden}
)

// workspaceMiddleware rejects project and file paths outside configured roots.
func (s *Server) workspaceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if denial := s.checkWorkspaceRequest(r); denial != nil {
			writeJSONError(w, denial.message, denial.status)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// checkWorkspaceRequest applies the path-specific workspace check; nil means allowed.
func (s *Server) checkWorkspaceRequest(r *http.Request) *workspaceDenial {
	switch {
	case s.workspaces == nil:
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
		return errPathNotAllowed
	}
	return nil
}

// checkQueryProjects validates project selectors in the query string.
func (s *Server) checkQueryProjects(r *http.Request) *workspaceDenial {
	for _, key := range []string{"projectPath", "project_path", "project"} {
		for _, project := range r.URL.Query()[key] {
			if project == "" || project == "*" {
				continue
			}
			if _, err := s.workspaces.Resolve("", project); err != nil {
				return errPathNotAllowed
			}
		}
	}
	return nil
}

// checkBodyPaths validates the project and file fields of a JSON body and restores the body.
func (s *Server) checkBodyPaths(r *http.Request) *workspaceDenial {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return &workspaceDenial{"request body too large", http.StatusRequestEntityTooLarge}
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil
	}
	var project string
	for _, key := range []string{"projectPath", "project_path"} {
		raw := fields[key]
		if len(raw) == 0 {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil {
			return &workspaceDenial{"invalid project path", http.StatusBadRequest}
		}
		if value == "" || value == "*" {
			continue
		}
		if project, err = s.workspaces.Resolve("", value); err != nil {
			return errPathNotAllowed
		}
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

// checkBodyFile validates one file field against the resolved project.
func (s *Server) checkBodyFile(r *http.Request, project, key, file string) *workspaceDenial {
	if project == "" {
		// Updates have no projectPath; the service validates the stored task.
		if key == "targetFile" && strings.HasPrefix(r.URL.Path, "/api/tasks/") {
			return nil
		}
		return &workspaceDenial{"workspace project path required", http.StatusForbidden}
	}
	if filepath.IsAbs(file) && key != "targetFile" {
		rel, err := filepath.Rel(project, file)
		if err != nil {
			return errFileNotAllowed
		}
		file = rel
	}
	if s.workspaces.ValidateChild(project, file) != nil {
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
	writeJSON(w, http.StatusOK, map[string]bool{"matched": true, "writable": true})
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
