//go:build e2e

package e2e_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

type exportedEntry struct {
	ID          string `json:"id"`
	Topic       string `json:"topic"`
	Source      string `json:"source"`
	Content     string `json:"content"`
	ContentHash string `json:"contentHash"`
}

type refreshReport struct {
	DryRun       bool `json:"dryRun"`
	HybridSearch bool `json:"hybridSearch"`
	Problems     int  `json:"problems"`
	TotalEntries int  `json:"totalEntries"`
	Sources      []struct {
		Source  string `json:"source"`
		Status  string `json:"status"`
		Added   int    `json:"added"`
		Updated int    `json:"updated"`
		Removed int    `json:"removed"`
		Error   string `json:"error"`
	} `json:"sources"`
}

const longSection = " is a section with clearly more than twenty characters of text."

func knowledgeProject(t *testing.T, d *daemon) string {
	t.Helper()
	project := t.TempDir()
	mustWrite(t, filepath.Join(project, "CLAUDE.md"), "## Architecture\nThe architecture"+longSection+"\n\n## Glossary\nThe glossary"+longSection+"\n")
	mustWrite(t, filepath.Join(project, "NOTES.md"), "## Learning\nThe note"+longSection+"\n")
	for _, f := range []string{"CLAUDE.md", "NOTES.md"} {
		if code := d.do(http.MethodPost, "/api/brain/ingest", map[string]string{"projectPath": project, "filePath": f}, nil); code != http.StatusOK {
			t.Fatalf("ingest %s: HTTP %d\n%s", f, code, d.logs())
		}
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{"projectPath": project, "kind": "learning", "topic": "by hand", "content": "typed in by a person"}, nil); code != http.StatusCreated {
		t.Fatalf("store: HTTP %d", code)
	}
	return project
}

func (d *daemon) refresh(project string, dryRun bool) refreshReport {
	d.t.Helper()
	var rep refreshReport
	if code := d.do(http.MethodPost, "/api/brain/refresh", map[string]any{"projectPath": project, "dryRun": dryRun}, &rep); code != http.StatusOK {
		d.t.Fatalf("refresh: HTTP %d\n%s", code, d.logs())
	}
	return rep
}

// guarantee: K1
func TestKnowledgeLifecycleExportsWithProvenance(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := knowledgeProject(t, d)
	other := t.TempDir()
	d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{"projectPath": other, "kind": "learning", "topic": "elsewhere", "content": "another project"}, nil)

	var out struct {
		Version int             `json:"version"`
		Count   int             `json:"count"`
		Entries []exportedEntry `json:"entries"`
	}
	if code := d.do(http.MethodGet, "/api/brain/export?projectPath="+url.QueryEscape(project), nil, &out); code != http.StatusOK {
		t.Fatalf("export: HTTP %d\n%s", code, d.logs())
	}
	if out.Version != 1 || out.Count != 4 || len(out.Entries) != 4 {
		t.Fatalf("export = %+v", out)
	}
	sources := map[string]string{}
	for _, e := range out.Entries {
		sources[e.Topic] = e.Source
		if len(e.ContentHash) != 64 || e.Content == "" {
			t.Errorf("%s: hash %q content %q", e.Topic, e.ContentHash, e.Content)
		}
		if e.Topic == "elsewhere" {
			t.Error("the export holds an entry of another project")
		}
	}
	if sources["Architecture"] != "file:CLAUDE.md" || sources["by hand"] != "" {
		t.Errorf("sources = %v", sources)
	}
}

// guarantee: K2
func TestKnowledgeLifecycleRefreshReportsThenApplies(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := knowledgeProject(t, d)

	rep := d.refresh(project, true)
	if rep.Problems != 0 || rep.HybridSearch || !rep.DryRun {
		t.Fatalf("a fresh project has no problems and no embeddings: %+v", rep)
	}
	mustWrite(t, filepath.Join(project, "CLAUDE.md"), "## Architecture\nThe architecture was rewritten and"+longSection+"\n\n## Conventions\nA new convention"+longSection+"\n")
	if err := os.Remove(filepath.Join(project, "NOTES.md")); err != nil {
		t.Fatal(err)
	}

	status := func(r refreshReport, source string) (s struct {
		Source, Status          string
		Added, Updated, Removed int
		Error                   string
	}) {
		for _, x := range r.Sources {
			if x.Source == source {
				return struct {
					Source, Status          string
					Added, Updated, Removed int
					Error                   string
				}{x.Source, x.Status, x.Added, x.Updated, x.Removed, x.Error}
			}
		}
		t.Fatalf("no report for %s in %+v", source, r)
		return
	}
	dry := d.refresh(project, true)
	if c := status(dry, "file:CLAUDE.md"); c.Status != "changed" || c.Added != 1 || c.Updated != 1 || c.Removed != 1 {
		t.Errorf("CLAUDE.md = %+v", c)
	}
	if n := status(dry, "file:NOTES.md"); n.Status != "missing" || dry.Problems != 1 {
		t.Errorf("NOTES.md = %+v, problems %d", n, dry.Problems)
	}
	if again := d.refresh(project, true); again.TotalEntries != dry.TotalEntries {
		t.Errorf("a dry run changed the project: %d -> %d entries", dry.TotalEntries, again.TotalEntries)
	}

	d.refresh(project, false)
	after := d.refresh(project, true)
	if c := status(after, "file:CLAUDE.md"); c.Status != "unchanged" {
		t.Errorf("a second refresh must find nothing to do: %+v", c)
	}
	var entries []exportedEntry
	d.do(http.MethodGet, "/api/brain/knowledge?projectPath="+url.QueryEscape(project), nil, &entries)
	topics := map[string]bool{}
	for _, e := range entries {
		topics[e.Topic] = true
	}
	if topics["Glossary"] || !topics["Conventions"] || !topics["Learning (NOTES.md)"] && !topics["Learning"] {
		t.Errorf("topics after refresh = %v", topics)
	}
}

// guarantee: K3
func TestKnowledgeLifecyclePurgeDeletesOnlyWhatIsSelected(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := knowledgeProject(t, d)

	for name, body := range map[string]map[string]any{
		"no filter":    {"projectPath": project},
		"all + filter": {"projectPath": project, "all": true, "kind": "learning"},
		"bad kind":     {"projectPath": project, "kind": "nonsense"},
		"no project":   {"kind": "learning"},
	} {
		if code := d.do(http.MethodPost, "/api/brain/knowledge/purge", body, nil); code != http.StatusBadRequest {
			t.Errorf("%s: HTTP %d, want 400", name, code)
		}
	}
	count := func() int {
		var out struct{ Count int }
		d.do(http.MethodGet, "/api/brain/export?projectPath="+url.QueryEscape(project), nil, &out)
		return out.Count
	}
	if count() != 4 {
		t.Fatalf("refused purges deleted entries: %d left", count())
	}
	var res struct{ Deleted int }
	if code := d.do(http.MethodPost, "/api/brain/knowledge/purge", map[string]any{"projectPath": project, "source": "file:CLAUDE.md"}, &res); code != http.StatusOK || res.Deleted != 2 || count() != 2 {
		t.Errorf("purge by source: HTTP %d, %+v, %d left", code, res, count())
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge/purge", map[string]any{"projectPath": project, "olderThanDays": 30}, &res); code != http.StatusOK || res.Deleted != 0 || count() != 2 {
		t.Errorf("nothing is older than 30 days: HTTP %d, %+v, %d left", code, res, count())
	}
	if code := d.do(http.MethodPost, "/api/brain/knowledge/purge", map[string]any{"projectPath": project, "all": true}, &res); code != http.StatusOK || res.Deleted != 2 || count() != 0 {
		t.Errorf("purge all: HTTP %d, %+v, %d left", code, res, count())
	}
}

// guarantee: K4
func TestKnowledgeLifecycleStaysInsideTheProject(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	project := filepath.Join(root, "p")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	d := startDaemon(t, nil, daemonOpts{env: []string{"NEXUS_WORKSPACE_ROOTS=" + root}})
	d.waitHealthy()
	for name, call := range map[string]func() int{
		"export": func() int {
			return d.do(http.MethodGet, "/api/brain/export?projectPath="+url.QueryEscape(outside), nil, nil)
		},
		"purge": func() int {
			return d.do(http.MethodPost, "/api/brain/knowledge/purge", map[string]any{"projectPath": outside, "all": true}, nil)
		},
		"refresh": func() int {
			return d.do(http.MethodPost, "/api/brain/refresh", map[string]any{"projectPath": outside}, nil)
		},
	} {
		if code := call(); code != http.StatusForbidden {
			t.Errorf("%s outside the workspace: HTTP %d, want 403", name, code)
		}
	}

	// A source that points out of the project is never read.
	mustWrite(t, filepath.Join(outside, "secret.md"), "## Secret\nThe secret"+longSection+"\n")
	var stored struct{ ID string }
	d.do(http.MethodPost, "/api/brain/knowledge", map[string]any{
		"projectPath": project, "kind": "learning", "topic": "t", "content": "c", "source": "file:" + filepath.Join(outside, "secret.md"),
	}, &stored)
	rep := d.refresh(project, false)
	if rep.Problems != 1 || len(rep.Sources) != 1 || rep.Sources[0].Status != "failed" {
		t.Errorf("an outside source must fail visibly: %+v", rep)
	}
}
