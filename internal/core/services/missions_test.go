package services

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

func TestMissionBoard_BeginUpdateOutputEnd(t *testing.T) {
	var b missionBoard
	t0 := time.Now().Add(-time.Minute)
	b.begin(domain.Task{ID: "b", Instruction: strings.Repeat("é", 300), ProjectPath: "/p", Role: "coder"}, t0.Add(time.Second))
	b.begin(domain.Task{ID: "a", Instruction: "  first  "}, t0)
	b.begin(domain.Task{ID: "a2"}, t0) // the same start time: ordered by id

	got := b.list()
	if len(got) != 3 || got[0].TaskID != "a" || got[1].TaskID != "a2" || got[0].Title != "first" {
		t.Fatalf("list = %+v", got)
	}
	if n := len([]rune(got[2].Title)); n != missionTitleRunes || got[2].Role != "coder" || got[2].Phase != domain.MissionRouting || got[2].Verify != domain.VerifyNone {
		t.Errorf("mission b = %+v (title runes %d)", got[2], n)
	}

	if !b.update("a", func(m *domain.Mission) { m.Step = "edit_file a.go" }) || b.update("zzz", func(*domain.Mission) {}) {
		t.Fatal("update must report whether the mission exists")
	}
	if g := b.list()[0]; g.Step != "edit_file a.go" || !g.LastActivityAt.After(t0) {
		t.Errorf("update not applied: %+v", g)
	}

	b.output("a", "line1\n\nline2\r\nli")
	b.output("a", "ne3\n")
	b.output("nobody", "ignored")
	if tail := b.list()[0].Tail; strings.Join(tail, "|") != "line1|line2|line3" {
		t.Errorf("tail = %q", tail)
	}

	b.end("a")
	b.end("a")
	b.end("a2")
	if l := b.list(); len(l) != 1 || l[0].TaskID != "b" {
		t.Errorf("after end: %+v", l)
	}
}

func TestMissionBoard_TailIsBounded(t *testing.T) {
	var b missionBoard
	b.begin(domain.Task{ID: "a"}, time.Now())
	for i := 0; i < 50; i++ {
		b.output("a", fmt.Sprintf("line %d\n", i))
	}
	tail := b.list()[0].Tail
	if len(tail) != domain.MissionTailLines || tail[len(tail)-1] != "line 49" || tail[0] != "line 30" {
		t.Errorf("tail = %q", tail)
	}
	b.output("a", strings.Repeat("x", 3*missionTailBytes))
	b.mu.Lock()
	n := len(b.m["a"].tail)
	b.mu.Unlock()
	if n != missionTailBytes {
		t.Errorf("raw tail = %d bytes, want %d", n, missionTailBytes)
	}
}

func TestMissionBoard_ZeroValueListsNothing(t *testing.T) {
	var b missionBoard
	b.end("x")
	if l := b.list(); l == nil || len(l) != 0 {
		t.Errorf("list = %#v, want an empty non-nil slice", l)
	}
}
