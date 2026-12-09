package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCalculateTokenBudget(t *testing.T) {
	if b := calculateTokenBudget("custom", 800, "", nil); b != 800 {
		t.Errorf("an explicit budget is kept, got %d", b)
	}
	for _, c := range []struct {
		model string
		want  int
	}{{"gpt-4o", 350}, {"ollama/llama3", 1200}, {"custom", 600}} {
		if b := calculateTokenBudget(c.model, 0, "", nil); b != c.want {
			t.Errorf("default for %s = %d, want %d", c.model, b, c.want)
		}
	}
	// A quarter of the model's context window caps the budget (gemma: 8192 / 4).
	if b := calculateTokenBudget("gemma", 5000, "", nil); b != 2048 {
		t.Errorf("headroom cap for gemma = %d, want 2048", b)
	}
	// The project policy caps it too, and nothing goes below 50.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".nexus"), 0o755); err != nil {
		t.Fatal(err)
	}
	policy := filepath.Join(dir, ".nexus", "policy.json")
	if err := os.WriteFile(policy, []byte(`{"contextBudget": 300}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if b := calculateTokenBudget("custom", 800, dir, nil); b != 300 {
		t.Errorf("policy cap = %d, want 300", b)
	}
	if err := os.WriteFile(policy, []byte(`{"contextBudget": 10}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if b := calculateTokenBudget("custom", 800, dir, nil); b != 50 {
		t.Errorf("floor = %d, want 50", b)
	}
}
