package mcp_test

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// capableOrch adds the optional idempotency and task-output capabilities to the mock orchestrator.
type capableOrch struct {
	*mockOrch
	submit  func(domain.Task, string) (string, bool, error)
	promote func(string, string) (ports.PromoteResult, bool, error)
	byKey   func(string) (domain.Task, error)
	output  func(string) (domain.TaskOutput, error)
}

func (c *capableOrch) SubmitTaskWithIdempotency(task domain.Task, key string) (string, bool, error) {
	return c.submit(task, key)
}

func (c *capableOrch) PromoteTaskWithIdempotency(id, key string) (ports.PromoteResult, bool, error) {
	return c.promote(id, key)
}

func (c *capableOrch) GetTaskByIdempotencyKey(key string) (domain.Task, error) { return c.byKey(key) }

func (c *capableOrch) GetTaskOutput(id string) (domain.TaskOutput, error) { return c.output(id) }

func rpcCode(r rpcResp) int {
	if r.Error == nil {
		return 0
	}
	return r.Error.Code
}

func TestGetTaskOutputToolValidationAndErrors(t *testing.T) {
	good := domain.TaskOutput{TaskID: "t", Content: "hello", ByteLength: 5, Version: 1, CapturedAt: time.Now()}
	reader := func(out domain.TaskOutput, err error) *capableOrch {
		return &capableOrch{mockOrch: &mockOrch{}, output: func(string) (domain.TaskOutput, error) { return out, err }}
	}
	cases := []struct {
		name string
		orch ports.Orchestrator
		args map[string]any
		want int
	}{
		{"no id", reader(good, nil), map[string]any{}, -32602},
		{"negative bound", reader(good, nil), map[string]any{"id": "t", "maxBytes": -1}, -32602},
		{"bound above the capture limit", reader(good, nil), map[string]any{"id": "t", "maxBytes": domain.MaxTaskOutputBytes + 1}, -32602},
		{"content without a bound", reader(good, nil), map[string]any{"id": "t", "includeContent": true}, -32602},
		{"no capability", &mockOrch{}, map[string]any{"id": "t"}, -32009},
		{"output larger than the bound", reader(good, nil), map[string]any{"id": "t", "includeContent": true, "maxBytes": 2}, -32010},
		{"unmarshalable capture time", reader(domain.TaskOutput{TaskID: "t", CapturedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}, nil), map[string]any{"id": "t"}, -32603},
		{"task missing", reader(good, domain.ErrNotFound), map[string]any{"id": "t"}, -32004},
		{"not captured", reader(good, domain.ErrTaskOutputUnavailable), map[string]any{"id": "t"}, -32005},
		{"not terminal", reader(good, domain.ErrTaskOutputNotTerminal), map[string]any{"id": "t"}, -32006},
		{"task failed", reader(good, domain.ErrTaskOutputFailed), map[string]any{"id": "t"}, -32007},
		{"task cancelled", reader(good, domain.ErrTaskOutputCancelled), map[string]any{"id": "t"}, -32008},
		{"storage failure", reader(good, errors.New("disk")), map[string]any{"id": "t"}, -32009},
		{"metadata only", reader(good, nil), map[string]any{"id": "t"}, 0},
		{"with content", reader(good, nil), map[string]any{"id": "t", "includeContent": true, "maxBytes": 10}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(mcp.NewMcpServer(tc.orch, nil))
			defer srv.Close()
			if got := rpcCode(callTool(t, srv, 1, "get_task_output", tc.args)); got != tc.want {
				t.Fatalf("code = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSubmitAndPromoteToolsWithIdempotencyKeys(t *testing.T) {
	submitArgs := func(key any) map[string]any {
		return map[string]any{"projectPath": t.TempDir(), "targetFile": "a.go", "instruction": "i", "idempotencyKey": key}
	}
	call := func(orch ports.Orchestrator, tool string, args map[string]any) int {
		srv := httptest.NewServer(mcp.NewMcpServer(orch, nil))
		defer srv.Close()
		return rpcCode(callTool(t, srv, 1, tool, args))
	}
	failing := func(err error) *capableOrch {
		return &capableOrch{
			mockOrch: &mockOrch{},
			submit:   func(domain.Task, string) (string, bool, error) { return "", false, err },
			promote:  func(string, string) (ports.PromoteResult, bool, error) { return ports.PromoteResult{}, false, err },
		}
	}
	if got := call(&mockOrch{}, "submit_task", submitArgs("key-1")); got != -32603 {
		t.Errorf("submit without the capability: %d", got)
	}
	if got := call(&mockOrch{}, "submit_task", submitArgs("bad key!")); got != -32602 {
		t.Errorf("submit with an invalid key: %d", got)
	}
	if got := call(&mockOrch{}, "promote_task", map[string]any{"id": "t", "idempotencyKey": "key-1"}); got != -32603 {
		t.Errorf("promote without the capability: %d", got)
	}
	if got := call(&mockOrch{}, "promote_task", map[string]any{"id": "t", "idempotencyKey": "bad key!"}); got != -32602 {
		t.Errorf("promote with an invalid key: %d", got)
	}
	for name, tc := range map[string]struct {
		err  error
		want int
	}{
		"invalid key": {domain.ErrInvalidIdempotencyKey, -32602},
		"conflict":    {domain.ErrIdempotencyConflict, -32009},
		"unsupported": {domain.ErrIdempotencyUnsupported, -32603},
		"other":       {errors.New("boom"), -32603},
	} {
		if got := call(failing(tc.err), "submit_task", submitArgs("key-1")); got != tc.want {
			t.Errorf("submit %s: %d, want %d", name, got, tc.want)
		}
		if got := call(failing(tc.err), "promote_task", map[string]any{"id": "t", "idempotencyKey": "key-1"}); got != tc.want {
			t.Errorf("promote %s: %d, want %d", name, got, tc.want)
		}
	}
	for err, want := range map[error]int{domain.ErrTaskOutputUnsupported: -32602, domain.ErrTaskOutputStorage: -32603} {
		orch := &mockOrch{submitErr: err}
		if got := call(orch, "submit_task", map[string]any{"projectPath": t.TempDir(), "targetFile": "a.go", "instruction": "i"}); got != want {
			t.Errorf("submit %v: %d, want %d", err, got, want)
		}
	}
}

func TestGetTaskByKeyTool(t *testing.T) {
	call := func(orch ports.Orchestrator, args map[string]any) rpcResp {
		srv := httptest.NewServer(mcp.NewMcpServer(orch, nil))
		defer srv.Close()
		return callTool(t, srv, 1, "get_task_by_key", args)
	}
	lookup := func(task domain.Task, err error) *capableOrch {
		return &capableOrch{mockOrch: &mockOrch{}, byKey: func(string) (domain.Task, error) { return task, err }}
	}
	if got := rpcCode(call(&mockOrch{}, map[string]any{"idempotencyKey": "bad key!"})); got != -32602 {
		t.Errorf("invalid key: %d", got)
	}
	if got := rpcCode(call(&mockOrch{}, map[string]any{"idempotencyKey": "key-1"})); got != -32603 {
		t.Errorf("no capability: %d", got)
	}
	for name, tc := range map[string]struct {
		task domain.Task
		err  error
		want int
	}{
		"missing":          {err: domain.ErrNotFound, want: -32004},
		"conflict":         {err: domain.ErrIdempotencyConflict, want: -32009},
		"other":            {err: errors.New("boom"), want: -32603},
		"found":            {task: domain.Task{ID: "t"}, want: 0},
		"unencodable task": {task: domain.Task{ID: "t", WaitUntil: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}, want: -32603},
	} {
		if got := rpcCode(call(lookup(tc.task, tc.err), map[string]any{"idempotencyKey": "key-1"})); got != tc.want {
			t.Errorf("%s: %d, want %d", name, got, tc.want)
		}
	}
}

func TestCreateDraftNeedsWorkspaceRootsForAWorkspaceID(t *testing.T) {
	srv := httptest.NewServer(mcp.NewMcpServer(&mockOrch{}, nil))
	defer srv.Close()
	r := callTool(t, srv, 1, "create_draft", map[string]any{"projectPath": t.TempDir(), "instruction": "i", "workspaceId": "w"})
	if r.Error == nil || !strings.Contains(r.Error.Message, "workspace roots are not configured") {
		t.Fatalf("response = %+v", r)
	}
}
