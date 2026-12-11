package cli_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// lifecycleBrain is a brain with the knowledge lifecycle operations.
type lifecycleBrain struct {
	mockBrainService
	err    error
	purged domain.KnowledgePurge
	dryRun bool
}

func (l *lifecycleBrain) ExportKnowledge(_ context.Context, p string) (domain.KnowledgeExport, error) {
	return domain.KnowledgeExport{Version: 1, ProjectPath: p, Count: 2}, l.err
}

func (l *lifecycleBrain) PurgeKnowledge(_ context.Context, p domain.KnowledgePurge) (domain.KnowledgePurgeResult, error) {
	l.purged = p
	return domain.KnowledgePurgeResult{Deleted: 4}, l.err
}

func (l *lifecycleBrain) RefreshKnowledge(_ context.Context, p string, dryRun bool) (domain.KnowledgeRefresh, error) {
	l.dryRun = dryRun
	return domain.KnowledgeRefresh{ProjectPath: p, DryRun: dryRun}, l.err
}

func TestBrainLifecycleCommandsPrintTheirResult(t *testing.T) {
	brain := &lifecycleBrain{}
	out, err := execute(&mockOrchestrator{}, brain, "brain", "export", "--project", "/p")
	if err != nil || !strings.Contains(out, `"count": 2`) {
		t.Errorf("export: %q %v", out, err)
	}
	out, err = execute(&mockOrchestrator{}, brain, "brain", "purge", "--project", "/p", "--kind", "learning", "--source", "file:*", "--older-than-days", "30")
	if err != nil || !strings.Contains(out, `"deleted": 4`) {
		t.Errorf("purge: %q %v", out, err)
	}
	if brain.purged.ProjectPath != "/p" || brain.purged.Kind != domain.KnowledgeLearning || brain.purged.Source != "file:*" || brain.purged.OlderThanDays != 30 || brain.purged.All {
		t.Errorf("purge request = %+v", brain.purged)
	}
	if _, err = execute(&mockOrchestrator{}, brain, "brain", "purge", "--project", "/p", "--all"); err != nil || !brain.purged.All {
		t.Errorf("purge --all: %v %+v", err, brain.purged)
	}
	out, err = execute(&mockOrchestrator{}, brain, "brain", "refresh", "--project", "/p", "--dry-run")
	if err != nil || !brain.dryRun || !strings.Contains(out, `"dryRun": true`) {
		t.Errorf("refresh: %q %v dry=%v", out, err, brain.dryRun)
	}
}

func TestBrainLifecycleCommandsReportFailures(t *testing.T) {
	for _, args := range [][]string{
		{"brain", "export", "--project", "/p"},
		{"brain", "purge", "--project", "/p", "--all"},
		{"brain", "refresh", "--project", "/p"},
	} {
		if _, err := execute(&mockOrchestrator{}, &lifecycleBrain{err: errors.New("store down")}, args...); err == nil || !strings.Contains(err.Error(), "store down") {
			t.Errorf("%v: %v", args, err)
		}
		if _, err := execute(&mockOrchestrator{}, &mockBrainService{}, args...); err == nil || !strings.Contains(err.Error(), "no knowledge lifecycle") {
			t.Errorf("%v on a brain without lifecycle: %v", args, err)
		}
	}
}
