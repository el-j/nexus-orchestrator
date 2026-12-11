package services

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"nexus-orchestrator/internal/core/domain"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// InitProject ingests project instructions and documentation, creating a default policy when possible.
func (b *BrainServiceImpl) InitProject(ctx context.Context, projectPath, claudeMDPath string) (domain.BrainStatus, error) {
	var policyRoot *os.Root
	if b.workspaces != nil {
		var err error
		policyRoot, err = openPolicyProject(b.workspaces, projectPath)
		if err != nil {
			return domain.BrainStatus{}, fmt.Errorf("brain_service: init project: %w", err)
		}
		defer func() { _ = policyRoot.Close() }()
	}
	paths := []string{claudeMDPath}
	if claudeMDPath == "" {
		var err error
		if paths, err = b.initSourcePaths(projectPath, policyRoot); err != nil {
			return domain.BrainStatus{}, err
		}
	}
	for _, path := range paths {
		if _, err := b.IngestFromFile(ctx, projectPath, path); err != nil {
			return domain.BrainStatus{}, fmt.Errorf("brain_service: init project: %w", err)
		}
	}
	ensureDefaultPolicy(projectPath, policyRoot)
	return b.repo.GetStatus(ctx, filepath.Clean(projectPath))
}

// firstExisting returns the first of the relative names that exists, joined to the project path.
func firstExisting(stat func(string) (os.FileInfo, error), projectPath string, names []string) (string, bool) {
	for _, rel := range names {
		if _, err := stat(rel); err == nil {
			return filepath.Join(projectPath, rel), true
		}
	}
	return "", false
}

// initSourcePaths lists the files InitProject ingests when none was named: one instruction file per
// group, the README, and the docs folder. A workspace-confined project is read through its root.
func (b *BrainServiceImpl) initSourcePaths(projectPath string, policyRoot *os.Root) ([]string, error) {
	stat := func(rel string) (os.FileInfo, error) { return os.Stat(filepath.Join(projectPath, rel)) }
	if policyRoot != nil {
		stat = policyRoot.Stat
	}
	var paths []string
	for _, group := range instructionFiles {
		if p, ok := firstExisting(stat, projectPath, group); ok {
			paths = append(paths, p)
		}
	}
	if p, ok := firstExisting(stat, projectPath, []string{"README.md", "readme.md"}); ok {
		paths = append(paths, p)
	}
	if policyRoot == nil {
		return append(paths, findDocFiles(projectPath)...), nil
	}
	if err := b.workspaces.ValidateChild(projectPath, "docs"); err != nil {
		return nil, fmt.Errorf("brain_service: init docs: %w", err)
	}
	for _, name := range scanDocDirWith("docs", func(dir string) ([]os.DirEntry, error) {
		return fs.ReadDir(policyRoot.FS(), filepath.ToSlash(dir))
	}) {
		paths = append(paths, filepath.Join(projectPath, name))
	}
	return paths, nil
}

// ensureDefaultPolicy writes the default policy file when the project has none, and logs the outcome.
func ensureDefaultPolicy(projectPath string, policyRoot *os.Root) {
	var created bool
	var err error
	if policyRoot != nil {
		created, err = ensureProjectPolicyRoot(policyRoot)
	} else {
		created, err = EnsureProjectPolicy(projectPath)
	}
	if err != nil {
		log.Printf("brain_service: init project %s: policy: %v", projectPath, err)
	} else if created {
		log.Printf("brain_service: init project %s: wrote default %s", projectPath, PolicyFile)
	}
}

// sectionKinds are the heading keywords of each kind, tried in order; a heading that matches none (for
// example "Conventions", "Style" or "Error handling") is a convention.
var sectionKinds = []struct {
	kind     domain.KnowledgeKind
	keywords []string
}{
	{domain.KnowledgeArchitecture, []string{"architecture", "design", "hexagonal", "layer"}},
	{domain.KnowledgeFileMap, []string{"file", "structure", "directory", "map", "path", "layout"}},
	{domain.KnowledgeLearning, []string{"learning", "lesson", "discovered", "pitfall", "avoid"}},
	{domain.KnowledgeGlossary, []string{"glossary", "term", "definition", "vocabulary"}},
}

// classifySection maps a markdown heading to the most appropriate KnowledgeKind.
func classifySection(heading string) domain.KnowledgeKind {
	h := strings.ToLower(heading)
	for _, sk := range sectionKinds {
		for _, kw := range sk.keywords {
			if strings.Contains(h, kw) {
				return sk.kind
			}
		}
	}
	return domain.KnowledgeConvention
}

// formatSectionTopic returns the knowledge topic for an ingested section, qualifying it
// with the file path when the file is a doc or README rather than a primary instruction file.
func formatSectionTopic(src, heading string) string {
	if !strings.HasPrefix(src, "file:") {
		return heading
	}
	rel := strings.TrimPrefix(src, "file:")
	base := filepath.Base(rel)
	lower := strings.ToLower(base)
	if lower == "claude.md" || lower == "agents.md" || lower == "gemini.md" || lower == "copilot-instructions.md" {
		return heading
	}
	return fmt.Sprintf("%s (%s)", heading, filepath.ToSlash(rel))
}

// cutUTF8 returns the longest prefix of s that is at most maxBytes long and does
// not end in the middle of a multi-byte character.
func cutUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

// truncateUTF8 shortens s to at most maxBytes (rune-safe) and appends "..." when
// anything was removed.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	if maxBytes <= 3 {
		return cutUTF8(s, maxBytes)
	}
	return cutUTF8(s, maxBytes-3) + "..."
}

// IngestKnowledge stores a knowledge entry, computing token count and setting timestamps.
func (b *BrainServiceImpl) IngestKnowledge(ctx context.Context, k domain.ProjectKnowledge) (domain.ProjectKnowledge, error) {
	k.ProjectPath = filepath.Clean(k.ProjectPath)
	if k.ID == "" {
		k.ID = uuid.New().String()
	}
	k.TokenCount = estimateStringTokens(k.Content)
	if k.RelevanceScore == 0 {
		k.RelevanceScore = 0.5
	}
	if b.embedder != nil && len(k.Embedding) == 0 {
		if emb, err := b.embedder.Embed(ctx, k.Topic+"\n"+k.Content); err == nil {
			k.Embedding = emb
		}
	}
	now := time.Now()
	if k.CreatedAt.IsZero() {
		k.CreatedAt = now
	}
	k.UpdatedAt = now
	if err := b.repo.SaveKnowledge(ctx, k); err != nil {
		return domain.ProjectKnowledge{}, fmt.Errorf("brain_service: ingest knowledge: %w", err)
	}
	return k, nil
}

// IngestFromFile parses a CLAUDE.md-style markdown file and ingests each ## section.
//
// filePath is client-supplied, so it is confined: relative paths are taken from
// projectPath and the resolved file must lie inside it (see resolveIngestPath).
// Violations wrap domain.ErrPathNotAllowed.
func (b *BrainServiceImpl) IngestFromFile(ctx context.Context, projectPath, filePath string) (int, error) {
	src, data, err := b.readSource(projectPath, filePath)
	if err != nil {
		return 0, err
	}
	return b.ingestMarkdown(ctx, projectPath, src, data)
}

// readSource reads a project file for ingestion and names its source label ("file:<path relative to the
// project>"). The file is confined to the project (and its workspace) exactly as for IngestFromFile.
func (b *BrainServiceImpl) readSource(projectPath, filePath string) (src string, data []byte, err error) {
	real, err := resolveIngestPath(projectPath, filePath)
	if err != nil {
		return "", nil, err
	}
	if b.workspaces != nil {
		data, err = b.readWorkspaceIngestFile(projectPath, real)
	} else {
		data, err = os.ReadFile(real)
	}
	if err != nil {
		return "", nil, fmt.Errorf("brain_service: ingest from file: %w", err)
	}
	src = "file:" + filepath.Base(real)
	root, rerr := filepath.EvalSymlinks(filepath.Clean(projectPath))
	if rerr == nil {
		if rel, err := filepath.Rel(root, real); err == nil && rel != "" && rel != "." && !strings.HasPrefix(rel, "..") {
			src = "file:" + filepath.ToSlash(rel)
		}
	}
	return src, data, nil
}

// readWorkspaceIngestFile reads an admitted file through a confined project handle.
func (b *BrainServiceImpl) readWorkspaceIngestFile(projectPath, real string) ([]byte, error) {
	project, err := b.workspaces.Resolve("", projectPath)
	if err != nil {
		return nil, fmt.Errorf("brain_service: resolve workspace project: %w", err)
	}
	rel, err := filepath.Rel(project, real)
	if err == nil {
		err = b.workspaces.ValidateChild(project, rel)
	}
	if err != nil {
		return nil, fmt.Errorf("brain_service: validate workspace file: %w", err)
	}
	root, err := b.workspaces.OpenProject(project)
	if err != nil {
		return nil, fmt.Errorf("brain_service: open workspace project: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(rel)
	if err != nil {
		return nil, fmt.Errorf("brain_service: open workspace file: %w", err)
	}
	defer f.Close()
	data, err := readBoundedFile(f, MaxIngestBytes)
	if err != nil {
		return nil, fmt.Errorf("brain_service: read workspace file: %w", err)
	}
	return data, nil
}

// IngestContent ingests markdown supplied by the caller (for example the contents
// of a file picked in a browser, which has no path the daemon could read). name is
// only a label for the source; content is parsed exactly like a CLAUDE.md file.
// Nothing is read from disk, so there is no path to confine; the size is capped at
// MaxIngestBytes and larger content wraps domain.ErrInputTooLarge.
func (b *BrainServiceImpl) IngestContent(ctx context.Context, projectPath, name, content string) (int, error) {
	if strings.TrimSpace(projectPath) == "" {
		return 0, fmt.Errorf("brain_service: ingest content: projectPath is required")
	}
	if len(content) > MaxIngestBytes {
		return 0, fmt.Errorf("brain_service: ingest content: %w: content is larger than %d bytes", domain.ErrInputTooLarge, MaxIngestBytes)
	}
	label := filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	if label == "" || label == "." || label == "/" {
		label = "upload"
	}
	return b.ingestMarkdown(ctx, projectPath, "upload:"+label, []byte(content))
}

// parseMarkdown splits a CLAUDE.md-style document into the knowledge entries it holds, one per "## "
// section and one for a substantial preamble. Nothing is stored.
func parseMarkdown(projectPath, src string, data []byte) []domain.ProjectKnowledge {
	// A leading "\n" makes a file that starts directly with "## Heading" split into an empty preamble
	// plus a normal first section, instead of the heading being mistaken for a "# Title" line.
	raw := strings.Split("\n"+string(data), "\n## ")
	var out []domain.ProjectKnowledge
	add := func(heading, content string) {
		out = append(out, domain.ProjectKnowledge{
			ProjectPath: projectPath,
			Kind:        classifySection(heading),
			Topic:       formatSectionTopic(src, heading),
			Content:     content,
			Source:      src,
		})
	}
	for i, section := range raw {
		if i == 0 {
			// The preamble: drop the "# Title" line and keep the rest when it is more than a few words.
			lines := strings.SplitN(strings.TrimSpace(section), "\n", 2)
			if len(lines) == 2 && len(strings.TrimSpace(lines[1])) >= 20 {
				add("Overview", strings.TrimSpace(lines[1]))
			}
			continue
		}
		nl := strings.IndexByte(section, '\n')
		if nl < 0 {
			continue
		}
		if content := strings.TrimSpace(section[nl+1:]); len(content) >= 20 {
			add(strings.TrimSpace(section[:nl]), content)
		}
	}
	return out
}

// ingestMarkdown splits a CLAUDE.md-style document into sections and stores each.
func (b *BrainServiceImpl) ingestMarkdown(ctx context.Context, projectPath, src string, data []byte) (int, error) {
	count := 0
	var sectionErrors []error
	for _, entry := range parseMarkdown(projectPath, src, data) {
		if _, err := b.IngestKnowledge(ctx, entry); err == nil {
			count++
		} else {
			sectionErrors = append(sectionErrors, err)
		}
	}
	if count == 0 && len(sectionErrors) > 0 {
		return 0, fmt.Errorf("brain_service: IngestFromFile: all %d sections failed to save: %w", len(sectionErrors), sectionErrors[0])
	}
	return count, nil
}

// scanDocDir recursively collects markdown files in dir, skipping archive and hidden folders.
func scanDocDir(dir string) []string {
	return scanDocDirWith(dir, os.ReadDir)
}

// scanDocDirWith discovers documentation using the supplied directory reader.
func scanDocDirWith(dir string, readDir func(string) ([]os.DirEntry, error)) []string {
	entries, err := readDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if e.IsDir() {
			if name == "archive" || name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") {
				continue
			}
			out = append(out, scanDocDirWith(filepath.Join(dir, e.Name()), readDir)...)
			continue
		}
		if strings.HasSuffix(name, ".md") {
			if info, err := e.Info(); err == nil && info.Size() <= domain.MaxIngestBytes {
				out = append(out, filepath.Join(dir, e.Name()))
			}
		}
	}
	return out
}

// findDocFiles returns sorted paths to markdown documentation files in the project docs directory.
func findDocFiles(projectPath string) []string {
	out := scanDocDir(filepath.Join(projectPath, "docs"))
	sort.Strings(out)
	return out
}

// instructionFiles are the files in which the agents that work on a project keep their
// instructions. The first of a group that exists is ingested, so a project that has both
// CLAUDE.md and .claude/CLAUDE.md is not read twice.
var instructionFiles = [][]string{
	{"CLAUDE.md", filepath.Join(".claude", "CLAUDE.md")},
	{"AGENTS.md"},
	{"GEMINI.md"},
	{filepath.Join(".github", "copilot-instructions.md")},
}
