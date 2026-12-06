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

	byKind := groupByKindSorted(entries)
	resp := domain.ContextResponse{
		ProjectPath: filepath.Clean(q.ProjectPath),
		TokenBudget: q.MaxTokens,
		Sections:    []domain.ContextSection{},
	}
	focus := strings.ToLower(q.FocusArea)
	for _, kind := range kindPriority {
		for _, e := range byKind[kind] {
			if !matchesFocus(kind, e.Topic, focus) {
				continue
			}
			if resp.TokensUsed+e.TokenCount > q.MaxTokens {
				resp.Truncated = true
				break
			}
			addEntrySection(&resp, kind, e)
		}
		if resp.Truncated {
			break
		}
	}
	return resp, nil
}

// sectionOf turns a knowledge entry into a context section.
func sectionOf(e domain.ProjectKnowledge) domain.ContextSection {
	return domain.ContextSection{
		ProjectPath: e.ProjectPath,
		Kind:        e.Kind,
		Topic:       e.Topic,
		Content:     e.Content,
		Tokens:      e.TokenCount,
	}
}

// cleanKnowledgePath cleans a project path, leaving the "all projects" markers as they are.
func cleanKnowledgePath(p string) string {
	if p != "" && p != "*" && p != "all" {
		return filepath.Clean(p)
	}
	return p
}

// groupByKindSorted groups entries by kind, each group with the most relevant entry first.
func groupByKindSorted(entries []domain.ProjectKnowledge) map[domain.KnowledgeKind][]domain.ProjectKnowledge {
	byKind := make(map[domain.KnowledgeKind][]domain.ProjectKnowledge)
	for _, e := range entries {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}
	for k := range byKind {
		sort.Slice(byKind[k], func(i, j int) bool {
			return byKind[k][i].RelevanceScore > byKind[k][j].RelevanceScore
		})
	}
	return byKind
}

// matchesFocus reports whether an entry passes the focus filter. Only convention and file-map
// entries are filtered, by whether their topic contains the (lower-cased) focus area.
func matchesFocus(kind domain.KnowledgeKind, topic, focus string) bool {
	if focus == "" || focus == "all" {
		return true
	}
	if kind != domain.KnowledgeConvention && kind != domain.KnowledgeFileMap {
		return true
	}
	return strings.Contains(strings.ToLower(topic), focus)
}

// addEntrySection appends an entry to the response as a section and counts its tokens; the content of
// a file-map entry is also offered as a suggested file.
func addEntrySection(resp *domain.ContextResponse, kind domain.KnowledgeKind, e domain.ProjectKnowledge) {
	resp.Sections = append(resp.Sections, sectionOf(e))
	resp.TokensUsed += e.TokenCount
	if kind == domain.KnowledgeFileMap {
		resp.SuggestedFiles = append(resp.SuggestedFiles, e.Content)
	}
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

// searchLimits reads the caller's third argument: a value of 1 to 20 is an item count, anything else
// a token budget (400 when not positive). It returns the item limit (0 for none) and the token budget.
func searchLimits(maxTokens int) (itemLimit, budget int) {
	switch {
	case maxTokens > 0 && maxTokens <= 20:
		return maxTokens, 0
	case maxTokens <= 0:
		return 0, 400
	default:
		return 0, maxTokens
	}
}

// hybridSearch runs the full-text search and, when an embedder is configured, fuses it with the vector
// search. A failing embedder or vector search leaves the full-text result as it is.
func (b *BrainServiceImpl) hybridSearch(ctx context.Context, path, query string, count int) ([]domain.ProjectKnowledge, error) {
	entries, err := b.repo.SearchFTS(ctx, path, query, count)
	if err != nil || b.embedder == nil {
		return entries, err
	}
	emb, err := b.embedder.Embed(ctx, query)
	if err != nil || len(emb) == 0 {
		return entries, nil
	}
	if vec, err := b.repo.SearchVector(ctx, path, emb, count); err == nil && len(vec) > 0 {
		return FuseRRF(entries, vec, count), nil
	}
	return entries, nil
}

// SearchKnowledge performs BM25 search and returns ContextSection slices within budget.
func (b *BrainServiceImpl) SearchKnowledge(ctx context.Context, projectPath, query string, maxTokens int) ([]domain.ContextSection, error) {
	itemLimit, maxTokens := searchLimits(maxTokens)
	// itemLimit is at most 20, so a fixed fetch of 20 always covers it.
	const fetchCount = 20
	entries, err := b.hybridSearch(ctx, cleanKnowledgePath(projectPath), query, fetchCount)
	if err != nil {
		return nil, fmt.Errorf("brain_service: search knowledge: %w", err)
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
		sections = append(sections, sectionOf(e))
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
