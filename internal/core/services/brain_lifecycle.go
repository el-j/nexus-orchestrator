package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

var _ ports.KnowledgeLifecycle = (*BrainServiceImpl)(nil)

// contentHash is the sha256 of a knowledge entry's content, in hex.
func contentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// projectEntries lists a project's entries, requiring a project.
func (b *BrainServiceImpl) projectEntries(ctx context.Context, op, projectPath string) (string, []domain.ProjectKnowledge, error) {
	if strings.TrimSpace(projectPath) == "" {
		return "", nil, fmt.Errorf("brain_service: %s: %w: projectPath is required", op, domain.ErrInvalidRequest)
	}
	project := filepath.Clean(projectPath)
	entries, err := b.repo.GetByProject(ctx, project)
	if err != nil {
		return "", nil, fmt.Errorf("brain_service: %s: %w", op, err)
	}
	return project, entries, nil
}

// ExportKnowledge returns every entry of the project with its provenance and a content hash.
func (b *BrainServiceImpl) ExportKnowledge(ctx context.Context, projectPath string) (domain.KnowledgeExport, error) {
	project, entries, err := b.projectEntries(ctx, "export", projectPath)
	if err != nil {
		return domain.KnowledgeExport{}, err
	}
	out := domain.KnowledgeExport{
		Version: domain.KnowledgeExportVersion, ProjectPath: project, ExportedAt: time.Now().UTC(),
		Count: len(entries), Entries: make([]domain.KnowledgeExportEntry, 0, len(entries)),
	}
	for _, e := range entries {
		out.Entries = append(out.Entries, domain.KnowledgeExportEntry{
			ID: e.ID, Kind: e.Kind, Topic: e.Topic, Content: e.Content, Source: e.Source,
			ContentHash: contentHash(e.Content), TokenCount: e.TokenCount, Relevance: e.RelevanceScore,
			CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
		})
	}
	return out, nil
}

// validatePurge refuses a purge that selects nothing, everything by accident, or something contradictory.
func validatePurge(p domain.KnowledgePurge) error {
	switch {
	case strings.TrimSpace(p.ProjectPath) == "":
		return fmt.Errorf("brain_service: purge: %w: projectPath is required", domain.ErrInvalidRequest)
	case p.Kind != "" && !p.Kind.IsValid():
		return fmt.Errorf("brain_service: purge: %w: unknown kind %q", domain.ErrInvalidRequest, p.Kind)
	case p.OlderThanDays < 0:
		return fmt.Errorf("brain_service: purge: %w: olderThanDays must not be negative", domain.ErrInvalidRequest)
	case p.All && (p.Kind != "" || p.Source != "" || p.OlderThanDays != 0):
		return fmt.Errorf("brain_service: purge: %w: all cannot be combined with another filter", domain.ErrInvalidRequest)
	case !p.All && p.Kind == "" && p.Source == "" && p.OlderThanDays == 0:
		return fmt.Errorf("brain_service: purge: %w: set a filter (kind, source, olderThanDays) or all", domain.ErrInvalidRequest)
	}
	return nil
}

// matchesPurge reports whether an entry is selected by the filter; every set filter must match.
func matchesPurge(e domain.ProjectKnowledge, p domain.KnowledgePurge, cutoff time.Time) bool {
	if p.All {
		return true
	}
	if p.Kind != "" && e.Kind != p.Kind {
		return false
	}
	if p.Source != "" {
		if prefix, wild := strings.CutSuffix(p.Source, "*"); wild {
			if !strings.HasPrefix(e.Source, prefix) {
				return false
			}
		} else if e.Source != p.Source {
			return false
		}
	}
	return p.OlderThanDays == 0 || e.UpdatedAt.Before(cutoff)
}

// PurgeKnowledge deletes the entries the filter selects and says how many it deleted.
func (b *BrainServiceImpl) PurgeKnowledge(ctx context.Context, p domain.KnowledgePurge) (domain.KnowledgePurgeResult, error) {
	if err := validatePurge(p); err != nil {
		return domain.KnowledgePurgeResult{}, err
	}
	_, entries, err := b.projectEntries(ctx, "purge", p.ProjectPath)
	if err != nil {
		return domain.KnowledgePurgeResult{}, err
	}
	cutoff := time.Now().AddDate(0, 0, -p.OlderThanDays)
	var res domain.KnowledgePurgeResult
	for _, e := range entries {
		if !matchesPurge(e, p, cutoff) {
			continue
		}
		if err := b.repo.DeleteKnowledge(ctx, e.ID); err != nil {
			return res, fmt.Errorf("brain_service: purge: deleted %d before failing: %w", res.Deleted, err)
		}
		res.Deleted++
	}
	return res, nil
}

// entryKey identifies an entry the way the store does.
func entryKey(e domain.ProjectKnowledge) string { return string(e.Kind) + "\x00" + e.Topic }

// RefreshKnowledge re-reads the files the project's knowledge came from. For each file source it reports
// whether the file still yields the stored entries, and unless dryRun it makes the entries match the file:
// new sections are added, edited ones replaced and sections that left the file removed. A file that is gone
// keeps its entries (a purge removes them); uploads and hand-written entries cannot be refreshed.
func (b *BrainServiceImpl) RefreshKnowledge(ctx context.Context, projectPath string, dryRun bool) (domain.KnowledgeRefresh, error) {
	project, entries, err := b.projectEntries(ctx, "refresh", projectPath)
	if err != nil {
		return domain.KnowledgeRefresh{}, err
	}
	bySource := map[string][]domain.ProjectKnowledge{}
	for _, e := range entries {
		bySource[e.Source] = append(bySource[e.Source], e)
	}
	sources := make([]string, 0, len(bySource))
	for s := range bySource {
		sources = append(sources, s)
	}
	sort.Strings(sources)

	report := domain.KnowledgeRefresh{ProjectPath: project, DryRun: dryRun, HybridSearch: b.embedder != nil, Sources: []domain.KnowledgeSourceReport{}}
	for _, src := range sources {
		sr := domain.KnowledgeSourceReport{Source: src, Entries: len(bySource[src])}
		rel, isFile := strings.CutPrefix(src, "file:")
		if !isFile {
			sr.Status = domain.RefreshManual
		} else {
			b.refreshFile(ctx, project, rel, bySource[src], dryRun, &sr)
		}
		if sr.Status == domain.RefreshMissing || sr.Status == domain.RefreshFailed {
			report.Problems++
		}
		report.Sources = append(report.Sources, sr)
	}
	if !dryRun {
		if _, entries, err = b.projectEntries(ctx, "refresh", project); err != nil {
			return report, err
		}
	}
	report.TotalEntries = len(entries)
	for _, e := range entries {
		if len(e.Embedding) > 0 {
			report.EmbeddedEntries++
		}
	}
	return report, nil
}

// refreshFile compares one file source with its stored entries and, unless dryRun, applies the difference.
func (b *BrainServiceImpl) refreshFile(ctx context.Context, project, rel string, stored []domain.ProjectKnowledge, dryRun bool, sr *domain.KnowledgeSourceReport) {
	src, data, err := b.readSource(project, rel)
	if err != nil {
		sr.Status, sr.Error = domain.RefreshFailed, err.Error()
		if isMissingFile(err) {
			sr.Status, sr.Error = domain.RefreshMissing, ""
		}
		return
	}
	current := parseMarkdown(project, src, data)
	have := make(map[string]domain.ProjectKnowledge, len(stored))
	for _, e := range stored {
		have[entryKey(e)] = e
	}
	var write []domain.ProjectKnowledge
	for _, e := range current {
		old, ok := have[entryKey(e)]
		switch {
		case !ok:
			sr.Added++
		case old.Content != e.Content:
			sr.Updated++
		default:
			delete(have, entryKey(e))
			continue
		}
		delete(have, entryKey(e))
		write = append(write, e)
	}
	sr.Removed = len(have)
	if sr.Added+sr.Updated+sr.Removed == 0 {
		sr.Status = domain.RefreshUnchanged
		return
	}
	sr.Status = domain.RefreshChanged
	if dryRun {
		return
	}
	for _, e := range write {
		if _, err := b.IngestKnowledge(ctx, e); err != nil {
			sr.Status, sr.Error = domain.RefreshFailed, err.Error()
			return
		}
	}
	for _, gone := range have {
		if err := b.repo.DeleteKnowledge(ctx, gone.ID); err != nil {
			sr.Status, sr.Error = domain.RefreshFailed, err.Error()
			return
		}
	}
}

// isMissingFile reports whether reading a source failed because the file is not there.
func isMissingFile(err error) bool { return errors.Is(err, fs.ErrNotExist) }
