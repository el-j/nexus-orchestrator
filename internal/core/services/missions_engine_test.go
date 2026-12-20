package services_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// missionRunner is a verification command that records what the mission board shows while it runs.
type missionRunner struct {
	missions func() []domain.Mission
	mu       sync.Mutex
	seen     [][]domain.Mission
	results  []error
}

func (r *missionRunner) Run(context.Context, string, string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seen = append(r.seen, r.missions())
	i := len(r.seen) - 1
	return "out", r.results[i]
}

func TestMissions_ShowTheRunWhileItHappensAndDropItAtTheEnd(t *testing.T) {
	llm := &scriptLLM{name: "Anthropic", model: "opus", alive: true, limit: 100000, replies: []string{
		tool(`{"tool":"write_file","path":"a.go","content":"broken"}`) + tool(`{"tool":"finish","summary":"early"}`),
		tool(`{"tool":"write_file","path":"a.go","content":"fixed"}`) + tool(`{"tool":"finish","summary":"ok"}`),
	}}
	runner := &missionRunner{results: []error{errors.New("exit 1"), nil}}
	e := newEngine(t, newMemFS(map[string]string{}), nil, runner, llm)
	runner.missions = func() []domain.Mission { m, _ := e.orch.Missions(context.Background()); return m }
	events, cancel := e.orch.SubscribeTaskEvents()
	defer cancel()
	id := e.queue(agentTask(func(t *domain.Task) {
		t.VerificationCommand = "go test"
		t.MaxAgentTurns = 7
		t.Instruction = "mission"
	}))
	e.runOne(id, domain.StatusCompleted)

	if len(runner.seen) != 2 || len(runner.seen[0]) != 1 || len(runner.seen[1]) != 1 {
		t.Fatalf("missions seen during verification: %+v", runner.seen)
	}
	first, second := runner.seen[0][0], runner.seen[1][0]
	if first.TaskID != id || first.Title != "mission" || first.ProjectPath != "/proj" || first.Provider != "Anthropic" || first.Model != "opus" {
		t.Errorf("first = %+v", first)
	}
	if first.Phase != domain.MissionWorking || first.Turn != 1 || first.MaxTurns != 7 || first.Step != "write_file a.go" {
		t.Errorf("first progress = %+v", first)
	}
	if first.Verify != domain.VerifyRunning || first.VerifyAttempt != 1 || !strings.Contains(first.Reason, "best order") {
		t.Errorf("first verify/reason = %+v", first)
	}
	if second.Turn != 2 || second.Verify != domain.VerifyRunning || second.VerifyAttempt != 2 {
		t.Errorf("second = %+v", second)
	}
	if len(first.Tail) == 0 || !strings.Contains(strings.Join(first.Tail, "\n"), "write_file") {
		t.Errorf("tail should hold the streamed reply: %q", first.Tail)
	}
	if left, _ := e.orch.Missions(context.Background()); len(left) != 0 {
		t.Errorf("a finished task must leave the board: %+v", left)
	}

	progress := 0
	for drained := false; !drained; {
		select {
		case ev := <-events:
			if ev.Type == ports.EventMissionProgress && ev.TaskID == id {
				progress++
			}
		default:
			drained = true
		}
	}
	if progress < 4 {
		t.Errorf("mission.progress events = %d, want one per change", progress)
	}
}
