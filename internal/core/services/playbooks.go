package services

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// playbookPromptGuidance returns concise workflow rules injected into planning and execution
// prompts based on the chosen AutoPlaybook.
func playbookPromptGuidance(pb domain.AutoPlaybook) string {
	switch pb {
	case domain.PlaybookBugFix:
		return "Playbook (bug-fix): Reproduce the defect with a failing test FIRST, trace the root cause to the source (no band-aid guards), fix it cleanly, and prove the test passes."
	case domain.PlaybookRefactor:
		return "Playbook (refactor): Keep external behavior identical. Check callers and blast radius before editing, split work into small verifiable units, and verify after every step."
	case domain.PlaybookInvestigate:
		return "Playbook (investigate): Read-only investigation ONLY. Map relevant files, trace call paths, cite exact file:line references, and DO NOT modify any files."
	default:
		return ""
	}
}

// modelFamilyName buckets a model ID into a coarse provider family so a multi-model review panel
// queries genuinely distinct model families instead of three versions of the same model.
func modelFamilyName(modelID string) string {
	m := strings.ToLower(modelID)
	switch {
	case strings.Contains(m, "claude") || strings.Contains(m, "opus") || strings.Contains(m, "sonnet") || strings.Contains(m, "haiku") || strings.Contains(m, "fable"):
		return "claude"
	case strings.Contains(m, "gpt") || strings.Contains(m, "codex") || strings.Contains(m, "o1") || strings.Contains(m, "o3"):
		return "openai"
	case strings.Contains(m, "gemini"):
		return "gemini"
	case strings.Contains(m, "grok"):
		return "grok"
	default:
		return m
	}
}

// selectReviewPanel picks up to maxMembers highest-ranked reviewers from distinct model families.
func (o *OrchestratorService) selectReviewPanel(ctx context.Context, projectPath string, maxMembers int) []ports.LLMClient {
	probe := domain.Task{ProjectPath: projectPath, Role: "reviewer"}
	chain, err := o.resolveProviderWithFallback(ctx, probe)
	if err != nil || len(chain) == 0 {
		return nil
	}
	chain, _ = o.routeChain(chain, probe)
	var panel []ports.LLMClient
	seen := map[string]bool{}
	for _, c := range chain {
		fam := modelFamilyName(c.ActiveModel())
		if seen[fam] {
			continue
		}
		seen[fam] = true
		panel = append(panel, c)
		if len(panel) >= maxMembers {
			break
		}
	}
	return panel
}

// reviewDiffWithPanel fans out final diff review to up to 3 distinct model families in parallel
// and merges any REVISE findings attributed by model so cross-family blind spots are caught.
func (o *OrchestratorService) reviewDiffWithPanel(ctx context.Context, state *autoRunState, req domain.AutoModeRequest, diffSummary string) string {
	panel := o.selectReviewPanel(ctx, req.ProjectPath, 3)
	if len(panel) == 0 {
		return ""
	}
	if state != nil {
		names := make([]string, len(panel))
		for i, c := range panel {
			names[i] = c.ActiveModel()
		}
		state.update(func(r *domain.AutoModeRun) {
			r.ActiveRole = "review-panel"
			r.ProviderName = fmt.Sprintf("panel (%d models)", len(panel))
			r.ModelID = strings.Join(names, ", ")
		})
	}
	findings := make([]string, len(panel))
	var wg sync.WaitGroup
	for i, member := range panel {
		wg.Add(1)
		go func(idx int, c ports.LLMClient) {
			defer wg.Done()
			reply, err := c.Chat(ctx, []domain.Message{
				{Role: domain.RoleSystem, Content: "You are a member of a multi-model final review panel. Reply ONLY with 'APPROVE' if the diff cleanly satisfies the goal, or 'REVISE: <concise concrete fix>' if a critical bug or missing requirement remains."},
				{Role: domain.RoleUser, Content: fmt.Sprintf("Goal: %s\n\nDiff audit:\n%s", req.Goal, diffSummary)},
			})
			if err != nil {
				return
			}
			trimmed := strings.TrimSpace(reply)
			if strings.HasPrefix(strings.ToUpper(trimmed), "REVISE:") {
				note := strings.TrimSpace(trimmed[len("REVISE:"):])
				if note != "" {
					findings[idx] = fmt.Sprintf("[%s] %s", c.ActiveModel(), note)
				}
			}
		}(i, member)
	}
	wg.Wait()
	var merged []string
	for _, f := range findings {
		if f != "" {
			merged = append(merged, f)
		}
	}
	return strings.Join(merged, "; ")
}
