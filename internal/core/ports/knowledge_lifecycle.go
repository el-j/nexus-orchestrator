package ports

import (
	"context"

	"nexus-orchestrator/internal/core/domain"
)

// KnowledgeLifecycle manages how long knowledge lives and where it came from: exporting a project's
// knowledge, deleting it by filter, and refreshing it from the files it was read from.
type KnowledgeLifecycle interface {
	// ExportKnowledge returns every entry of the project with its provenance and a content hash.
	ExportKnowledge(ctx context.Context, projectPath string) (domain.KnowledgeExport, error)
	// PurgeKnowledge deletes the entries the filter selects and says how many it deleted.
	PurgeKnowledge(ctx context.Context, purge domain.KnowledgePurge) (domain.KnowledgePurgeResult, error)
	// RefreshKnowledge re-reads the files the project's knowledge came from. With dryRun it only reports.
	RefreshKnowledge(ctx context.Context, projectPath string, dryRun bool) (domain.KnowledgeRefresh, error)
}
