package main

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"time"
)

// activityQuerier is satisfied by both *services.ActivityService (embedded mode)
// and *httpapi_client.Client (attached-daemon mode).
type activityQuerier interface {
	GetRecentActivities(ctx context.Context, f domain.ActivityFilter) ([]domain.AIActivity, error)
	GetTimeline(ctx context.Context, since time.Time, limit int) ([]domain.AIActivity, error)
}

// withActivityService injects an ActivityService into the App for observatory bindings.
func (a *App) withActivityService(svc activityQuerier) *App {
	a.activitySvc = svc
	return a
}

// withBrainService injects a BrainService into the App for project knowledge intelligence.
func (a *App) withBrainService(svc ports.BrainService) *App {
	a.brainSvc = svc
	return a
}

// IngestKnowledge processes a markdown file to be added to the project's brain.
func (a *App) IngestKnowledge(projectPath, filePath string) (int, error) {
	if a.brainSvc == nil {
		return 0, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.IngestFromFile(context.Background(), projectPath, filePath)
}

// IngestContent adds markdown supplied by the UI (the contents of a file picked
// in the window, which has no readable path) to the project's brain. name is only
// used as a label for the source.
func (a *App) IngestContent(projectPath, name, content string) (int, error) {
	if a.brainSvc == nil {
		return 0, fmt.Errorf("brain service not available")
	}
	ci, ok := a.brainSvc.(interface {
		IngestContent(ctx context.Context, projectPath, name, content string) (int, error)
	})
	if !ok {
		return 0, fmt.Errorf("brain service cannot ingest uploaded content")
	}
	return ci.IngestContent(context.Background(), projectPath, name, content)
}

// GetBrainStatus retrieves the state of the project knowledge store.
func (a *App) GetBrainStatus(projectPath string) (domain.BrainStatus, error) {
	if a.brainSvc == nil {
		return domain.BrainStatus{}, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.GetStatus(context.Background(), projectPath)
}

// GetProjectContext fetches top-level context for the project footprint.
func (a *App) GetProjectContext(projectPath string, maxTokens int) (domain.ContextResponse, error) {
	if a.brainSvc == nil {
		return domain.ContextResponse{}, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.GetContext(context.Background(), domain.ContextQuery{
		ProjectPath: projectPath,
		MaxTokens:   maxTokens,
	})
}

// GetFocusedContext searches the brain context relative to a specific reasoning query.
func (a *App) GetFocusedContext(projectPath, question string, maxTokens int) (domain.ContextResponse, error) {
	if a.brainSvc == nil {
		return domain.ContextResponse{}, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.GetFocusedContext(context.Background(), domain.ContextQuery{
		ProjectPath: projectPath,
		Question:    question,
		MaxTokens:   maxTokens,
	})
}

// SearchKnowledge allows full text search on the sqlite index store.
func (a *App) SearchKnowledge(projectPath, query string, limit int) ([]domain.ContextSection, error) {
	if a.brainSvc == nil {
		return nil, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.SearchKnowledge(context.Background(), projectPath, query, limit)
}

// InitProject initialises the project brain, optionally seeding from a CLAUDE.md file.
func (a *App) InitProject(projectPath, claudeMDPath string) (domain.BrainStatus, error) {
	if a.brainSvc == nil {
		return domain.BrainStatus{}, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.InitProject(context.Background(), projectPath, claudeMDPath)
}

// ListKnowledge returns all knowledge entries for a project, optionally filtered by kind.
func (a *App) ListKnowledge(projectPath, kind string) ([]domain.ProjectKnowledge, error) {
	if a.brainSvc == nil {
		return nil, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.ListKnowledge(context.Background(), projectPath, kind)
}

// DeleteKnowledge removes a knowledge entry by ID.
func (a *App) DeleteKnowledge(id string) error {
	if a.brainSvc == nil {
		return fmt.Errorf("brain service not available")
	}
	return a.brainSvc.DeleteKnowledge(context.Background(), id)
}

// GetFileMap returns the ordered list of file paths from file_map knowledge entries.
func (a *App) GetFileMap(projectPath, focusArea string) ([]string, error) {
	if a.brainSvc == nil {
		return nil, fmt.Errorf("brain service not available")
	}
	return a.brainSvc.GetFileMap(context.Background(), projectPath, focusArea)
}

// GetRecentActivities returns recent AI activities for the observatory dashboard.
func (a *App) GetRecentActivities(agentName, projectPath, activityType, sinceRFC3339 string, limit int) ([]domain.AIActivity, error) {
	if a.activitySvc == nil {
		return nil, fmt.Errorf("app: activity service not available")
	}
	f := domain.ActivityFilter{
		AgentName:   agentName,
		ProjectPath: projectPath,
	}
	if activityType != "" {
		f.Type = domain.ActivityType(activityType)
	}
	if sinceRFC3339 != "" {
		if t, err := time.Parse(time.RFC3339, sinceRFC3339); err == nil {
			f.Since = t
		}
	}
	if limit > 0 {
		f.Limit = limit
	}
	return a.activitySvc.GetRecentActivities(context.Background(), f)
}

// GetActivityTimeline returns a cross-agent chronological activity feed.
func (a *App) GetActivityTimeline(sinceRFC3339 string, limit int) ([]domain.AIActivity, error) {
	if a.activitySvc == nil {
		return nil, fmt.Errorf("app: activity service not available")
	}
	since := time.Now().Add(-24 * time.Hour)
	if sinceRFC3339 != "" {
		if t, err := time.Parse(time.RFC3339, sinceRFC3339); err == nil {
			since = t
		}
	}
	if limit == 0 {
		limit = 100
	}
	return a.activitySvc.GetTimeline(context.Background(), since, limit)
}

// ExportKnowledge returns every knowledge entry of a project with its source and a content hash.
func (a *App) ExportKnowledge(projectPath string) (domain.KnowledgeExport, error) {
	life, err := a.knowledgeLifecycle()
	if err != nil {
		return domain.KnowledgeExport{}, err
	}
	return life.ExportKnowledge(context.Background(), projectPath)
}

// PurgeKnowledge deletes the knowledge entries a filter selects.
func (a *App) PurgeKnowledge(purge domain.KnowledgePurge) (domain.KnowledgePurgeResult, error) {
	life, err := a.knowledgeLifecycle()
	if err != nil {
		return domain.KnowledgePurgeResult{}, err
	}
	return life.PurgeKnowledge(context.Background(), purge)
}

// RefreshKnowledge re-reads the files a project's knowledge came from; with dryRun it only reports.
func (a *App) RefreshKnowledge(projectPath string, dryRun bool) (domain.KnowledgeRefresh, error) {
	life, err := a.knowledgeLifecycle()
	if err != nil {
		return domain.KnowledgeRefresh{}, err
	}
	return life.RefreshKnowledge(context.Background(), projectPath, dryRun)
}

// knowledgeLifecycle returns the brain's lifecycle operations, or says why there are none.
func (a *App) knowledgeLifecycle() (ports.KnowledgeLifecycle, error) {
	if a.brainSvc == nil {
		return nil, fmt.Errorf("brain service not available")
	}
	life, ok := a.brainSvc.(ports.KnowledgeLifecycle)
	if !ok {
		return nil, fmt.Errorf("brain service not available: it has no knowledge lifecycle")
	}
	return life, nil
}
