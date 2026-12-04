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

// workspaceMiddleware rejects project and file paths outside configured roots.
func (s *Server) workspaceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.workspaces == nil {
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			if project := strings.TrimSpace(r.Header.Get("X-Nexus-Project")); project != "" {
				resolved, err := s.workspaces.Resolve("", project)
				if err != nil {
					writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
					return
				}
				if err := s.workspaces.ValidateChild(resolved, ".nexus/policy.json"); err != nil {
					writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		for _, key := range []string{"projectPath", "project_path", "project"} {
			for _, project := range r.URL.Query()[key] {
				if project != "" && project != "*" {
					if _, err := s.workspaces.Resolve("", project); err != nil {
						writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
						return
					}
				}
			}
		}
		if r.Body != nil && r.Method != http.MethodGet && r.URL.Path != "/api/tasks" && r.URL.Path != "/api/tasks/draft" {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				writeJSONError(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			var fields map[string]json.RawMessage
			if json.Unmarshal(body, &fields) == nil {
				var project string
				for _, key := range []string{"projectPath", "project_path"} {
					if raw := fields[key]; len(raw) > 0 {
						var value string
						if json.Unmarshal(raw, &value) != nil {
							writeJSONError(w, "invalid project path", http.StatusBadRequest)
							return
						}
						if value != "" && value != "*" {
							var err error
							project, err = s.workspaces.Resolve("", value)
							if err != nil {
								writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
								return
							}
						}
					}
				}
				for _, key := range []string{"filePath", "claudeMDPath", "targetFile"} {
					var file string
					if raw := fields[key]; len(raw) == 0 || json.Unmarshal(raw, &file) != nil || file == "" {
						continue
					}
					if project == "" {
						// Updates have no projectPath; the service validates the stored task.
						if key == "targetFile" && strings.HasPrefix(r.URL.Path, "/api/tasks/") {
							continue
						}
						writeJSONError(w, "workspace project path required", http.StatusForbidden)
						return
					}
					if filepath.IsAbs(file) && key != "targetFile" {
						file, err = filepath.Rel(project, file)
						if err != nil {
							writeJSONError(w, "workspace file not allowed", http.StatusForbidden)
							return
						}
					}
					if err := s.workspaces.ValidateChild(project, file); err != nil {
						writeJSONError(w, "workspace file not allowed", http.StatusForbidden)
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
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
