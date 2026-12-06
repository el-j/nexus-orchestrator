package fakes

import (
	"context"
	"sync"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// Brain is a scriptable ports.BrainService: every operation succeeds with
// canned data unless errs[<MethodName>] is set.
type Brain struct {
	mu   sync.Mutex
	errs map[string]error
}

func NewBrain() *Brain { return &Brain{errs: map[string]error{}} }

func (f *Brain) FailWith(op string, err error) *Brain {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.errs[op] = err
	return f
}

func (f *Brain) op(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.errs[name]
}

func (f *Brain) GetContext(context.Context, domain.ContextQuery) (domain.ContextResponse, error) {
	return domain.ContextResponse{TokensUsed: 5}, f.op("GetContext")
}
func (f *Brain) GetFocusedContext(context.Context, domain.ContextQuery) (domain.ContextResponse, error) {
	return domain.ContextResponse{TokensUsed: 5}, f.op("GetFocusedContext")
}
func (f *Brain) IngestKnowledge(_ context.Context, k domain.ProjectKnowledge) (domain.ProjectKnowledge, error) {
	return k, f.op("IngestKnowledge")
}
func (f *Brain) IngestFromFile(context.Context, string, string) (int, error) {
	return 2, f.op("IngestFromFile")
}
func (f *Brain) IngestContent(context.Context, string, string, string) (int, error) {
	return 2, f.op("IngestContent")
}
func (f *Brain) SearchKnowledge(context.Context, string, string, int) ([]domain.ContextSection, error) {
	return []domain.ContextSection{{Topic: "t"}}, f.op("SearchKnowledge")
}
func (f *Brain) GetFileMap(context.Context, string, string) ([]string, error) {
	return []string{"a.go"}, f.op("GetFileMap")
}
func (f *Brain) InitProject(context.Context, string, string) (domain.BrainStatus, error) {
	return domain.BrainStatus{Initialized: true}, f.op("InitProject")
}
func (f *Brain) GetStatus(context.Context, string) (domain.BrainStatus, error) {
	return domain.BrainStatus{Initialized: true}, f.op("GetStatus")
}
func (f *Brain) ListKnowledge(context.Context, string, string) ([]domain.ProjectKnowledge, error) {
	return []domain.ProjectKnowledge{{ID: "k1"}}, f.op("ListKnowledge")
}
func (f *Brain) DeleteKnowledge(context.Context, string) error { return f.op("DeleteKnowledge") }
func (f *Brain) GetOnboardingContext(context.Context, string, int) (string, error) {
	return "welcome", f.op("GetOnboardingContext")
}

func (f *Brain) ExportKnowledge(_ context.Context, p string) (domain.KnowledgeExport, error) {
	return domain.KnowledgeExport{Version: domain.KnowledgeExportVersion, ProjectPath: p, Count: 1, Entries: []domain.KnowledgeExportEntry{{ID: "k1"}}}, f.op("ExportKnowledge")
}
func (f *Brain) PurgeKnowledge(context.Context, domain.KnowledgePurge) (domain.KnowledgePurgeResult, error) {
	return domain.KnowledgePurgeResult{Deleted: 3}, f.op("PurgeKnowledge")
}
func (f *Brain) RefreshKnowledge(_ context.Context, p string, dryRun bool) (domain.KnowledgeRefresh, error) {
	return domain.KnowledgeRefresh{ProjectPath: p, DryRun: dryRun, Sources: []domain.KnowledgeSourceReport{{Source: "file:CLAUDE.md", Status: domain.RefreshUnchanged}}}, f.op("RefreshKnowledge")
}

var _ ports.BrainService = (*Brain)(nil)
var _ ports.KnowledgeLifecycle = (*Brain)(nil)
