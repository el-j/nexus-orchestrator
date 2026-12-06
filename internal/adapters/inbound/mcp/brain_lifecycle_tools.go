package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// lifecycleToolDefs lists the knowledge lifecycle tools for tools/list.
func lifecycleToolDefs() []toolDef {
	project := property{Type: "string", Description: "Absolute path to the project"}
	return []toolDef{
		{
			Name:        "export_knowledge",
			Description: "Export every knowledge entry of a project with its source and a content hash",
			InputSchema: inputSchema{Type: "object", Properties: map[string]property{"projectPath": project}, Required: []string{"projectPath"}},
		},
		{
			Name:        "purge_knowledge",
			Description: "Delete the knowledge entries a filter selects (kind, source or source prefix ending in *, olderThanDays); all=true deletes every entry of the project",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath":   project,
					"kind":          {Type: "string", Description: "Only entries of this knowledge kind"},
					"source":        {Type: "string", Description: "Only entries from this source; a trailing * matches a prefix, for example file:*"},
					"olderThanDays": {Type: "integer", Description: "Only entries not updated for this many days"},
					"all":           {Type: "boolean", Description: "Delete every entry of the project; cannot be combined with a filter"},
				},
				Required: []string{"projectPath"},
			},
		},
		{
			Name:        "refresh_knowledge",
			Description: "Re-read the files a project's knowledge came from and report which are unchanged, changed, missing or failed; dryRun=true only reports. Also says whether hybrid search is enabled",
			InputSchema: inputSchema{
				Type: "object",
				Properties: map[string]property{
					"projectPath": project,
					"dryRun":      {Type: "boolean", Description: "Report without changing anything"},
				},
				Required: []string{"projectPath"},
			},
		},
	}
}

// withLifecycle is withBrainJSON for a tool served by the brain's knowledge lifecycle.
func withLifecycle[P, R any](s *Server, tool string, args json.RawMessage, call func(life ports.KnowledgeLifecycle, p P) (R, error)) (callToolResult, error) {
	return withBrainJSON(s, tool, args, func(brain ports.BrainService, p P) (R, error) {
		life, ok := brain.(ports.KnowledgeLifecycle)
		if !ok {
			var zero R
			return zero, fmt.Errorf("this brain service has no knowledge lifecycle")
		}
		return call(life, p)
	})
}

// toolExportKnowledge serves export_knowledge.
func (s *Server) toolExportKnowledge(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	return withLifecycle(s, "export_knowledge", args, func(life ports.KnowledgeLifecycle, p struct {
		ProjectPath string `json:"projectPath"`
	}) (domain.KnowledgeExport, error) {
		return life.ExportKnowledge(ctx, p.ProjectPath)
	})
}

// toolPurgeKnowledge serves purge_knowledge.
func (s *Server) toolPurgeKnowledge(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	return withLifecycle(s, "purge_knowledge", args, func(life ports.KnowledgeLifecycle, p domain.KnowledgePurge) (domain.KnowledgePurgeResult, error) {
		return life.PurgeKnowledge(ctx, p)
	})
}

// toolRefreshKnowledge serves refresh_knowledge.
func (s *Server) toolRefreshKnowledge(ctx context.Context, args json.RawMessage) (callToolResult, error) {
	return withLifecycle(s, "refresh_knowledge", args, func(life ports.KnowledgeLifecycle, p struct {
		ProjectPath string `json:"projectPath"`
		DryRun      bool   `json:"dryRun"`
	}) (domain.KnowledgeRefresh, error) {
		return life.RefreshKnowledge(ctx, p.ProjectPath, p.DryRun)
	})
}
