package mcp

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/testutil/fakes"
)

func TestRequiredStringArg(t *testing.T) {
	cases := []struct {
		name, args, want, wantErr string
	}{
		{"present", `{"id":"abc"}`, "abc", ""},
		{"extra members are ignored", `{"id":"abc","force":true}`, "abc", ""},
		{"missing", `{}`, "", "id is required"},
		{"empty", `{"id":""}`, "", "id is required"},
		{"wrong type", `{"id":7}`, "", "invalid demo params"},
		{"not an object", `[1]`, "", "invalid demo params"},
		{"not json", `{`, "", "invalid demo params"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := requiredStringArg(json.RawMessage(c.args), "demo", "id")
			if c.wantErr == "" {
				if err != nil || got != c.want {
					t.Fatalf("got %q, %v; want %q", got, err, c.want)
				}
				return
			}
			var me *mcpError
			if !errors.As(err, &me) || me.code != codeInvalidParams || me.msg != c.wantErr {
				t.Fatalf("got %v, want an invalid-params error %q", err, c.wantErr)
			}
		})
	}
}

func TestOkResult(t *testing.T) {
	res, err := okResult("demo", nil)
	if err != nil || !strings.Contains(res.Content[0].Text, `"ok":true`) {
		t.Fatalf("got %+v, %v", res, err)
	}
	if _, err := okResult("demo", errors.New("boom")); err == nil || err.Error() != "mcp: demo: boom" {
		t.Fatalf("a failure must be wrapped with the tool name, got %v", err)
	}
}

func TestListTasksTool(t *testing.T) {
	tasks := []domain.Task{{ID: "1"}, {ID: "2"}, {ID: "3"}}
	all := func() ([]domain.Task, error) { return tasks, nil }
	scoped := func(path string) ([]domain.Task, error) { return tasks[:1], nil }

	res, err := listTasksTool("demo", json.RawMessage(`{"limit":2}`), scoped, all)
	if err != nil || strings.Count(res.Content[0].Text, `"id"`) != 2 {
		t.Fatalf("all tasks, limited to 2: got %+v, %v", res, err)
	}
	res, _ = listTasksTool("demo", json.RawMessage(`{"projectPath":"/p"}`), scoped, all)
	if strings.Count(res.Content[0].Text, `"id"`) != 1 {
		t.Fatalf("a project path must use the scoped query, got %s", res.Content[0].Text)
	}
	if _, err := listTasksTool("demo", json.RawMessage(`{"compact":true}`), scoped, all); err != nil {
		t.Fatalf("compact: %v", err)
	}
	if _, err := listTasksTool("demo", json.RawMessage(`{`), scoped, all); err == nil {
		t.Fatal("malformed arguments must fail")
	}
	boom := func() ([]domain.Task, error) { return nil, errors.New("boom") }
	if _, err := listTasksTool("demo", nil, scoped, boom); err == nil || err.Error() != "mcp: demo: boom" {
		t.Fatalf("a query failure must be wrapped with the tool name, got %v", err)
	}
}

func TestWithBrain(t *testing.T) {
	type arg struct {
		Name string `json:"name"`
	}
	call := func(_ ports.BrainService, p arg) (callToolResult, error) { return textResult(p.Name), nil }
	s := &Server{}
	if _, err := withBrain(s, "demo", json.RawMessage(`{"name":"x"}`), call); err == nil || !strings.Contains(err.Error(), "brain service not configured") {
		t.Fatalf("no brain service must be reported, got %v", err)
	}
	s.brain = &fakes.Brain{}
	if _, err := withBrain(s, "demo", json.RawMessage(`{`), call); err == nil || !strings.HasPrefix(err.Error(), "mcp: demo: invalid args") {
		t.Fatalf("malformed arguments must name the tool, got %v", err)
	}
	if res, err := withBrain(s, "demo", json.RawMessage(`{"name":"x"}`), call); err != nil || res.Content[0].Text != "x" {
		t.Fatalf("got %+v, %v", res, err)
	}
	failing := func(_ ports.BrainService, _ arg) (callToolResult, error) { return callToolResult{}, errors.New("boom") }
	if _, err := withBrain(s, "demo", json.RawMessage(`{}`), failing); err == nil || err.Error() != "mcp: demo: boom" {
		t.Fatalf("a failed call must be wrapped with the tool name, got %v", err)
	}
}
