package sys_scanner

import (
	"context"
	"crypto/sha1" //nolint:gosec // G505: non-cryptographic stable id, see the id derivation below
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// absPath makes a root absolute; tests replace it to make that fail (it only can when the working
// directory is gone).
var absPath = filepath.Abs

// ScanPlanFiles scans rootPaths and their well-known subdirectories for plan/task/orchestration files.
func (s *Scanner) ScanPlanFiles(_ context.Context, rootPaths []string) ([]domain.DiscoveredPlanFile, error) {
	if s.workspaces != nil {
		return s.scanConfinedPlanFiles(rootPaths)
	}
	home := userHome()
	seen := map[string]bool{}
	var results []domain.DiscoveredPlanFile

	for _, root := range rootPaths {
		absRoot, err := absPath(root)
		if err != nil {
			continue
		}
		// Scan the root dir itself and immediate subdirs of interest.
		scanDirs := []string{
			absRoot,
			filepath.Join(absRoot, ".claude"),
			filepath.Join(absRoot, ".cursor"),
			filepath.Join(absRoot, ".continue"),
			filepath.Join(absRoot, ".github"),
			filepath.Join(absRoot, ".github", "agents"),
		}
		for _, dir := range scanDirs {
			found, err := scanDir(dir, home, seen)
			if err != nil {
				continue
			}
			results = append(results, found...)
		}

		// Recursively discover bounded markdown instruction/prompt artifacts.
		recursiveRoots := []string{
			absRoot,
			filepath.Join(absRoot, ".github"),
		}
		for _, base := range recursiveRoots {
			results = append(results, scanRecursiveInstructionFiles(base, home, seen, 3)...)
		}
	}
	return results, nil
}

// scanRecursiveInstructionFiles collects *.instructions.md and *.prompt.md files up to
// maxDepth levels below base. Unreadable entries are skipped, so it cannot fail.
func scanRecursiveInstructionFiles(base, home string, seen map[string]bool, maxDepth int) []domain.DiscoveredPlanFile {
	var results []domain.DiscoveredPlanFile
	_ = filepath.WalkDir(base, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if path == base {
			return nil
		}

		rel, _ := filepath.Rel(base, path) // path is below base, so this cannot fail
		depth := strings.Count(rel, string(filepath.Separator))

		if d.IsDir() {
			if depth >= maxDepth {
				return filepath.SkipDir
			}
			name := d.Name()
			switch name {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		// Folders at maxDepth are skipped above, so no file lies deeper than maxDepth.
		name := d.Name()
		if !strings.HasSuffix(name, ".instructions.md") && !strings.HasSuffix(name, ".prompt.md") {
			return nil
		}
		if seen[path] {
			return nil
		}
		seen[path] = true

		pf, err := buildPlanFile(path, domain.PlanFileKindMarkdown, "md", home)
		if err != nil {
			return nil
		}
		pf.ProjectPath = findProjectPath(filepath.Dir(path), home)
		results = append(results, pf)
		return nil
	})
	return results
}

// scanDir inspects dir for all recognised plan-file patterns.
func scanDir(dir, home string, seen map[string]bool) ([]domain.DiscoveredPlanFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var results []domain.DiscoveredPlanFile

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		fullPath := filepath.Join(dir, name)

		kind, format := classifyFile(fullPath, dir, name)
		if kind == "" {
			continue
		}
		if seen[fullPath] {
			continue
		}
		seen[fullPath] = true

		pf, err := buildPlanFile(fullPath, kind, format, home)
		if err != nil {
			continue
		}
		results = append(results, pf)
	}

	// Files that are recognised by their folder and suffix: .claude/tasks/*.md, .cursor/rules/*.mdc and
	// .github/agents/*.agent.md.
	base := filepath.Base(dir)
	if base == ".claude" {
		results = appendBySuffix(results, filepath.Join(dir, "tasks"), ".md", domain.PlanFileKindClaudeTask, home, seen)
	}
	if base == ".cursor" {
		results = appendBySuffix(results, filepath.Join(dir, "rules"), ".mdc", domain.PlanFileKindCursor, home, seen)
	}
	if base == "agents" && filepath.Base(filepath.Dir(dir)) == ".github" {
		results = appendBySuffix(results, dir, ".agent.md", domain.PlanFileKindClaude, home, seen)
	}

	return results, nil
}

// appendBySuffix adds the plan files of dir whose name ends in suffix, skipping paths already seen and
// files that cannot be read. A folder that cannot be read adds nothing.
func appendBySuffix(results []domain.DiscoveredPlanFile, dir, suffix string, kind domain.PlanFileKind, home string, seen map[string]bool) []domain.DiscoveredPlanFile {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return results
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		fullPath := filepath.Join(dir, e.Name())
		if seen[fullPath] {
			continue
		}
		seen[fullPath] = true
		if pf, err := buildPlanFile(fullPath, kind, "md", home); err == nil {
			results = append(results, pf)
		}
	}
	return results
}

// classifyFile returns the Kind and Format for a given file, or empty strings if not recognised.
func classifyFile(fullPath, dir, name string) (domain.PlanFileKind, string) {
	return classifyFileWith(fullPath, dir, name, containsCrewAI, looksLikePlanMarkdown)
}

// planClass is the kind and format a recognised file name maps to.
type planClass struct {
	kind   domain.PlanFileKind
	format string
}

// planFilesByName are the file names recognised wherever they are found.
var planFilesByName = map[string]planClass{
	"CLAUDE.md":                  {domain.PlanFileKindClaude, "md"},
	"copilot-instructions.md":    {domain.PlanFileKindClaude, "md"},
	".windsurfrules":             {domain.PlanFileKindCursor, "md"},
	".cursorrules":               {domain.PlanFileKindCursor, "md"},
	".aider.conf.yml":            {domain.PlanFileKindMCPConfig, "yaml"},
	"CONVENTIONS.md":             {domain.PlanFileKindMarkdown, "md"},
	"tasks.json":                 {domain.PlanFileKindMarkdown, "json"},
	"agent.json":                 {domain.PlanFileKindMarkdown, "json"},
	"tasks.yaml":                 {domain.PlanFileKindMarkdown, "yaml"},
	"tasks.yml":                  {domain.PlanFileKindMarkdown, "yaml"},
	"agent.yaml":                 {domain.PlanFileKindMarkdown, "yaml"},
	"agent.yml":                  {domain.PlanFileKindMarkdown, "yaml"},
	"TASKS.md":                   {domain.PlanFileKindMarkdown, "md"},
	"tasks.md":                   {domain.PlanFileKindMarkdown, "md"},
	"TODO.md":                    {domain.PlanFileKindMarkdown, "md"},
	"PLAN.md":                    {domain.PlanFileKindMarkdown, "md"},
	"ROADMAP.md":                 {domain.PlanFileKindMarkdown, "md"},
	"mcp.json":                   {domain.PlanFileKindMCPConfig, "json"},
	".mcp.json":                  {domain.PlanFileKindMCPConfig, "json"},
	"claude_desktop_config.json": {domain.PlanFileKindMCPConfig, "json"},
}

// planFileByFolder classifies the names that only count in a particular folder: the orchestrator
// state in .claude, Continue's config in .continue, and AGENTS.md, which is a Claude file under
// .github/agents and plain markdown anywhere else.
func planFileByFolder(name, dirBase, parentBase string) (planClass, bool) {
	switch name {
	case "orchestrator.json":
		return planClass{domain.PlanFileKindNexus, "json"}, dirBase == ".claude"
	case "AGENTS.md":
		if dirBase == "agents" && parentBase == ".github" {
			return planClass{domain.PlanFileKindClaude, "md"}, true
		}
		return planClass{domain.PlanFileKindMarkdown, "md"}, true
	case "config.json":
		return planClass{domain.PlanFileKindMCPConfig, "json"}, dirBase == ".continue"
	case "config.yaml", "config.yml":
		return planClass{domain.PlanFileKindMCPConfig, "yaml"}, dirBase == ".continue"
	}
	return planClass{}, false
}

// classifyFileWith classifies a file using the supplied content checks.
func classifyFileWith(fullPath, dir, name string, crewAI, planMarkdown func(string) bool) (domain.PlanFileKind, string) {
	if c, ok := planFileByFolder(name, filepath.Base(dir), filepath.Base(filepath.Dir(dir))); ok {
		return c.kind, c.format
	}
	if c, ok := planFilesByName[name]; ok {
		return c.kind, c.format
	}
	if (name == "crew.py" || name == "agents.py") && crewAI(fullPath) {
		return domain.PlanFileKindCrewAI, "py"
	}
	if strings.HasSuffix(name, ".instructions.md") || strings.HasSuffix(name, ".prompt.md") {
		return domain.PlanFileKindMarkdown, "md"
	}
	if strings.HasSuffix(name, ".md") && planMarkdown(fullPath) {
		return domain.PlanFileKindMarkdown, "md"
	}
	return "", ""
}

// buildPlanFile creates a DiscoveredPlanFile from a path and its classification.
func buildPlanFile(absPath string, kind domain.PlanFileKind, format, home string) (domain.DiscoveredPlanFile, error) {
	fi, err := os.Stat(absPath)
	if err != nil {
		return domain.DiscoveredPlanFile{}, err
	}

	// Non-cryptographic: a short stable id for a path. Changing the hash would
	// orphan ids already persisted for discovered plan files.
	id := fmt.Sprintf("%x", sha1.Sum([]byte(absPath)))[:12] //nolint:gosec // G401
	var summary string
	if kind == domain.PlanFileKindNexus {
		summary = summarizeOrchestratorJSON(absPath)
	} else {
		summary = readSummary(absPath)
	}
	isActive := time.Since(fi.ModTime()) < 24*time.Hour
	projectPath := findProjectPath(filepath.Dir(absPath), home)

	return domain.DiscoveredPlanFile{
		ID:           id,
		Path:         absPath,
		Kind:         kind,
		Format:       format,
		ProjectPath:  projectPath,
		Summary:      summary,
		LastModified: fi.ModTime(),
		IsActive:     isActive,
	}, nil
}

// findProjectPath walks up from dir until it finds a .git directory or reaches the home dir.
func findProjectPath(dir, home string) string {
	current := dir
	for {
		gitPath := filepath.Join(current, ".git")
		if _, err := os.Stat(gitPath); err == nil {
			return current
		}
		if current == home {
			return dir
		}
		parent := filepath.Dir(current)
		if parent == current {
			return dir
		}
		current = parent
	}
}
