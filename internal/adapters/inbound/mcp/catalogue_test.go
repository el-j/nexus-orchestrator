package mcp

import "testing"

func TestCatalogue_ListsEveryToolOnce(t *testing.T) {
	tools := Catalogue()
	if len(tools) != len(toolList()) {
		t.Fatalf("catalogue has %d tools, tools/list has %d", len(tools), len(toolList()))
	}
	seen := map[string]bool{}
	brain := 0
	for _, tool := range tools {
		if tool.Name == "" || tool.Description == "" || tool.InputSchema == nil {
			t.Errorf("tool %+v is incomplete", tool)
		}
		if seen[tool.Name] {
			t.Errorf("tool %q is listed twice", tool.Name)
		}
		seen[tool.Name] = true
		if tool.InBrainServer {
			brain++
		}
	}
	if brain != len(brainToolDefs()) || brain == 0 {
		t.Errorf("brain tools marked = %d, want %d", brain, len(brainToolDefs()))
	}
	if !seen["submit_task"] || !seen["get_onboarding_context"] {
		t.Error("the core tools must be in the catalogue")
	}
}

func TestEndpoints(t *testing.T) {
	if got := Endpoints(); len(got) != 4 || got[0] != "POST /mcp" {
		t.Fatalf("Endpoints() = %v", got)
	}
}
