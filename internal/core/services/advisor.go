package services

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/google/uuid"
)

// resolveRoleClient picks the highest-ranked provider for role on projectPath using the full
// routing pipeline (project ladder -> global default ladder -> affinity router -> quota/cooldowns).
func (o *OrchestratorService) resolveRoleClient(ctx context.Context, projectPath, role string) ports.LLMClient {
	probe := domain.Task{ProjectPath: projectPath, Role: role}
	chain, err := o.resolveProviderWithFallback(ctx, probe)
	if err != nil || len(chain) == 0 {
		return nil
	}
	chain, _ = o.routeChain(chain, probe)
	return chain[0]
}

// isCheapTier reports whether c is a local or lightweight/fast model suitable for read-only
// scouting and diff auditing without burning frontier quota.
func isCheapTier(c ports.LLMClient) bool {
	if c == nil {
		return false
	}
	modelLower := strings.ToLower(c.ActiveModel())
	return isLightweightModel(modelLower) || ResolveModelTier(c.ActiveModel(), "") == domain.ModelTierLocal
}

// extractScoutKeywords pulls up to 2 distinctive identifier-like tokens from instruction
// for deterministic SearchFiles pre-flight discovery.
func extractScoutKeywords(instruction string) []string {
	words := strings.FieldsFunc(instruction, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_'
	})
	var out []string
	seen := map[string]bool{}
	for _, w := range words {
		lw := strings.ToLower(w)
		if len(lw) < 5 || seen[lw] {
			continue
		}
		seen[lw] = true
		out = append(out, w)
		if len(out) >= 2 {
			break
		}
	}
	return out
}

// runRepoScout performs a fast read-only pre-flight map of the repository before Sonnet starts
// editing a task without pinned target/context files. Deterministic ListDir/SearchFiles runs in
// milliseconds; if a cheap Haiku/Flash/Local model is available, it compresses the raw map into
// a tight brief so the main coding model keeps a small context window.
func (o *OrchestratorService) runRepoScout(ctx context.Context, task domain.Task) string {
	exp, ok := o.fileWriter.(ports.ProjectExplorer)
	if !ok || strings.TrimSpace(task.TargetFile) != "" || len(task.ContextFiles) > 0 {
		return ""
	}
	entries, err := exp.ListDir(task.ProjectPath, ".")
	if err != nil || len(entries) == 0 {
		return ""
	}
	var raw strings.Builder
	raw.WriteString("Top-level entries: ")
	raw.WriteString(strings.Join(entries, ", "))
	for _, kw := range extractScoutKeywords(task.Instruction) {
		if hits, sErr := exp.SearchFiles(task.ProjectPath, kw); sErr == nil && len(hits) > 0 {
			if len(hits) > 8 {
				hits = hits[:8]
			}
			fmt.Fprintf(&raw, "\nMatches for %q:\n%s", kw, strings.Join(hits, "\n"))
		}
	}
	deterministic := truncateObservation(raw.String())
	scout := o.resolveRoleClient(ctx, task.ProjectPath, "scout")
	if !isCheapTier(scout) {
		return deterministic
	}
	reply, chatErr := scout.Chat(ctx, []domain.Message{
		{Role: domain.RoleSystem, Content: "You are a fast read-only repository scout. In <= 120 words, list only the files and call sites relevant to the task."},
		{Role: domain.RoleUser, Content: fmt.Sprintf("Task: %s\n\nRepository scan:\n%s", task.Instruction, deterministic)},
	})
	if chatErr != nil || strings.TrimSpace(reply) == "" {
		return deterministic
	}
	return strings.TrimSpace(reply)
}

// consultAdvisor implements Opus Moment #2 ("Attack the Premise"): when the exact same
// verification error appears twice, it asks the frontier advisor (role="advisor") to state and
// challenge the shared assumption behind both failed attempts and provide a concrete fix strategy.
func (o *OrchestratorService) consultAdvisor(ctx context.Context, task domain.Task, repeatedErr string, written []string, failedAttempts []string) string {
	advisor := o.resolveRoleClient(ctx, task.ProjectPath, "advisor")
	if advisor == nil {
		return ""
	}
	o.appendTaskLog(task.ID, fmt.Sprintf("advisor [%s/%s] consulted after repeated verification error", advisor.ProviderName(), advisor.ActiveModel()))
	attemptsBlock := ""
	if len(failedAttempts) > 0 {
		attemptsBlock = "\n\nPrevious failed attempts:\n- " + strings.Join(failedAttempts, "\n- ")
	}
	reply, err := advisor.Chat(ctx, []domain.Message{
		{Role: domain.RoleSystem, Content: "You are a principal engineering advisor applying Attack the Premise. Two fixes failed the same check. In <= 150 words: (1) name the shared flawed premise both attempts assumed, (2) explain how to falsify it, and (3) give a concrete alternative fix strategy. Do not rewrite entire files."},
		{Role: domain.RoleUser, Content: fmt.Sprintf("Task: %s\nFiles edited: %s%s\n\nRepeated failure output:\n%s", task.Instruction, strings.Join(written, ", "), attemptsBlock, truncateObservation(repeatedErr))},
	})
	if err != nil {
		return ""
	}
	return strings.TrimSpace(reply)
}

// runGit executes a git command inside dir and returns trimmed combined output.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// runInThrowawayWorktree runs fn against a detached git worktree rooted at HEAD and always
// removes the worktree on return so the active working branch is never modified.
func runInThrowawayWorktree(ctx context.Context, projectPath string, fn func(worktreeDir string) error) error {
	if _, err := runGit(ctx, projectPath, "rev-parse", "--is-inside-work-tree"); err != nil {
		return err
	}
	tmp := filepath.Join(os.TempDir(), "nexus-audit-wt-"+uuid.NewString())
	if out, err := runGit(ctx, projectPath, "worktree", "add", "--detach", tmp, "HEAD"); err != nil {
		return fmt.Errorf("git worktree add: %w (%s)", err, out)
	}
	defer func() {
		_, _ = runGit(context.Background(), projectPath, "worktree", "remove", "--force", tmp)
		_ = os.RemoveAll(tmp)
	}()
	return fn(filepath.Clean(tmp))
}

// auditProjectDiff inspects git diff for projectPath and, when a cheap Haiku/Flash/Local auditor
// is available, synthesizes a concise diff audit summary. Returns ("", false) when there is no
// git repository or no diff to review.
func (o *OrchestratorService) auditProjectDiff(ctx context.Context, projectPath string, state *autoRunState) (string, bool) {
	status, err := runGit(ctx, projectPath, "status", "--short")
	if err != nil {
		return "", false
	}
	diff, _ := runGit(ctx, projectPath, "diff")
	if status == "" && diff == "" {
		return "", false
	}
	raw := truncateObservation(fmt.Sprintf("Changed files:\n%s\n\nDiff:\n%s", status, diff))
	auditor := o.resolveRoleClient(ctx, projectPath, "auditor")
	if !isCheapTier(auditor) {
		return raw, true
	}
	if state != nil {
		state.update(func(r *domain.AutoModeRun) {
			r.ActiveRole = "auditor"
			r.ProviderName = auditor.ProviderName()
			r.ModelID = auditor.ActiveModel()
		})
	}
	summary, chatErr := auditor.Chat(ctx, []domain.Message{
		{Role: domain.RoleSystem, Content: "You are a concise diff auditor. Summarize the behavioral changes, risks, and edge cases in <= 150 words."},
		{Role: domain.RoleUser, Content: raw},
	})
	if chatErr != nil || strings.TrimSpace(summary) == "" {
		return raw, true
	}
	return strings.TrimSpace(summary), true
}

// reviewDiffWithAdvisor implements Opus Moment #3: before Auto-Mode calls a run done, the
// frontier reviewer (role="reviewer") signs off on the synthesized diff or returns a concrete
// REVISE instruction for Sonnet to fix.
func (o *OrchestratorService) reviewDiffWithAdvisor(ctx context.Context, state *autoRunState, req domain.AutoModeRequest, diffSummary string) string {
	reviewer := o.resolveRoleClient(ctx, req.ProjectPath, "reviewer")
	if reviewer == nil {
		return ""
	}
	if state != nil {
		state.update(func(r *domain.AutoModeRun) {
			r.ActiveRole = "reviewer"
			r.ProviderName = reviewer.ProviderName()
			r.ModelID = reviewer.ActiveModel()
		})
	}
	reply, err := reviewer.Chat(ctx, []domain.Message{
		{Role: domain.RoleSystem, Content: "You are the final sign-off advisor. Reply ONLY with 'APPROVE' if the diff cleanly satisfies the goal, or 'REVISE: <concise concrete fix>' if a critical bug or missing requirement remains."},
		{Role: domain.RoleUser, Content: fmt.Sprintf("Goal: %s\n\nDiff audit:\n%s", req.Goal, diffSummary)},
	})
	if err != nil {
		return ""
	}
	trimmed := strings.TrimSpace(reply)
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "REVISE:") {
		return strings.TrimSpace(trimmed[len("REVISE:"):])
	}
	return ""
}
