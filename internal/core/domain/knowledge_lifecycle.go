package domain

import (
	"errors"
	"time"
)

// ErrInvalidRequest marks a knowledge request that is malformed or selects nothing sensible; callers
// answer it as a bad request.
var ErrInvalidRequest = errors.New("invalid request")

// KnowledgeExportVersion is the format version of KnowledgeExport.
const KnowledgeExportVersion = 1

// KnowledgeExportEntry is one knowledge entry in an export: what is stored, where it came from and a hash
// of its content, so an importer can tell whether two copies are the same. Embeddings are not exported;
// they are derived and are rebuilt by the importing brain.
type KnowledgeExportEntry struct {
	ID          string        `json:"id"`
	Kind        KnowledgeKind `json:"kind"`
	Topic       string        `json:"topic"`
	Content     string        `json:"content"`
	Source      string        `json:"source,omitempty"`
	ContentHash string        `json:"contentHash"`
	TokenCount  int           `json:"tokenCount"`
	Relevance   float64       `json:"relevanceScore"`
	CreatedAt   time.Time     `json:"createdAt"`
	UpdatedAt   time.Time     `json:"updatedAt"`
}

// KnowledgeExport is everything the brain knows about one project, as plain data.
type KnowledgeExport struct {
	Version     int                    `json:"version"`
	ProjectPath string                 `json:"projectPath"`
	ExportedAt  time.Time              `json:"exportedAt"`
	Count       int                    `json:"count"`
	Entries     []KnowledgeExportEntry `json:"entries"`
}

// KnowledgePurge selects the entries of a project to delete. At least one filter must be set; deleting a
// whole project's knowledge takes All, so it cannot happen by leaving a field out.
type KnowledgePurge struct {
	ProjectPath string        `json:"projectPath"`
	Kind        KnowledgeKind `json:"kind,omitempty"`
	// Source matches entries whose source equals it, or starts with it when it ends in "*".
	Source string `json:"source,omitempty"`
	// OlderThanDays matches entries not updated for that many days (the retention filter).
	OlderThanDays int `json:"olderThanDays,omitempty"`
	// All deletes every entry of the project; it cannot be combined with another filter.
	All bool `json:"all,omitempty"`
}

// KnowledgePurgeResult says how many entries a purge deleted.
type KnowledgePurgeResult struct {
	Deleted int `json:"deleted"`
}

// Outcomes of refreshing one knowledge source.
const (
	// RefreshUnchanged means the file still yields exactly the stored entries.
	RefreshUnchanged = "unchanged"
	// RefreshChanged means the file differs from what is stored (applied, unless the refresh was a dry run).
	RefreshChanged = "changed"
	// RefreshMissing means the file is gone; its entries are kept and a purge can remove them.
	RefreshMissing = "missing"
	// RefreshFailed means the file could not be read or stored; Error says why.
	RefreshFailed = "failed"
	// RefreshManual means the source is not a file (an upload or a hand-written entry) and cannot be refreshed.
	RefreshManual = "not-refreshable"
)

// KnowledgeSourceReport is the state of one source of knowledge in a refresh.
type KnowledgeSourceReport struct {
	Source  string `json:"source"`
	Status  string `json:"status"`
	Entries int    `json:"entries"`
	Added   int    `json:"added,omitempty"`
	Updated int    `json:"updated,omitempty"`
	Removed int    `json:"removed,omitempty"`
	Error   string `json:"error,omitempty"`
}

// KnowledgeRefresh reports what a refresh found, and what it did unless it was a dry run.
type KnowledgeRefresh struct {
	ProjectPath string                  `json:"projectPath"`
	DryRun      bool                    `json:"dryRun"`
	Sources     []KnowledgeSourceReport `json:"sources"`
	// TotalEntries is how many entries the project has after the refresh.
	TotalEntries int `json:"totalEntries"`
	// EmbeddedEntries is how many of them carry an embedding.
	EmbeddedEntries int `json:"embeddedEntries"`
	// HybridSearch says whether an embedding provider is configured. Without one, search is BM25 only.
	HybridSearch bool `json:"hybridSearch"`
	// Problems counts the sources that are missing or failed.
	Problems int `json:"problems"`
}
