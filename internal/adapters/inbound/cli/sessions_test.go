package cli_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// sessionsOrch scripts the two session calls the `sessions` command makes.
type sessionsOrch struct {
	mockOrchestrator
	list    []domain.AISession
	listErr error
	setErr  error
	got     [3]string
}

func (s *sessionsOrch) ListAISessions(context.Context) ([]domain.AISession, error) {
	return s.list, s.listErr
}

func (s *sessionsOrch) SetAISessionPreference(_ context.Context, id, provider, model string) (domain.AISession, error) {
	s.got = [3]string{id, provider, model}
	return domain.AISession{ID: id, AgentName: "Copilot", PreferredProvider: provider, PreferredModel: model}, s.setErr
}

func TestSessionsList(t *testing.T) {
	orch := &sessionsOrch{list: []domain.AISession{
		{ID: "s1", AgentName: "Copilot", Status: domain.SessionStatusActive, PreferredProvider: "Claude", PreferredModel: "opus"},
		{ID: "s2", AgentName: "Cursor", Status: domain.SessionStatusActive},
		{ID: "s3", AgentName: "Zed", Status: domain.SessionStatusIdle, PreferredProvider: "Ollama"},
	}}
	out, err := execute(orch, nil, "sessions", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"s1", "Copilot", "Claude / opus", "s2", "Cursor", "—", "s3", "Zed", "Ollama"} {
		if !strings.Contains(out, want) {
			t.Errorf("list output misses %q:\n%s", want, out)
		}
	}
	orch.listErr = errors.New("down")
	if _, err := execute(orch, nil, "sessions", "list"); err == nil {
		t.Fatal("a failing list must fail the command")
	}
}

func TestSessionsSet(t *testing.T) {
	orch := &sessionsOrch{}
	out, err := execute(orch, nil, "sessions", "set", "s1", "--provider", "Claude", "--model", "opus")
	if err != nil {
		t.Fatal(err)
	}
	if orch.got != [3]string{"s1", "Claude", "opus"} || !strings.Contains(out, "Claude / opus") {
		t.Fatalf("got %v, out %q", orch.got, out)
	}
	out, err = execute(orch, nil, "sessions", "set", "s1", "--clear")
	if err != nil || orch.got != [3]string{"s1", "", ""} || !strings.Contains(out, "cleared") {
		t.Fatalf("clear: %v %v %q", orch.got, err, out)
	}
	if _, err := execute(orch, nil, "sessions", "set", "s1"); err == nil {
		t.Fatal("neither --provider nor --clear must be refused")
	}
	if _, err := execute(orch, nil, "sessions", "set", "s1", "--provider", "p", "--clear"); err == nil {
		t.Fatal("--provider with --clear must be refused")
	}
	orch.setErr = errors.New("nope")
	if _, err := execute(orch, nil, "sessions", "set", "s1", "--provider", "p"); err == nil {
		t.Fatal("a failing set must fail the command")
	}
}
