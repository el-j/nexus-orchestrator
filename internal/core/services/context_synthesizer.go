package services

import (
	"context"
	"fmt"
	"strings"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// ContextSynthesizer dynamically formats and sizes knowledge context for specific model tiers and token budgets.
type ContextSynthesizer struct {
	repo       ports.ProjectKnowledgeRepository
	workspaces ports.WorkspacePolicy
}

// NewContextSynthesizer creates a new ContextSynthesizer backed by the given repository.
func NewContextSynthesizer(repo ports.ProjectKnowledgeRepository) *ContextSynthesizer {
	return &ContextSynthesizer{repo: repo}
}

// currentFrontierFamilies are the families of today's large cloud models that the older keyword list
// does not know; the names are matched as substrings of the lower-case model id.
var currentFrontierFamilies = []string{"fable", "gpt-5", "gpt-6", "codex", "grok", "kimi-k", "gemini-3", "gemini-4"}

// isLightweightModel reports whether a lower-case model id names a small, fast model (haiku, flash, mini,
// nano, lite or a "low" effort variant): good for routine work, not the first choice for real work.
func isLightweightModel(lower string) bool {
	for _, tok := range strings.FieldsFunc(lower, func(r rune) bool { return r == '-' || r == '.' || r == '/' || r == ':' || r == '_' }) {
		switch tok {
		case "haiku", "flash", "mini", "nano", "lite", "low":
			return true
		}
	}
	return false
}

// ResolveModelTier determines the model capability/cost tier from a model identifier or requested tier.
func ResolveModelTier(modelID string, requestedTier domain.ModelTier) domain.ModelTier {
	if requestedTier.IsValid() {
		return requestedTier
	}
	lower := strings.ToLower(strings.TrimSpace(modelID))
	if lower == "" {
		return domain.ModelTierStandard
	}

	frontierKeywords := []string{
		"opus", "sonnet", "gpt-4", "o1-", "o3-",
		"gemini-1.5-pro", "gemini-2.0-flash-thinking", "claude-3-7", "claude-3-5", "claude-3-opus",
	}
	for _, kw := range frontierKeywords {
		if strings.Contains(lower, kw) {
			return domain.ModelTierFrontier
		}
	}

	if isLightweightModel(lower) {
		return domain.ModelTierStandard
	}
	for _, kw := range currentFrontierFamilies {
		if strings.Contains(lower, kw) {
			return domain.ModelTierFrontier
		}
	}

	if domain.LookupBuiltInProfile(lower) != nil {
		return domain.ModelTierLocal
	}

	localKeywords := []string{
		"ollama", "lmstudio", "localai", "vllm", "llama",
		"qwen", "codestral", "mistral", "phi", "gemma", "deepseek",
	}
	for _, kw := range localKeywords {
		if strings.Contains(lower, kw) {
			return domain.ModelTierLocal
		}
	}

	return domain.ModelTierStandard
}

// CalculateTokenBudget computes the dynamic context budget based on model tier, context window, and project policy.
func CalculateTokenBudget(modelID string, requestedBudget int, projectPath string) int {
	return calculateTokenBudget(modelID, requestedBudget, projectPath, nil)
}

// calculateTokenBudget optionally reads the policy through a confined workspace.
func calculateTokenBudget(modelID string, requestedBudget int, projectPath string, workspaces ports.WorkspacePolicy) int {
	tier := ResolveModelTier(modelID, "")
	budget := requestedBudget
	if budget <= 0 {
		switch tier {
		case domain.ModelTierFrontier:
			budget = 350
		case domain.ModelTierLocal:
			budget = 1200
		default:
			budget = 600
		}
	}

	if modelID != "" {
		profile := domain.LookupBuiltInProfile(modelID)
		if profile != nil && profile.ContextWindow > 0 {
			maxHeadroom := profile.ContextWindow / 4
			if budget > maxHeadroom {
				budget = maxHeadroom
			}
		}
	}

	if projectPath != "" {
		policy, _, _ := loadWorkspacePolicy(workspaces, projectPath)
		if policy.ContextBudget > 0 && budget > policy.ContextBudget {
			budget = policy.ContextBudget
		}
	}

	if budget < 50 {
		budget = 50
	}
	return budget
}

var fillerPrefixes = []string{
	"in order to ", "it is important that ", "it is important to remember that ",
	"please ensure that ", "remember that ", "please note that ", "this file is responsible for ",
}

// frontierBulletPrefix is the marker a frontier-tier line gets when it is not already a bullet.
var frontierBulletPrefix = map[domain.KnowledgeKind]string{
	domain.KnowledgeConvention:   "* INVARIANT: ",
	domain.KnowledgeLearning:     "* AVOID: ",
	domain.KnowledgeArchitecture: "* ARCH: ",
}

// localTierHeading is the heading a local-tier section starts with, per kind of knowledge.
var localTierHeading = map[domain.KnowledgeKind]string{
	domain.KnowledgeConvention:   "[CONVENTION GUIDELINES & STEP-BY-STEP RULES]:\n",
	domain.KnowledgeArchitecture: "[ARCHITECTURE SPECIFICATION & CONTRACTS]:\n",
	domain.KnowledgeLearning:     "[KNOWN PITFALLS & MITIGATION STRATEGIES]:\n",
	domain.KnowledgeFileMap:      "[PROJECT STRUCTURE & FILE DISPATCH MAP]:\n",
}

// stripFiller removes one leading filler phrase ("please note that ...") from a line.
func stripFiller(line string) string {
	lower := strings.ToLower(line)
	for _, filler := range fillerPrefixes {
		if strings.HasPrefix(lower, filler) {
			return line[len(filler):]
		}
	}
	return line
}

// frontierLine tightens one line for a frontier model: filler removed, and anything that is not a
// heading, a code fence or a bullet turned into a bullet that says what kind of fact it is.
func frontierLine(kind domain.KnowledgeKind, line string) string {
	line = stripFiller(line)
	if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "```") {
		return line
	}
	if strings.HasPrefix(line, "*") || strings.HasPrefix(line, "-") {
		return line
	}
	prefix, ok := frontierBulletPrefix[kind]
	if !ok {
		prefix = "* "
	}
	return prefix + line
}

// tailorFrontier rewrites the content line by line for a frontier model and reports the tokens saved.
func tailorFrontier(kind domain.KnowledgeKind, content string, origTokens int) (string, int) {
	var out []string
	for _, raw := range strings.Split(content, "\n") {
		if trimmed := strings.TrimSpace(raw); trimmed != "" {
			out = append(out, frontierLine(kind, trimmed))
		}
	}
	tailored := strings.Join(out, "\n")
	return tailored, max(origTokens-estimateStringTokens(tailored), 0)
}

// TailorContent adjusts the density and format of knowledge content according to the target model tier.
func TailorContent(kind domain.KnowledgeKind, content string, tier domain.ModelTier) (string, int) {
	switch tier {
	case domain.ModelTierFrontier:
		return tailorFrontier(kind, content, estimateStringTokens(content))
	case domain.ModelTierLocal:
		heading, ok := localTierHeading[kind]
		if !ok {
			heading = "[REFERENCE CONTEXT]:\n"
		}
		return heading + content, 0
	default:
		return content, 0
	}
}

// TailorSection applies model-tier transformations to a single context section.
func TailorSection(sec domain.ContextSection, tier domain.ModelTier) (domain.ContextSection, int) {
	tailored, saved := TailorContent(sec.Kind, sec.Content, tier)
	sec.Content = tailored
	sec.Tokens = estimateStringTokens(tailored)
	return sec, saved
}

// SynthesizeSections filters and tailors a slice of context sections within the token budget.
func SynthesizeSections(sections []domain.ContextSection, tier domain.ModelTier, budget int) ([]domain.ContextSection, int, int, bool) {
	var result []domain.ContextSection
	tokensUsed := 0
	tokensSaved := 0
	truncated := false

	for _, sec := range sections {
		tailored, saved := TailorSection(sec, tier)
		if tokensUsed+tailored.Tokens > budget {
			truncated = true
			break
		}
		result = append(result, tailored)
		tokensUsed += tailored.Tokens
		tokensSaved += saved
	}
	return result, tokensUsed, tokensSaved, truncated
}

// fetchEntries loads the knowledge a query draws on: the best matches for its question, or everything
// the project knows when there is no question.
func (s *ContextSynthesizer) fetchEntries(ctx context.Context, q domain.ContextQuery, cleanPath string) ([]domain.ProjectKnowledge, error) {
	if q.Question == "" {
		return s.repo.GetByProject(ctx, cleanPath)
	}
	ftsPath := cleanPath
	if ftsPath == "" {
		ftsPath = "*"
	}
	return s.repo.SearchFTS(ctx, ftsPath, q.Question, 20)
}

// Synthesize assembles a tailored ContextResponse according to the query's model tier and budget.
func (s *ContextSynthesizer) Synthesize(ctx context.Context, q domain.ContextQuery) (domain.ContextResponse, error) {
	tier := ResolveModelTier(q.ModelID, q.ModelTier)
	budget := calculateTokenBudget(q.ModelID, q.MaxTokens, q.ProjectPath, s.workspaces)

	cleanPath := cleanKnowledgePath(q.ProjectPath)
	entries, err := s.fetchEntries(ctx, q, cleanPath)
	if err != nil {
		return domain.ContextResponse{}, fmt.Errorf("context_synthesizer: fetch entries: %w", err)
	}

	resp := domain.ContextResponse{
		ProjectPath: cleanPath,
		TokenBudget: budget,
		ModelTier:   tier,
		Sections:    []domain.ContextSection{},
	}
	byKind := groupByKindSorted(entries)
	focus := strings.ToLower(q.FocusArea)
	var rawSections []domain.ContextSection
	for _, kind := range kindPriority {
		for _, e := range byKind[kind] {
			if !matchesFocus(kind, e.Topic, focus) {
				continue
			}
			rawSections = append(rawSections, sectionOf(e))
			if kind == domain.KnowledgeFileMap {
				resp.SuggestedFiles = append(resp.SuggestedFiles, e.Content)
			}
		}
	}

	tailoredSections, tokensUsed, tokensSaved, truncated := SynthesizeSections(rawSections, tier, budget)
	resp.Sections = tailoredSections
	resp.TokensUsed = tokensUsed
	resp.TokensSaved = tokensSaved
	resp.Truncated = truncated

	return resp, nil
}
