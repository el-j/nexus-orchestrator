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

// confinedScan accumulates the plan files discovered under one project root.
type confinedScan struct {
	fsys    fs.FS
	project string
	seen    map[string]bool
	results []domain.DiscoveredPlanFile
}

// scanConfinedProject discovers plan files without leaving the project root.
func scanConfinedProject(root *os.Root, project string, seen map[string]bool) []domain.DiscoveredPlanFile {
	scan := &confinedScan{fsys: root.FS(), project: project, seen: seen}
	scan.scanKnownDirs()
	scan.scanSuffixDirs()
	for _, base := range []string{".", ".github"} {
		scan.walkInstructions(base)
	}
	return scan.results
}

// add records one plan file once, skipping missing and non-regular files.
func (c *confinedScan) add(name string, kind domain.PlanFileKind, format string) {
	full := filepath.Join(c.project, filepath.FromSlash(name))
	if c.seen[full] {
		return
	}
	c.seen[full] = true
	info, err := fs.Stat(c.fsys, name)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	summary := readSummaryWith(c.fsys, name)
	if kind == domain.PlanFileKindNexus {
		summary = summarizeOrchestratorJSONWith(c.fsys, name)
	}
	c.results = append(c.results, domain.DiscoveredPlanFile{
		ID:           fmt.Sprintf("%x", sha1.Sum([]byte(full)))[:12], //nolint:gosec // Compatibility ID.
		Path:         full,
		Kind:         kind,
		Format:       format,
		ProjectPath:  confinedPlanProject(c.fsys, c.project, path.Dir(name)),
		Summary:      summary,
		LastModified: info.ModTime(),
		IsActive:     time.Since(info.ModTime()) < 24*time.Hour,
	})
}

// scanKnownDirs classifies the files directly inside the well-known plan directories.
func (c *confinedScan) scanKnownDirs() {
	crew := func(name string) bool { return containsCrewAIWith(c.fsys, name) }
	plan := func(name string) bool { return looksLikePlanMarkdownWith(c.fsys, name) }
	for _, dir := range []string{".", ".claude", ".cursor", ".continue", ".github", ".github/agents"} {
		entries, err := fs.ReadDir(c.fsys, dir)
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
				c.add(name, kind, format)
			}
		}
	}
}

// scanSuffixDirs picks up files by extension in task, rule and agent directories.
func (c *confinedScan) scanSuffixDirs() {
	for _, item := range []struct {
		dir, suffix string
		kind        domain.PlanFileKind
	}{
		{".claude/tasks", ".md", domain.PlanFileKindClaudeTask},
		{".cursor/rules", ".mdc", domain.PlanFileKindCursor},
		{".github/agents", ".agent.md", domain.PlanFileKindClaude},
	} {
		entries, err := fs.ReadDir(c.fsys, item.dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), item.suffix) {
				c.add(path.Join(item.dir, entry.Name()), item.kind, "md")
			}
		}
	}
}

// walkInstructions finds *.instructions.md and *.prompt.md files below base.
func (c *confinedScan) walkInstructions(base string) {
	_ = fs.WalkDir(c.fsys, base, func(name string, entry fs.DirEntry, err error) error {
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
			c.add(name, domain.PlanFileKindMarkdown, "md")
		}
		return nil
	})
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
