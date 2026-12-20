package mcp

import (
	"encoding/json"
	"testing"
)

// allToolsCeiling is the most characters the full tools/list may take. Raise it only on purpose and say
// why in docs/mcp-token-budget.md.
const allToolsCeiling = 26000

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

func TestMeasureProfile_CoreIsSmallerThanAll(t *testing.T) {
	core, all := MeasureProfile(ProfileCore), MeasureProfile(ProfileAll)
	if len(core.Tools) != len(coreTools) || core.TotalBytes*2 > all.TotalBytes {
		t.Errorf("core %d tools %d bytes, all %d tools %d bytes", len(core.Tools), core.TotalBytes, len(all.Tools), all.TotalBytes)
	}
	if all.TotalBytes != MeasureTools().TotalBytes {
		t.Error("the all profile must equal the whole list")
	}
}
