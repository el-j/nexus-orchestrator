package mcp

import (
	"encoding/json"
	"testing"
)

// allToolsCeiling is the most characters the full tools/list may take. Raise it only on purpose and say
// why in docs/mcp-token-budget.md.
const allToolsCeiling = 25000

func TestMeasureTools_CountsWhatToolsListSends(t *testing.T) {
	r := MeasureTools()
	if len(r.Tools) != len(toolList()) {
		t.Fatalf("measured %d tools, the list has %d", len(r.Tools), len(toolList()))
	}
	raw, err := json.Marshal(toolList())
	if err != nil {
		t.Fatal(err)
	}
	// The array adds the commas and the two brackets around the per-tool sizes.
	if got, want := r.TotalBytes, len(raw)-len(r.Tools)-1; got != want {
		t.Errorf("TotalBytes = %d, want %d", got, want)
	}
	if r.TotalTokens != EstimateTokens(r.TotalBytes) {
		t.Errorf("TotalTokens = %d, want the estimate of %d bytes", r.TotalTokens, r.TotalBytes)
	}
	for i := 1; i < len(r.Tools); i++ {
		if r.Tools[i-1].Bytes < r.Tools[i].Bytes {
			t.Fatalf("tools are not sorted largest first at %d", i)
		}
	}
}

func TestEstimateTokens_IsCharactersOverFourRoundedUp(t *testing.T) {
	for in, want := range map[int]int{0: 0, 1: 1, 4: 1, 5: 2, 4000: 1000} {
		if got := EstimateTokens(in); got != want {
			t.Errorf("EstimateTokens(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestToolDefinitionsStayWithinTheCeiling(t *testing.T) {
	if got := MeasureTools().TotalBytes; got > allToolsCeiling {
		t.Fatalf("tools/list takes %d characters, over the ceiling of %d: shorten a description or raise the ceiling in docs/mcp-token-budget.md", got, allToolsCeiling)
	}
}
