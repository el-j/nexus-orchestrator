package services

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// compile-time interface check
var _ ports.BrainService = (*BrainServiceImpl)(nil)

// BrainServiceImpl implements ports.BrainService.
type BrainServiceImpl struct {
	repo       ports.ProjectKnowledgeRepository
	taskRepo   ports.TaskRepository
	embedder   ports.EmbeddingProvider
	workspaces ports.WorkspacePolicy
}

// NewBrainService returns a BrainServiceImpl using the given repositories.
func NewBrainService(repo ports.ProjectKnowledgeRepository, taskRepo ports.TaskRepository) *BrainServiceImpl {
	return &BrainServiceImpl{repo: repo, taskRepo: taskRepo}
}

// SetEmbeddingProvider configures an optional vector embedding provider for hybrid search.
func (b *BrainServiceImpl) SetEmbeddingProvider(embedder ports.EmbeddingProvider) {
	b.embedder = embedder
}

// estimateStringTokens approximates token count using GPT-family heuristics (~4 chars/token).
func estimateStringTokens(text string) int {
	n := len(text) / 4
	if n < 1 {
		return 1
	}
	return n
}

// kindPriority defines the assembly order for GetContext.
var kindPriority = []domain.KnowledgeKind{
	domain.KnowledgeArchitecture,
	domain.KnowledgeConvention,
	domain.KnowledgeFileMap,
	domain.KnowledgeLearning,
	domain.KnowledgeGlossary,
	domain.KnowledgeTaskSummary,
}

// GetContext assembles a ContextResponse in priority order within the MaxTokens budget (default 400).
func (b *BrainServiceImpl) GetContext(ctx context.Context, q domain.ContextQuery) (domain.ContextResponse, error) {
	if q.ModelID != "" || q.ModelTier != "" {
		return (&ContextSynthesizer{repo: b.repo, workspaces: b.workspaces}).Synthesize(ctx, q)
	}
	if q.MaxTokens == 0 {
		q.MaxTokens = 400
	}
	entries, err := b.repo.GetByProject(ctx, filepath.Clean(q.ProjectPath))
	if err != nil {
		return domain.ContextResponse{}, fmt.Errorf("brain_service: get context: %w", err)
	}

	// Group by kind.
	byKind := make(map[domain.KnowledgeKind][]domain.ProjectKnowledge)
	for _, e := range entries {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}
	// Sort each group by relevance descending.
	for k := range byKind {
		sort.Slice(byKind[k], func(i, j int) bool {
			return byKind[k][i].RelevanceScore > byKind[k][j].RelevanceScore
		})
	}

	focus := strings.ToLower(q.FocusArea)
	resp := domain.ContextResponse{
		ProjectPath: filepath.Clean(q.ProjectPath),
		TokenBudget: q.MaxTokens,
		Sections:    []domain.ContextSection{},
	}

	for _, kind := range kindPriority {
		group := byKind[kind]
		for _, e := range group {
			// Filter convention and file_map by focus area when requested.
			if focus != "" && focus != "all" {
				if kind == domain.KnowledgeConvention || kind == domain.KnowledgeFileMap {
					if !strings.Contains(strings.ToLower(e.Topic), focus) {
						continue
					}
				}
			}
			if resp.TokensUsed+e.TokenCount > q.MaxTokens {
				resp.Truncated = true
				break
			}
			resp.Sections = append(resp.Sections, domain.ContextSection{
				ProjectPath: e.ProjectPath,
				Kind:        e.Kind,
				Topic:       e.Topic,
				Content:     e.Content,
				Tokens:      e.TokenCount,
			})
			resp.TokensUsed += e.TokenCount
			if kind == domain.KnowledgeFileMap {
				resp.SuggestedFiles = append(resp.SuggestedFiles, e.Content)
			}
		}
		if resp.Truncated {
			break
		}
	}
	return resp, nil
}

// GetFocusedContext uses BM25 search to assemble context relevant to a specific question.
func (b *BrainServiceImpl) GetFocusedContext(ctx context.Context, q domain.ContextQuery) (domain.ContextResponse, error) {
	if q.ModelID != "" || q.ModelTier != "" {
		return (&ContextSynthesizer{repo: b.repo, workspaces: b.workspaces}).Synthesize(ctx, q)
	}
	if q.MaxTokens == 0 {
		q.MaxTokens = 400
	}
	cleanPath := q.ProjectPath
	if cleanPath != "" && cleanPath != "*" && cleanPath != "all" {
		cleanPath = filepath.Clean(cleanPath)
	} else {
		cleanPath = "*"
	}
	entries, err := b.repo.SearchFTS(ctx, cleanPath, q.Question, 20)
	if err != nil {
		return domain.ContextResponse{}, fmt.Errorf("brain_service: focused context: %w", err)
	}
	if b.embedder != nil {
		if emb, err := b.embedder.Embed(ctx, q.Question); err == nil && len(emb) > 0 {
			if vec, err := b.repo.SearchVector(ctx, cleanPath, emb, 20); err == nil && len(vec) > 0 {
				entries = FuseRRF(entries, vec, 20)
			}
		}
	}
	resp := domain.ContextResponse{
		ProjectPath: cleanPath,
		TokenBudget: q.MaxTokens,
		Sections:    []domain.ContextSection{},
	}
	for _, e := range entries {
		if resp.TokensUsed+e.TokenCount > q.MaxTokens {
			resp.Truncated = true
			break
		}
		resp.Sections = append(resp.Sections, domain.ContextSection{
			ProjectPath: e.ProjectPath,
			Kind:        e.Kind,
			Topic:       e.Topic,
			Content:     e.Content,
			Tokens:      e.TokenCount,
		})
		resp.TokensUsed += e.TokenCount
	}
	return resp, nil
}

// SearchKnowledge performs BM25 search and returns ContextSection slices within budget.
func (b *BrainServiceImpl) SearchKnowledge(ctx context.Context, projectPath, query string, maxTokens int) ([]domain.ContextSection, error) {
	itemLimit := 0
	if maxTokens > 0 && maxTokens <= 20 {
		// Caller passed an item count limit (e.g. limit=5 or limit=10), not a token budget.
		itemLimit = maxTokens
		maxTokens = 0
	} else if maxTokens <= 0 {
		maxTokens = 400
	}
	cleanPath := projectPath
	if cleanPath != "" && cleanPath != "*" && cleanPath != "all" {
		cleanPath = filepath.Clean(cleanPath)
	}
	// itemLimit is at most 20 (see above), so a fixed fetch of 20 always covers it.
	const fetchCount = 20
	entries, err := b.repo.SearchFTS(ctx, cleanPath, query, fetchCount)
	if err != nil {
		return nil, fmt.Errorf("brain_service: search knowledge: %w", err)
	}
	if b.embedder != nil {
		if emb, err := b.embedder.Embed(ctx, query); err == nil && len(emb) > 0 {
			if vec, err := b.repo.SearchVector(ctx, cleanPath, emb, fetchCount); err == nil && len(vec) > 0 {
				entries = FuseRRF(entries, vec, fetchCount)
			}
		}
	}
	sections := []domain.ContextSection{}
	used := 0
	for _, e := range entries {
		if itemLimit > 0 && len(sections) >= itemLimit {
			break
		}
		if itemLimit == 0 && used+e.TokenCount > maxTokens && len(sections) > 0 {
			break
		}
		sections = append(sections, domain.ContextSection{
			ProjectPath: e.ProjectPath,
			Kind:        e.Kind,
			Topic:       e.Topic,
			Content:     e.Content,
			Tokens:      e.TokenCount,
		})
		used += e.TokenCount
	}
	return sections, nil
}

// GetFileMap returns file path strings from file_map knowledge entries, optionally filtered.
func (b *BrainServiceImpl) GetFileMap(ctx context.Context, projectPath, focusArea string) ([]string, error) {
	entries, err := b.repo.GetByProjectAndKind(ctx, filepath.Clean(projectPath), domain.KnowledgeFileMap)
	if err != nil {
		return nil, fmt.Errorf("brain_service: get file map: %w", err)
	}
	focus := strings.ToLower(focusArea)
	var files []string
	for _, e := range entries {
		if focus != "" && !strings.Contains(strings.ToLower(e.Topic), focus) {
			continue
		}
		files = append(files, e.Content)
	}
	return files, nil
}

// GetStatus returns the current brain status for a project.
func (b *BrainServiceImpl) GetStatus(ctx context.Context, projectPath string) (domain.BrainStatus, error) {
	return b.repo.GetStatus(ctx, filepath.Clean(projectPath))
}

// ListKnowledge returns all knowledge entries for a project, optionally filtered by kind string.
func (b *BrainServiceImpl) ListKnowledge(ctx context.Context, projectPath, kind string) ([]domain.ProjectKnowledge, error) {
	clean := filepath.Clean(projectPath)
	if kind != "" {
		return b.repo.GetByProjectAndKind(ctx, clean, domain.KnowledgeKind(kind))
	}
	return b.repo.GetByProject(ctx, clean)
}

// DeleteKnowledge removes a knowledge entry by ID.
func (b *BrainServiceImpl) DeleteKnowledge(ctx context.Context, id string) error {
	return b.repo.DeleteKnowledge(ctx, id)
}

// GetOnboardingContext returns a concise, token-budgeted Tier 0/1 onboarding summary
// for an AI agent starting a session on a project.
func (b *BrainServiceImpl) GetOnboardingContext(ctx context.Context, projectPath string, maxTokens int) (string, error) {
	return b.buildOnboarding(ctx, projectPath, maxTokens, true)
}

// GetProjectBrief is GetOnboardingContext without the workflow rules. The engine
// states the rules itself, in full and once, so the briefing must not repeat them.
func (b *BrainServiceImpl) GetProjectBrief(ctx context.Context, projectPath string, maxTokens int) (string, error) {
	return b.buildOnboarding(ctx, projectPath, maxTokens, false)
}
