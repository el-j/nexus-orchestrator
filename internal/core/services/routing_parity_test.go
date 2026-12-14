package services_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// flakyLLM answers only its first okPings pings, like a vscode-copilot bridge that stops answering in time.
type flakyLLM struct {
	*scriptLLM
	pingMu  sync.Mutex
	pings   int
	okPings int
}

func (f *flakyLLM) Ping(context.Context) bool {
	f.pingMu.Lock()
	defer f.pingMu.Unlock()
	f.pings++
	return f.pings <= f.okPings
}

// A provider that was ready when the preview was made is still the first one tried even when a later live
// ping misses: the run judges liveness from the same health readings as the preview.
func TestRouting_AnUnpinnedAgentFollowsThePreviewWhenTheBridgePingsLate(t *testing.T) {
	lm := &scriptLLM{name: "LM Studio", model: "qwen/qwen3.8-27b", alive: true, limit: 32768, replies: []string{
		tool(`{"tool":"finish","summary":"done by lm studio"}`),
	}}
	copilot := &flakyLLM{okPings: 1, scriptLLM: &scriptLLM{name: "vscode-copilot-claude-sonnet-5.5", model: "claude-sonnet-5.5", alive: true, limit: 131072, replies: []string{
		tool(`{"tool":"finish","summary":"done by copilot"}`),
	}}}
	runner := &scriptedRunner{results: []runResult{{"PASS", nil}}}
	e := newEngine(t, newMemFS(map[string]string{}), nil, runner, lm, copilot)
	dir := ladderProject(t, `{"ladder":{"coder":["vscode-copilot-claude-sonnet-5.5/*"]}}`)

	p, err := e.orch.PreviewRouting(t.Context(), dir, "coder")
	if err != nil || len(p.Order) == 0 || p.Order[0].Provider != copilot.name {
		t.Fatalf("preview: %+v %v", p, err)
	}
	id := e.queue(domain.Task{Instruction: "agent parity late ping", Role: "coder", ProjectPath: dir, Agentic: true})
	got := e.runOne(id, domain.StatusCompleted)
	if copilot.calls == 0 || lm.calls != 0 {
		t.Errorf("the run must start where the preview does: copilot=%d lmstudio=%d\nlogs: %s", copilot.calls, lm.calls, got.Logs)
	}
	if !strings.Contains(got.Logs, copilot.name) || !strings.Contains(got.Logs, "ladder") {
		t.Errorf("the log must name the chosen provider and why:\n%s", got.Logs)
	}
}

// A pinned agentic task runs on the provider it names, and its log says the provider was pinned.
func TestRouting_APinnedAgentLogsThatItsProviderWasPinned(t *testing.T) {
	lm := &scriptLLM{name: "LM Studio", model: "qwen/qwen3.8-27b", alive: true, limit: 32768, replies: []string{
		tool(`{"tool":"finish","summary":"done by lm studio"}`),
	}}
	copilot := &scriptLLM{name: "vscode-copilot-claude-sonnet-5.5", model: "claude-sonnet-5.5", alive: true, limit: 131072, replies: []string{
		tool(`{"tool":"finish","summary":"done by copilot"}`),
	}}
	e := newEngine(t, newMemFS(map[string]string{}), nil, nil, copilot, lm)

	id := e.queue(domain.Task{Instruction: "agent pinned", Role: "coder", ProviderName: lm.name, Agentic: true})
	got := e.runOne(id, domain.StatusCompleted)
	if lm.calls == 0 || copilot.calls != 0 {
		t.Errorf("the run must start on the pinned provider: lmstudio=%d copilot=%d\nlogs: %s", lm.calls, copilot.calls, got.Logs)
	}
	if !strings.Contains(got.Logs, `pinned by providerName "LM Studio"`) {
		t.Errorf("the log must say the provider was pinned:\n%s", got.Logs)
	}
}

// An unpinned agentic coder task runs on the provider the routing preview lists first, and its log names
// that provider and why it was chosen.
func TestRouting_AnUnpinnedAgentFollowsThePreview(t *testing.T) {
	lm := &scriptLLM{name: "LM Studio", model: "qwen/qwen3.8-27b", alive: true, limit: 32768, replies: []string{
		tool(`{"tool":"finish","summary":"done by lm studio"}`),
	}}
	copilot := &scriptLLM{name: "vscode-copilot-claude-sonnet-5.5", model: "claude-sonnet-5.5", alive: true, limit: 131072, replies: []string{
		tool(`{"tool":"finish","summary":"done by copilot"}`),
	}}
	runner := &scriptedRunner{results: []runResult{{"PASS", nil}}}
	e := newEngine(t, newMemFS(map[string]string{}), nil, runner, lm, copilot) // LM Studio registered first
	dir := ladderProject(t, `{"ladder":{"coder":["vscode-copilot-claude-sonnet-5.5/*"]}}`)

	p, err := e.orch.PreviewRouting(t.Context(), dir, "coder")
	if err != nil || len(p.Order) == 0 {
		t.Fatalf("preview: %+v %v", p, err)
	}
	first := p.Order[0].Provider
	if first != copilot.name {
		t.Fatalf("the preview lists %q first, want %q", first, copilot.name)
	}

	id := e.queue(domain.Task{Instruction: "agent parity", Role: "coder", ProjectPath: dir, Agentic: true})
	got := e.runOne(id, domain.StatusCompleted)
	if copilot.calls == 0 || lm.calls != 0 {
		t.Errorf("the run must start where the preview does: copilot=%d lmstudio=%d\nlogs: %s", copilot.calls, lm.calls, got.Logs)
	}
	for _, want := range []string{first, "ladder"} {
		if !strings.Contains(got.Logs, want) {
			t.Errorf("the log must name the chosen provider and why (%q missing):\n%s", want, got.Logs)
		}
	}
}
