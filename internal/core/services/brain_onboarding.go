package services

import (
	"context"
	"encoding/json"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"os"
	"path/filepath"
	"strings"
)

// buildOnboarding writes the onboarding text of a project within a token budget; withRules adds the
// project's policy.
func (b *BrainServiceImpl) buildOnboarding(ctx context.Context, projectPath string, maxTokens int, withRules bool) (string, error) {
	if maxTokens <= 0 {
		maxTokens = 800
	}
	clean := filepath.Clean(projectPath)
	var policy domain.ProjectPolicy
	var hasPolicy bool
	var policyErr error
	var projectRoot *os.Root
	if b.workspaces != nil {
		var err error
		projectRoot, err = openPolicyProject(b.workspaces, clean)
		if err != nil {
			return "", fmt.Errorf("brain_service: onboarding policy: %w", err)
		}
		defer func() { _ = projectRoot.Close() }()
		policy, hasPolicy, policyErr = loadProjectPolicyRoot(projectRoot)
		paths := []string{".claude"}
		if hasPolicy && policy.PlanFiles != nil {
			paths = append(paths, normalizePlanFolders(policy.PlanFiles.Plans)...)
			paths = append(paths, normalizePlanFolders(policy.PlanFiles.Tasks)...)
		}
		for _, path := range paths {
			if err := b.workspaces.ValidateChild(clean, filepath.FromSlash(path)); err != nil {
				return "", fmt.Errorf("brain_service: onboarding path: %w", err)
			}
		}
	} else {
		policy, hasPolicy, policyErr = LoadProjectPolicy(clean)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "# Project Onboarding: %s\n\n", filepath.Base(clean))
	fmt.Fprintf(&sb, "**Path:** `%s`\n", clean)
	var stackParts []string
	if projectRoot != nil {
		stackParts = detectStackRoot(projectRoot)
	} else {
		stackParts = detectStack(clean)
	}
	stackStr := "Generic"
	if len(stackParts) > 0 {
		stackStr = strings.Join(stackParts, ", ")
	}
	fmt.Fprintf(&sb, "**Stack:** %s\n\n", stackStr)

	b.writeDevelopmentState(&sb, ctx, clean, withRules, policy, hasPolicy && policyErr == nil, projectRoot)

	// Project rules go before everything that can be truncated: a fresh session
	// must learn them even on a tight budget.
	switch {
	case policyErr != nil:
		fmt.Fprintf(&sb, "## Workflow rules\n- The project's policy file is invalid and no rules are applied until it is fixed: %v\n\n", policyErr)
	case hasPolicy && withRules:
		sb.WriteString(renderPolicy(policy))
		sb.WriteString("\n")
	}

	b.writeKnowledgeSections(&sb, ctx, clean)

	// A policy states the real verification command; guessing would contradict it.
	if !hasPolicy {
		writeVerificationCommands(&sb, stackStr)
	}
	return b.fitOnboarding(sb.String(), maxTokens), nil
}

// stackMarkers are the files that show a project's language, in the order they are reported.
var stackMarkers = []struct {
	label string
	files []string
}{
	{"Go", []string{"go.mod"}},
	{"TypeScript/JavaScript (Node)", []string{"package.json"}},
	{"Rust", []string{"Cargo.toml"}},
	{"Python", []string{"pyproject.toml", "requirements.txt"}},
}

// detectStack names the languages of the project from the files in its root.
func detectStack(root string) []string {
	return detectStackWithStat(func(name string) (os.FileInfo, error) { return os.Stat(filepath.Join(root, name)) })
}

// detectStackRoot detects project markers using a confined root.
func detectStackRoot(root *os.Root) []string {
	return detectStackWithStat(root.Stat)
}

// detectStackWithStat names languages using the supplied filesystem operation.
func detectStackWithStat(stat func(string) (os.FileInfo, error)) []string {
	var parts []string
	for _, m := range stackMarkers {
		for _, f := range m.files {
			if _, err := stat(f); err == nil {
				parts = append(parts, m.label)
				break
			}
		}
	}
	return parts
}

// writeDevelopmentState writes the active plan, the plan files found and, with the rules, the task counts.
func (b *BrainServiceImpl) writeDevelopmentState(sb *strings.Builder, ctx context.Context, clean string, withRules bool, pol domain.ProjectPolicy, hasPolicy bool, root *os.Root) {
	sb.WriteString("## Active Development State\n")
	activePlan := "None"
	var data []byte
	var err error
	if root != nil {
		data, err = root.ReadFile(filepath.Join(".claude", "orchestrator.json"))
	} else {
		data, err = os.ReadFile(filepath.Join(clean, ".claude", "orchestrator.json"))
	}
	if err == nil {
		var orchConfig struct {
			ActivePlanID string `json:"activePlanId"`
		}
		if err := json.Unmarshal(data, &orchConfig); err == nil && orchConfig.ActivePlanID != "" {
			activePlan = orchConfig.ActivePlanID
		}
	}
	// Agents that do not keep orchestrator.json up to date still leave plan and task files.
	var planCfg *domain.PlanFilesPolicy
	if hasPolicy {
		planCfg = pol.PlanFiles
	}
	scan := scanPlanFiles(clean, planCfg, root)
	planFiles, taskFiles := scan.flat()
	if activePlan == "None" {
		if p, ok := activePlanFromFiles(planFiles); ok {
			activePlan = p.ID + " — " + p.Title
		}
	}
	fmt.Fprintf(sb, "- **Active Plan:** %s\n", activePlan)
	if summary := taskFileSummary(taskFiles); summary != "" {
		fmt.Fprintf(sb, "- **Plan files:** %s, read from %s\n", summary, strings.Join(scan.Folders, ", "))
	}
	if b.taskRepo != nil && withRules {
		tasks, _ := b.taskRepo.GetByProjectPath(ctx, clean)
		writeTaskCounts(sb, tasks)
	}
	sb.WriteString("\n")
}

// writeTaskCounts writes how many tasks are in each state and the first one that is being processed.
func writeTaskCounts(sb *strings.Builder, tasks []domain.Task) {
	var queued, processing, completed, failed int
	var activeTaskDesc string
	for _, t := range tasks {
		switch t.Status {
		case domain.StatusQueued:
			queued++
		case domain.StatusProcessing:
			processing++
			if activeTaskDesc == "" {
				activeTaskDesc = fmt.Sprintf("%s (%s)", t.ID, t.Instruction)
			}
		case domain.StatusCompleted:
			completed++
		case domain.StatusFailed:
			failed++
		}
	}
	fmt.Fprintf(sb, "- **Tasks:** %d queued, %d processing, %d completed, %d failed\n",
		queued, processing, completed, failed)
	if activeTaskDesc != "" {
		fmt.Fprintf(sb, "- **Current Task:** %s\n", activeTaskDesc)
	}
}

// writeKnowledgeSections writes the architecture entries and up to five conventions of the project.
func (b *BrainServiceImpl) writeKnowledgeSections(sb *strings.Builder, ctx context.Context, clean string) {
	archEntries, _ := b.repo.GetByProjectAndKind(ctx, clean, domain.KnowledgeArchitecture)
	if len(archEntries) > 0 {
		sb.WriteString("## Architectural Overview\n")
		for _, a := range archEntries {
			fmt.Fprintf(sb, "### %s\n%s\n\n", a.Topic, truncateUTF8(strings.TrimSpace(a.Content), 300))
		}
	}
	convEntries, _ := b.repo.GetByProjectAndKind(ctx, clean, domain.KnowledgeConvention)
	if len(convEntries) > 0 {
		sb.WriteString("## Key Conventions & Constraints\n")
		for i, c := range convEntries {
			if i >= 5 {
				break
			}
			fmt.Fprintf(sb, "- **%s:** %s\n", c.Topic, truncateUTF8(strings.TrimSpace(c.Content), 250))
		}
		sb.WriteString("\n")
	}
}

// writeVerificationCommands writes the usual test commands of the stack, for a project without a policy.
func writeVerificationCommands(sb *strings.Builder, stackStr string) {
	sb.WriteString("## Verification Commands\n")
	var cmds []string
	if strings.Contains(stackStr, "Go") {
		cmds = append(cmds, "CGO_ENABLED=1 CGO_CFLAGS=\"-DSQLITE_ENABLE_FTS5\" go test -race -count=1 ./...")
	}
	if strings.Contains(stackStr, "TypeScript") || strings.Contains(stackStr, "Node") {
		cmds = append(cmds, "npm test")
	}
	if strings.Contains(stackStr, "Rust") {
		cmds = append(cmds, "cargo test")
	}
	if strings.Contains(stackStr, "Python") {
		cmds = append(cmds, "pytest")
	}
	if len(cmds) == 0 {
		cmds = append(cmds, "Run project-specific test suite before committing.")
	}
	for _, cmd := range cmds {
		fmt.Fprintf(sb, "- `%s`\n", cmd)
	}
}

// fitOnboarding cuts text to the token budget, marking the cut.
func (*BrainServiceImpl) fitOnboarding(result string, maxTokens int) string {
	if estimateStringTokens(result) > maxTokens {
		if maxChars := maxTokens * 4; len(result) > maxChars {
			result = cutUTF8(result, maxChars) + "\n\n...[Onboarding context truncated to fit token budget]"
		}
	}
	return result
}
