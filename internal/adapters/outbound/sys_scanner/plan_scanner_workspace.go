package sys_scanner

import (
	"crypto/sha1" //nolint:gosec // Stable compatibility identifier, not used for security.
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// scanConfinedPlanFiles scans projects through identity-checked workspace handles.
func (s *Scanner) scanConfinedPlanFiles(projects []string) ([]domain.DiscoveredPlanFile, error) {
	var results []domain.DiscoveredPlanFile
	seen := map[string]bool{}
	for _, project := range projects {
		resolved, err := s.workspaces.Resolve("", project)
		if err != nil {
			return nil, fmt.Errorf("sys_scanner: resolve project: %w", err)
		}
		root, err := s.workspaces.OpenProject(resolved)
		if err != nil {
			return nil, fmt.Errorf("sys_scanner: open project: %w", err)
		}
		results = append(results, scanConfinedProject(root, resolved, seen)...)
		if err := root.Close(); err != nil {
			return nil, fmt.Errorf("sys_scanner: close project: %w", err)
		}
	}
	return results, nil
}

// scanConfinedProject discovers plan files without leaving the project root.
func scanConfinedProject(root *os.Root, project string, seen map[string]bool) []domain.DiscoveredPlanFile {
	fsys := root.FS()
	var results []domain.DiscoveredPlanFile
	add := func(name string, kind domain.PlanFileKind, format string) {
		full := filepath.Join(project, filepath.FromSlash(name))
		if seen[full] {
			return
		}
		seen[full] = true
		info, err := fs.Stat(fsys, name)
		if err != nil || !info.Mode().IsRegular() {
			return
		}
		summary := readSummaryWith(fsys, name)
		if kind == domain.PlanFileKindNexus {
			summary = summarizeOrchestratorJSONWith(fsys, name)
		}
		results = append(results, domain.DiscoveredPlanFile{
			ID:           fmt.Sprintf("%x", sha1.Sum([]byte(full)))[:12], //nolint:gosec // Compatibility ID.
			Path:         full,
			Kind:         kind,
			Format:       format,
			ProjectPath:  confinedPlanProject(fsys, project, path.Dir(name)),
			Summary:      summary,
			LastModified: info.ModTime(),
			IsActive:     time.Since(info.ModTime()) < 24*time.Hour,
		})
	}
	crew := func(name string) bool { return containsCrewAIWith(fsys, name) }
	plan := func(name string) bool { return looksLikePlanMarkdownWith(fsys, name) }
	for _, dir := range []string{".", ".claude", ".cursor", ".continue", ".github", ".github/agents"} {
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := path.Join(dir, entry.Name())
			kind, format := classifyFileWith(name, dir, entry.Name(), crew, plan)
			if kind != "" {
				add(name, kind, format)
			}
		}
	}
	for _, item := range []struct {
		dir, suffix string
		kind        domain.PlanFileKind
	}{
		{".claude/tasks", ".md", domain.PlanFileKindClaudeTask},
		{".cursor/rules", ".mdc", domain.PlanFileKindCursor},
		{".github/agents", ".agent.md", domain.PlanFileKindClaude},
	} {
		entries, err := fs.ReadDir(fsys, item.dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), item.suffix) {
				add(path.Join(item.dir, entry.Name()), item.kind, "md")
			}
		}
	}
	for _, base := range []string{".", ".github"} {
		_ = fs.WalkDir(fsys, base, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || name == base {
				return nil
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(name, base), "/")
			if base == "." {
				rel = name
			}
			if entry.IsDir() {
				if strings.Count(rel, "/") >= 3 || entry.Name() == ".git" || entry.Name() == "node_modules" || entry.Name() == "vendor" {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(entry.Name(), ".instructions.md") || strings.HasSuffix(entry.Name(), ".prompt.md") {
				add(name, domain.PlanFileKindMarkdown, "md")
			}
			return nil
		})
	}
	return results
}

// confinedPlanProject finds a repository marker without walking above the project.
func confinedPlanProject(fsys fs.FS, project, dir string) string {
	for current := dir; ; current = path.Dir(current) {
		if _, err := fs.Stat(fsys, path.Join(current, ".git")); err == nil {
			return filepath.Join(project, filepath.FromSlash(current))
		}
		if current == "." {
			return filepath.Join(project, filepath.FromSlash(dir))
		}
	}
}
