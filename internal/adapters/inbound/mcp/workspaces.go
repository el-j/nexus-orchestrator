package mcp

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"nexus-orchestrator/internal/core/domain"
)

// workspaceToolDefs describes workspace discovery.
func workspaceToolDefs() []toolDef {
	return []toolDef{{
		Name:        "list_workspaces",
		Description: "List configured workspace roots and their stable IDs.",
		InputSchema: inputSchema{Type: "object", Properties: map[string]property{}},
	}}
}

// toolListWorkspaces returns the configured workspace roots.
func (s *Server) toolListWorkspaces() (callToolResult, error) {
	list := []domain.Workspace{}
	if s.workspaces != nil {
		list = s.workspaces.List()
	}
	data, _ := json.Marshal(list) // a list of strings always encodes
	return textResult(string(data)), nil
}

// validateWorkspaceArguments validates path-bearing MCP arguments.
func (s *Server) validateWorkspaceArguments(tool string, args json.RawMessage) (json.RawMessage, error) {
	if len(args) == 0 || string(args) == "null" {
		return args, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(args, &fields); err != nil {
		return nil, fmt.Errorf("mcp: workspace arguments: %w", err)
	}
	project, err := s.resolveArgumentProject(fields)
	if err != nil {
		return nil, err
	}
	if err := s.validateArgumentFiles(tool, project, fields); err != nil {
		return nil, err
	}
	if err := s.validateContextFiles(project, fields); err != nil {
		return nil, err
	}
	data, _ := json.Marshal(fields) // fields came from valid JSON and only had strings added
	return data, nil
}

// resolveArgumentProject resolves the project argument inside its workspace and
// rewrites the field to the resolved absolute path.
func (s *Server) resolveArgumentProject(fields map[string]json.RawMessage) (string, error) {
	var project, id string
	for _, key := range []string{"projectPath", "project_path"} {
		raw, ok := fields[key]
		if !ok {
			continue
		}
		if err := json.Unmarshal(raw, &project); err != nil {
			return "", fmt.Errorf("mcp: project path: %w", err)
		}
		if project == "" || project == "*" {
			continue
		}
		if rawID := fields["workspaceId"]; len(rawID) > 0 {
			if err := json.Unmarshal(rawID, &id); err != nil {
				return "", fmt.Errorf("mcp: workspace ID: %w", err)
			}
		}
		resolved, err := s.workspaces.Resolve(id, project)
		if err != nil {
			return "", fmt.Errorf("mcp: resolve project: %w", err)
		}
		project = resolved
		fields[key], _ = json.Marshal(project)
	}
	return project, nil
}

// validateArgumentFiles checks every single-file argument against the project.
func (s *Server) validateArgumentFiles(tool, project string, fields map[string]json.RawMessage) error {
	for _, key := range []string{"targetFile", "filePath", "claudeMDPath"} {
		raw := fields[key]
		if len(raw) == 0 {
			continue
		}
		var file string
		if err := json.Unmarshal(raw, &file); err != nil {
			return fmt.Errorf("mcp: decode file path: %w", err)
		}
		if file == "" {
			continue
		}
		if project == "" || project == "*" {
			if tool == "update_task" && key == "targetFile" {
				continue
			}
			return fmt.Errorf("mcp: project path required")
		}
		rel, err := relativeToProject(project, file, key)
		if err == nil {
			err = s.workspaces.ValidateChild(project, rel)
		}
		if err != nil {
			return fmt.Errorf("mcp: validate file path: %w", err)
		}
	}
	return nil
}

// validateContextFiles checks the contextFiles list against the project.
func (s *Server) validateContextFiles(project string, fields map[string]json.RawMessage) error {
	raw := fields["contextFiles"]
	if len(raw) == 0 {
		return nil
	}
	var files []string
	if err := json.Unmarshal(raw, &files); err != nil {
		return fmt.Errorf("mcp: context files: %w", err)
	}
	for _, file := range files {
		if err := s.workspaces.ValidateChild(project, file); err != nil {
			return fmt.Errorf("mcp: context file: %w", err)
		}
	}
	return nil
}

// relativeToProject expresses an absolute file argument relative to its project; a target file
// is already relative to it.
func relativeToProject(project, file, key string) (string, error) {
	if !filepath.IsAbs(file) || key == "targetFile" {
		return file, nil
	}
	return filepath.Rel(project, file)
}

// workspaceDenial is the message for a refused workspace argument: the reason and the configured roots, so a
// caller sees what to change instead of only that the path was not allowed.
func (s *Server) workspaceDenial(reason error) string {
	roots := []string{}
	for _, ws := range s.workspaces.List() {
		roots = append(roots, ws.Path)
	}
	return fmt.Sprintf("workspace path not allowed: %v (roots: %s)", reason, strings.Join(roots, ", "))
}
