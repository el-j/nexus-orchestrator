package services_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

// upsertRepo is a knowledge repository that, like the SQLite one, replaces an entry with the same
// project, kind and topic, and can be made to fail.
type upsertRepo struct {
	mockKnowledgeRepo
	failSave, failList, failDelete bool
	listCalls, failListFromCall    int // when set, GetByProject fails from that call on
}

func (r *upsertRepo) SaveKnowledge(_ context.Context, k domain.ProjectKnowledge) error {
	if r.failSave {
		return errors.New("save failed")
	}
	for i, e := range r.entries {
		if e.ProjectPath == k.ProjectPath && e.Kind == k.Kind && e.Topic == k.Topic {
			k.CreatedAt = e.CreatedAt
			r.entries[i] = k
			return nil
		}
	}
	r.entries = append(r.entries, k)
	return nil
}

func (r *upsertRepo) GetByProject(ctx context.Context, p string) ([]domain.ProjectKnowledge, error) {
	r.listCalls++
	if r.failList || (r.failListFromCall > 0 && r.listCalls >= r.failListFromCall) {
		return nil, errors.New("list failed")
	}
	return r.mockKnowledgeRepo.GetByProject(ctx, p)
}

func (r *upsertRepo) DeleteKnowledge(ctx context.Context, id string) error {
	if r.failDelete {
		return errors.New("delete failed")
	}
	return r.mockKnowledgeRepo.DeleteKnowledge(ctx, id)
}

type fixedEmbedder struct{}

func (fixedEmbedder) Embed(context.Context, string) ([]float32, error) { return []float32{1, 2}, nil }

const sectionBody = "this section has more than twenty characters of content"

func lifecycleSetup(t *testing.T) (ports.KnowledgeLifecycle, *services.BrainServiceImpl, *upsertRepo, string) {
	t.Helper()
	repo := &upsertRepo{}
	brain := services.NewBrainService(repo, nil)
	project := t.TempDir()
	return brain, brain, repo, project
}

func writeDoc(t *testing.T, project, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestExportKnowledgeCarriesProvenanceAndAHashAndNoEmbedding(t *testing.T) {
	life, brain, _, project := lifecycleSetup(t)
	brain.SetEmbeddingProvider(fixedEmbedder{})
	writeDoc(t, project, "CLAUDE.md", "# T\n\nintro text that is long enough to keep\n\n## Architecture\n"+sectionBody+"\n")
	if _, err := brain.IngestFromFile(context.Background(), project, "CLAUDE.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := brain.IngestKnowledge(context.Background(), domain.ProjectKnowledge{ProjectPath: project, Kind: domain.KnowledgeLearning, Topic: "by hand", Content: "x"}); err != nil {
		t.Fatal(err)
	}
	out, err := life.ExportKnowledge(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != domain.KnowledgeExportVersion || out.Count != 3 || len(out.Entries) != 3 || out.ProjectPath != project || out.ExportedAt.IsZero() {
		t.Fatalf("export = %+v", out)
	}
	for _, e := range out.Entries {
		if len(e.ContentHash) != 64 {
			t.Errorf("%s: hash %q is not a sha256", e.Topic, e.ContentHash)
		}
		if e.Topic == "by hand" && e.Source != "" {
			t.Errorf("a hand-written entry has no source, got %q", e.Source)
		}
		if e.Topic == "Architecture" && e.Source != "file:CLAUDE.md" {
			t.Errorf("source = %q", e.Source)
		}
	}
	if _, err := life.ExportKnowledge(context.Background(), " "); err == nil {
		t.Error("an export needs a project")
	}
}

func TestExportKnowledgeReportsAStoreFailure(t *testing.T) {
	life, _, repo, project := lifecycleSetup(t)
	repo.failList = true
	if _, err := life.ExportKnowledge(context.Background(), project); err == nil {
		t.Error("a failing store must fail the export")
	}
}

func seedEntries(t *testing.T, repo *upsertRepo, project string) {
	t.Helper()
	old := time.Now().AddDate(0, 0, -40)
	repo.entries = []domain.ProjectKnowledge{
		{ID: "a", ProjectPath: project, Kind: domain.KnowledgeLearning, Topic: "a", Source: "file:CLAUDE.md", UpdatedAt: old},
		{ID: "b", ProjectPath: project, Kind: domain.KnowledgeLearning, Topic: "b", Source: "upload:x.md", UpdatedAt: time.Now()},
		{ID: "c", ProjectPath: project, Kind: domain.KnowledgeConvention, Topic: "c", Source: "file:docs/a.md", UpdatedAt: time.Now()},
		{ID: "other", ProjectPath: "/other", Kind: domain.KnowledgeLearning, Topic: "o", UpdatedAt: old},
	}
}

func TestPurgeKnowledgeDeletesOnlyWhatTheFilterSelects(t *testing.T) {
	for name, tc := range map[string]struct {
		purge domain.KnowledgePurge
		want  int
		left  []string
	}{
		"by kind":        {domain.KnowledgePurge{Kind: domain.KnowledgeLearning}, 2, []string{"c", "other"}},
		"by exact":       {domain.KnowledgePurge{Source: "upload:x.md"}, 1, []string{"a", "c", "other"}},
		"by prefix":      {domain.KnowledgePurge{Source: "file:*"}, 2, []string{"b", "other"}},
		"by age":         {domain.KnowledgePurge{OlderThanDays: 30}, 1, []string{"b", "c", "other"}},
		"filters and":    {domain.KnowledgePurge{Kind: domain.KnowledgeLearning, OlderThanDays: 30}, 1, []string{"b", "c", "other"}},
		"all":            {domain.KnowledgePurge{All: true}, 3, []string{"other"}},
		"nothing found":  {domain.KnowledgePurge{Source: "nowhere"}, 0, []string{"a", "b", "c", "other"}},
		"other projects": {domain.KnowledgePurge{Kind: domain.KnowledgeGlossary}, 0, []string{"a", "b", "c", "other"}},
	} {
		t.Run(name, func(t *testing.T) {
			life, _, repo, project := lifecycleSetup(t)
			seedEntries(t, repo, project)
			tc.purge.ProjectPath = project
			res, err := life.PurgeKnowledge(context.Background(), tc.purge)
			if err != nil || res.Deleted != tc.want {
				t.Fatalf("res = %+v, err = %v, want %d deleted", res, err, tc.want)
			}
			var left []string
			for _, e := range repo.entries {
				left = append(left, e.ID)
			}
			if strings.Join(left, ",") != strings.Join(tc.left, ",") {
				t.Errorf("left = %v, want %v", left, tc.left)
			}
		})
	}
}

func TestPurgeKnowledgeRefusesAnUnderspecifiedOrContradictoryRequest(t *testing.T) {
	life, _, repo, project := lifecycleSetup(t)
	seedEntries(t, repo, project)
	for name, p := range map[string]domain.KnowledgePurge{
		"no project":   {Kind: domain.KnowledgeLearning},
		"no filter":    {ProjectPath: project},
		"all + filter": {ProjectPath: project, All: true, Kind: domain.KnowledgeLearning},
		"bad kind":     {ProjectPath: project, Kind: "nonsense"},
		"negative age": {ProjectPath: project, OlderThanDays: -1},
	} {
		if _, err := life.PurgeKnowledge(context.Background(), p); err == nil {
			t.Errorf("%s: must be refused", name)
		}
	}
	if len(repo.entries) != 4 {
		t.Errorf("a refused purge deleted entries: %d left", len(repo.entries))
	}
}

func TestPurgeKnowledgeReportsStoreFailuresAndWhatWasDeletedBeforeThem(t *testing.T) {
	life, _, repo, project := lifecycleSetup(t)
	seedEntries(t, repo, project)
	repo.failList = true
	if _, err := life.PurgeKnowledge(context.Background(), domain.KnowledgePurge{ProjectPath: project, All: true}); err == nil {
		t.Error("a failing list must fail the purge")
	}
	repo.failList, repo.failDelete = false, true
	if _, err := life.PurgeKnowledge(context.Background(), domain.KnowledgePurge{ProjectPath: project, All: true}); err == nil {
		t.Error("a failing delete must fail the purge")
	}
}

func TestRefreshKnowledgeSeesChangedMissingAndManualSources(t *testing.T) {
	life, brain, repo, project := lifecycleSetup(t)
	brain.SetEmbeddingProvider(fixedEmbedder{})
	writeDoc(t, project, "CLAUDE.md", "## Architecture\n"+sectionBody+"\n\n## Glossary\nterm: a word with a long enough definition\n")
	writeDoc(t, project, "gone.md", "## Learning\n"+sectionBody+" about the gone file\n")
	for _, f := range []string{"CLAUDE.md", "gone.md"} {
		if _, err := brain.IngestFromFile(context.Background(), project, f); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := brain.IngestContent(context.Background(), project, "up.md", "## Notes\n"+sectionBody+" uploaded\n"); err != nil {
		t.Fatal(err)
	}

	// Nothing changed: everything is unchanged or not refreshable, and the brain says it is hybrid.
	rep, err := life.RefreshKnowledge(context.Background(), project, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.HybridSearch || rep.EmbeddedEntries != 4 || rep.TotalEntries != 4 || rep.Problems != 0 || !rep.DryRun {
		t.Fatalf("report = %+v", rep)
	}
	status := map[string]string{}
	for _, s := range rep.Sources {
		status[s.Source] = s.Status
	}
	if status["file:CLAUDE.md"] != domain.RefreshUnchanged || status["upload:up.md"] != domain.RefreshManual {
		t.Errorf("statuses = %v", status)
	}

	// The doc changes (one section edited, one removed, one added) and one file disappears.
	writeDoc(t, project, "CLAUDE.md", "## Architecture\nthe architecture section was rewritten entirely\n\n## Conventions\nanother new section with enough text\n")
	if err := os.Remove(filepath.Join(project, "gone.md")); err != nil {
		t.Fatal(err)
	}
	dry, err := life.RefreshKnowledge(context.Background(), project, true)
	if err != nil {
		t.Fatal(err)
	}
	before := len(repo.entries)
	var claude, gone domain.KnowledgeSourceReport
	for _, s := range dry.Sources {
		switch s.Source {
		case "file:CLAUDE.md":
			claude = s
		case "file:gone.md":
			gone = s
		}
	}
	if claude.Status != domain.RefreshChanged || claude.Added != 1 || claude.Updated != 1 || claude.Removed != 1 {
		t.Errorf("claude = %+v", claude)
	}
	if gone.Status != domain.RefreshMissing || dry.Problems != 1 || len(repo.entries) != before {
		t.Errorf("gone = %+v, problems = %d, a dry run must not write (%d vs %d entries)", gone, dry.Problems, len(repo.entries), before)
	}

	// Applying it makes the brain match the file; the missing source's entries stay.
	applied, err := life.RefreshKnowledge(context.Background(), project, false)
	if err != nil || applied.DryRun {
		t.Fatalf("applied = %+v, %v", applied, err)
	}
	topics := map[string]bool{}
	for _, e := range repo.entries {
		topics[e.Topic] = true
	}
	if topics["Glossary"] || !topics["Conventions"] || !topics["Learning (gone.md)"] {
		t.Errorf("topics after refresh = %v", topics)
	}
	again, _ := life.RefreshKnowledge(context.Background(), project, true)
	for _, s := range again.Sources {
		if s.Source == "file:CLAUDE.md" && s.Status != domain.RefreshUnchanged {
			t.Errorf("a second refresh must find nothing to do: %+v", s)
		}
	}
}

func TestRefreshKnowledgeMakesFailuresVisible(t *testing.T) {
	life, brain, repo, project := lifecycleSetup(t)
	writeDoc(t, project, "CLAUDE.md", "## Architecture\n"+sectionBody+"\n")
	if _, err := brain.IngestFromFile(context.Background(), project, "CLAUDE.md"); err != nil {
		t.Fatal(err)
	}
	writeDoc(t, project, "CLAUDE.md", "## Architecture\nchanged content that is long enough\n")

	repo.failSave = true
	rep, err := life.RefreshKnowledge(context.Background(), project, false)
	if err != nil || rep.Problems != 1 || rep.Sources[0].Status != domain.RefreshFailed || rep.Sources[0].Error == "" {
		t.Fatalf("a failed save must be reported on the source: %+v, %v", rep, err)
	}
	repo.failSave, repo.failDelete = false, true
	writeDoc(t, project, "CLAUDE.md", "## Other\nanother section that is long enough\n")
	rep, _ = life.RefreshKnowledge(context.Background(), project, false)
	if rep.Problems != 1 || rep.Sources[0].Status != domain.RefreshFailed {
		t.Errorf("a failed delete must be reported on the source: %+v", rep)
	}
	repo.failList = true
	if _, err := life.RefreshKnowledge(context.Background(), project, true); err == nil {
		t.Error("a failing list must fail the refresh")
	}
	if _, err := life.RefreshKnowledge(context.Background(), " ", true); err == nil {
		t.Error("a refresh needs a project")
	}
}

func TestRefreshKnowledgeDoesNotFollowASourceOutOfTheProject(t *testing.T) {
	life, _, repo, project := lifecycleSetup(t)
	outside := t.TempDir()
	writeDoc(t, outside, "secret.md", "## Secret\n"+sectionBody+"\n")
	repo.entries = []domain.ProjectKnowledge{{ID: "x", ProjectPath: project, Kind: domain.KnowledgeLearning, Topic: "t", Source: "file:" + filepath.Join(outside, "secret.md")}}
	rep, err := life.RefreshKnowledge(context.Background(), project, false)
	if err != nil || rep.Sources[0].Status != domain.RefreshFailed {
		t.Errorf("a source outside the project must fail, not be read: %+v, %v", rep, err)
	}
}

func TestRefreshKnowledgeReportsAFailureToCountTheResult(t *testing.T) {
	life, brain, repo, project := lifecycleSetup(t)
	writeDoc(t, project, "CLAUDE.md", "## Architecture\n"+sectionBody+"\n")
	if _, err := brain.IngestFromFile(context.Background(), project, "CLAUDE.md"); err != nil {
		t.Fatal(err)
	}
	repo.listCalls, repo.failListFromCall = 0, 2
	if _, err := life.RefreshKnowledge(context.Background(), project, false); err == nil {
		t.Error("a store that fails after the refresh must be reported")
	}
}
