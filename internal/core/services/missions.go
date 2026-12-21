package services

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

const (
	missionTitleRunes = 200
	missionTailBytes  = 8 << 10
)

// missionEntry is one mission with the raw output its tail is cut from.
type missionEntry struct {
	m    domain.Mission
	tail string
}

// missionBoard holds the live snapshots of the tasks being worked on. The zero value is ready to use.
type missionBoard struct {
	mu sync.Mutex
	m  map[string]*missionEntry
}

// begin opens the mission of a claimed task.
func (b *missionBoard) begin(task domain.Task, now time.Time) {
	title := []rune(strings.TrimSpace(task.Instruction))
	if len(title) > missionTitleRunes {
		title = title[:missionTitleRunes]
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = make(map[string]*missionEntry)
	}
	b.m[task.ID] = &missionEntry{m: domain.Mission{
		TaskID: task.ID, Title: string(title), ProjectPath: task.ProjectPath, Role: string(task.Role),
		Phase: domain.MissionRouting, Verify: domain.VerifyNone, StartedAt: now, LastActivityAt: now,
	}}
}

// update changes the mission of a task and marks it active; it reports whether the task has a mission.
func (b *missionBoard) update(id string, f func(*domain.Mission)) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.m[id]
	if ok {
		f(&e.m)
		e.m.LastActivityAt = time.Now()
	}
	return ok
}

// output appends a piece of the model's reply to the tail of the mission.
func (b *missionBoard) output(id, piece string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	e, ok := b.m[id]
	if !ok {
		return
	}
	e.tail += piece
	if len(e.tail) > missionTailBytes {
		e.tail = e.tail[len(e.tail)-missionTailBytes:]
	}
	e.m.LastActivityAt = time.Now()
}

// end drops the mission of a task.
func (b *missionBoard) end(id string) {
	b.mu.Lock()
	delete(b.m, id)
	b.mu.Unlock()
}

// list returns copies of the missions, the oldest first.
func (b *missionBoard) list() []domain.Mission {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]domain.Mission, 0, len(b.m))
	for _, e := range b.m {
		m := e.m
		m.Tail = tailLines(e.tail, domain.MissionTailLines)
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].StartedAt.Equal(out[j].StartedAt) {
			return out[i].TaskID < out[j].TaskID
		}
		return out[i].StartedAt.Before(out[j].StartedAt)
	})
	return out
}

// tailLines returns the last n non-empty lines of s.
func tailLines(s string, n int) []string {
	lines := []string{}
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, strings.TrimRight(l, "\r "))
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// Missions returns the live snapshot of every task being worked on, the oldest first.
func (o *OrchestratorService) Missions(context.Context) ([]domain.Mission, error) {
	return o.missions.list(), nil
}

// missionChanged updates the mission of a task and tells subscribers it moved on.
func (o *OrchestratorService) missionChanged(id string, f func(*domain.Mission)) {
	if o.missions.update(id, f) {
		o.publish(ports.TaskEvent{Type: ports.EventMissionProgress, TaskID: id, Status: domain.StatusProcessing})
	}
}

// missionRouted records who works on the task and why.
func (o *OrchestratorService) missionRouted(task domain.Task, run *runHandle) {
	provider, model := run.primary()
	reason := routeReason(run, task)
	o.missionChanged(task.ID, func(m *domain.Mission) {
		m.Provider, m.Model, m.Reason, m.Phase = provider, model, reason, domain.MissionWorking
	})
}
