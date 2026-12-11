package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

type brokenOps struct{}

func (brokenOps) GetOperations(context.Context, string) (domain.Operations, error) {
	return domain.Operations{}, errors.New("boom")
}

type fixedOps struct{ asked string }

func (f *fixedOps) GetOperations(_ context.Context, p string) (domain.Operations, error) {
	f.asked = p
	return domain.Operations{Ready: true}, nil
}

func TestToolGetOperations(t *testing.T) {
	f := &fixedOps{}
	s := NewMcpServer(nil, nil).WithOperations(f)
	for _, args := range []string{"", "null", `{"projectPath":"/p"}`} {
		res, err := s.toolGetOperations(context.Background(), json.RawMessage(args))
		if err != nil {
			t.Fatal(err)
		}
		var got domain.Operations
		if err := json.Unmarshal([]byte(res.Content[0].Text), &got); err != nil || !got.Ready {
			t.Errorf("args %q: %v %+v", args, err, got)
		}
	}
	if f.asked != "/p" {
		t.Errorf("projectPath must reach the reporter: %q", f.asked)
	}
}

func TestToolGetOperations_Errors(t *testing.T) {
	s := NewMcpServer(nil, nil).WithOperations(brokenOps{})
	if _, err := s.toolGetOperations(context.Background(), json.RawMessage(`{"projectPath":5}`)); err == nil || !strings.Contains(err.Error(), "invalid arguments") {
		t.Errorf("bad arguments: %v", err)
	}
	if _, err := s.toolGetOperations(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("reporter failure: %v", err)
	}
}
