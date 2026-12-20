package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMCPSizeTable(t *testing.T) {
	out, err := execute(&mockOrchestrator{}, nil, "mcp-size")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"submit_task", "TOTAL", "tokens (characters / 4)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}

func TestMCPSizeTopLimitsTheRows(t *testing.T) {
	out, err := execute(&mockOrchestrator{}, nil, "mcp-size", "--top", "2")
	if err != nil {
		t.Fatal(err)
	}
	if rows := strings.Count(out, "\n"); rows > 6 {
		t.Errorf("--top 2 printed %d lines:\n%s", rows, out)
	}
}

func TestMCPSizeJSON(t *testing.T) {
	out, err := execute(&mockOrchestrator{}, nil, "mcp-size", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		Tools       []struct{ Name string } `json:"tools"`
		TotalBytes  int                     `json:"totalBytes"`
		TotalTokens int                     `json:"totalTokens"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(r.Tools) == 0 || r.TotalBytes == 0 || r.TotalTokens == 0 {
		t.Errorf("empty report: %+v", r)
	}
}

func TestMCPSizeProfileCore(t *testing.T) {
	core, err := execute(&mockOrchestrator{}, nil, "mcp-size", "--profile", "core")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(core, "TOTAL (core): 15 tools") || strings.Contains(core, "add_provider_config") {
		t.Errorf("core output:\n%s", core)
	}
}
