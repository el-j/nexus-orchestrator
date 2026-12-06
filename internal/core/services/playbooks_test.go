package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
)

func TestPlaybooks_GuidanceFamiliesAndMultiModelPanel(t *testing.T) {
	// 1. Playbook guidance strings
	for _, tc := range []struct {
		pb   domain.AutoPlaybook
		want string
	}{
		{domain.PlaybookBugFix, "Reproduce the defect"},
		{domain.PlaybookRefactor, "blast radius"},
		{domain.PlaybookInvestigate, "Read-only investigation"},
		{domain.PlaybookFeature, ""},
	} {
		if got := playbookPromptGuidance(tc.pb); tc.want == "" && got != "" || tc.want != "" && !strings.Contains(got, tc.want) {
			t.Fatalf("playbookPromptGuidance(%q) = %q, want substring %q", tc.pb, got, tc.want)
		}
	}

	// 2. Model family bucketing
	for model, want := range map[string]string{
		"claude-opus-5.5": "claude",
		"gpt-5.3-codex":   "openai",
		"gemini-4-neon":   "gemini",
		"grok-4.7":        "grok",
		"qwen3-coder":     "qwen3-coder",
	} {
		if got := modelFamilyName(model); got != want {
			t.Fatalf("modelFamilyName(%q) = %q, want %q", model, got, want)
		}
	}

	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	// 3. selectReviewPanel: empty without providers; deduplicates same family and caps at 3 distinct families.
	orchNone := NewOrchestrator(NewDiscoveryService(), repo, fs_writer.New(), nil)
	t.Cleanup(orchNone.Stop)
	if rev := orchNone.reviewDiffWithPanel(context.Background(), nil, domain.AutoModeRequest{ProjectPath: t.TempDir()}, "diff"); rev != "" {
		t.Fatalf("expected empty panel result without providers, got %q", rev)
	}

	opus := &namedMockLLM{name: "vscode-copilot-claude-opus-5.5", model: "claude-opus-5.5", autoTestLLM: autoTestLLM{replies: []string{"REVISE: check nil"}}}
	sonnet := &namedMockLLM{name: "vscode-copilot-claude-sonnet-5.5", model: "claude-sonnet-5.5", autoTestLLM: autoTestLLM{replies: []string{"APPROVE"}}}
	gemini := &namedMockLLM{name: "vscode-copilot-gemini-4-neon", model: "gemini-4-neon", autoTestLLM: autoTestLLM{replies: []string{"REVISE: add test"}}}
	gpt := &namedMockLLM{name: "vscode-copilot-gpt-5.3-codex", model: "gpt-5.3-codex", autoTestLLM: autoTestLLM{err: errors.New("timeout")}}
	grok := &namedMockLLM{name: "vscode-copilot-grok-4.7", model: "grok-4.7", autoTestLLM: autoTestLLM{replies: []string{"APPROVE"}}}

	orchPanel := NewOrchestrator(NewDiscoveryService(opus, sonnet, gemini, gpt, grok), repo, fs_writer.New(), nil)
	t.Cleanup(orchPanel.Stop)

	gitDir := initTempGitRepo(t)
	_ = os.WriteFile(filepath.Join(gitDir, "main.go"), []byte("package main\n// panel change\n"), 0o600)
	st := &autoRunState{ctx: context.Background(), cancel: func() {}, run: domain.AutoModeRun{ID: "p1"}}
	merged := orchPanel.reviewDiffWithPanel(context.Background(), st, domain.AutoModeRequest{ProjectPath: gitDir, Goal: "ship", ReviewPanel: true}, "diff")
	if !strings.Contains(merged, "check nil") || !strings.Contains(merged, "add test") {
		t.Fatalf("expected merged multi-family REVISE findings, got %q", merged)
	}
	if st.snapshot().ActiveRole != "review-panel" {
		t.Fatalf("expected ActiveRole=review-panel, got %q", st.snapshot().ActiveRole)
	}

	// Also exercise autoReviewAndSignOff with ReviewPanel: true
	opus.idx, gemini.idx, gpt.err = 0, 0, nil
	opus.replies = []string{"APPROVE"}
	gemini.replies = []string{"APPROVE"}
	gpt.replies = []string{"APPROVE"}
	if msg := orchPanel.autoReviewAndSignOff(context.Background(), st, domain.AutoModeRequest{ProjectPath: gitDir, Goal: "ship", ReviewPanel: true, MaxRepairAttempts: 1}, ""); msg != "" {
		t.Fatalf("expected panel APPROVE to return empty, got %q", msg)
	}

	// 4. Investigate playbook routes planned tasks to read-only scout and skips verify/review.
	origPoll := autoPollInterval
	autoPollInterval = 10 * time.Millisecond
	t.Cleanup(func() { autoPollInterval = origPoll })

	invLLM := &namedMockLLM{
		name:  "vscode-copilot-claude-haiku-5.5",
		model: "claude-haiku-5.5",
		autoTestLLM: autoTestLLM{replies: []string{
			`[{"instruction":"map entry points","role":"coder"}]`,
			"```nexus-tool\n{\"tool\":\"finish\",\"summary\":\"mapped\"}\n```",
		}},
	}
	orchInv := NewOrchestrator(NewDiscoveryService(invLLM), repo, fs_writer.New(), nil)
	t.Cleanup(orchInv.Stop)
	run, err := orchInv.StartAutoMode(context.Background(), domain.AutoModeRequest{
		ProjectPath: gitDir,
		Goal:        "investigate how main.go works",
		Playbook:    domain.PlaybookInvestigate,
	})
	if err != nil {
		t.Fatal(err)
	}
	settled := waitAutoRun(t, orchInv, run.ID)
	if settled.Phase != domain.AutoPhaseCompleted || settled.Playbook != domain.PlaybookInvestigate {
		t.Fatalf("unexpected investigate run: %+v", settled)
	}
}
