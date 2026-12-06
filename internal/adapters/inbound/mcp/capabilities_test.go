package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

type brokenReporter struct{}

func (brokenReporter) GetCapabilities(context.Context, string) (domain.Capabilities, error) {
	return domain.Capabilities{}, errors.New("boom")
}

func capabilitiesOf(t *testing.T, s *Server, args string) domain.Capabilities {
	t.Helper()
	res, err := s.toolGetCapabilities(context.Background(), json.RawMessage(args))
	if err != nil {
		t.Fatal(err)
	}
	var out domain.Capabilities
	if err := json.Unmarshal([]byte(res.Content[0].Text), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestToolGetCapabilities(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	s := NewMcpServer(nil, nil)
	for _, args := range []string{"", "null", "{}"} {
		got := capabilitiesOf(t, s, args)
		if got.APIVersion != domain.APIVersion || got.Compatibility != nil {
			t.Errorf("args %q: %+v", args, got)
		}
	}
	bad := capabilitiesOf(t, s, `{"clientContract":"0.1.0"}`)
	if bad.Compatibility == nil || bad.Compatibility.Compatible {
		t.Errorf("an old major is incompatible: %+v", bad.Compatibility)
	}
}

func TestToolGetCapabilities_Errors(t *testing.T) {
	s := NewMcpServer(nil, nil)
	if _, err := s.toolGetCapabilities(context.Background(), json.RawMessage(`{"clientContract":5}`)); err == nil || !strings.Contains(err.Error(), "invalid arguments") {
		t.Errorf("bad arguments: %v", err)
	}
	s.WithCapabilities(brokenReporter{})
	if _, err := s.toolGetCapabilities(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("reporter failure: %v", err)
	}
}
