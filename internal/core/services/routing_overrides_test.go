package services_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// The override semantics of docs/provider-routing.md, one test per guarantee.

func providersABC() (a, b, c *scriptLLM) {
	return &scriptLLM{name: "Anthropic", alive: true, model: "claude-x", models: []string{"claude-x"}, limit: 100000},
		&scriptLLM{name: "Acme Gateway", alive: true, model: "acme-1", models: []string{"acme-1", "shared"}, limit: 100000},
		&scriptLLM{name: "Ollama", alive: true, model: "llama", models: []string{"llama", "shared"}, limit: 100000}
}

// guarantee: RT1
func TestRouting_ThePrecedenceIsProviderNameThenModelThenHintThenRole(t *testing.T) {
	a, b, c := providersABC()
	orch := newEngine(t, &noopWriter{}, nil, nil, a, b, c).orch
	cases := []struct {
		name string
		task domain.Task
		want []string
	}{
		{"nothing set: frontier first", domain.Task{}, []string{"Anthropic", "Acme Gateway", "Ollama"}},
		{"role flips the tiers", domain.Task{Role: "linter"}, []string{"Ollama", "Acme Gateway", "Anthropic"}},
		{"a model keeps only the providers that offer it", domain.Task{Role: "linter", ModelID: "acme-1"}, []string{"Acme Gateway"}},
		{"hint breaks a model tie", domain.Task{ModelID: "shared", ProviderHint: "ollama"}, []string{"Ollama", "Acme Gateway"}},
		{"name beats model, hint and role", domain.Task{ProviderName: "Ollama", ModelID: "acme-1", ProviderHint: "acme", Role: "architect"}, []string{"Ollama", "Anthropic", "Acme Gateway"}},
	}
	for _, tc := range cases {
		for i := 0; i < 3; i++ { // the same input always gives the same chain
			got, err := orch.ResolveChain(tc.task)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%s (run %d): chain = %v, %v; want %v", tc.name, i, got, err, tc.want)
			}
		}
	}
}

// guarantee: RT2
func TestRouting_ACapabilityMismatchNamesTheModelAndNeverFallsBackToAnotherModel(t *testing.T) {
	a, b, c := providersABC()
	e := newEngine(t, &noopWriter{}, nil, nil, a, b, c)
	got := e.runOne(e.queue(domain.Task{Instruction: "needs a model nobody has", ModelID: "gpt-none"}), domain.StatusNoProvider)
	if !strings.Contains(got.Logs, `"gpt-none"`) || a.calls+b.calls+c.calls != 0 {
		t.Errorf("logs=%q calls=%d", got.Logs, a.calls+b.calls+c.calls)
	}
}

// guarantee: RT3
func TestRouting_APinnedProviderMayFallBackUnlessThePolicyForbidsIt(t *testing.T) {
	for policy, wantFallback := range map[string]bool{`{}`: true, `{"pinStrict":true}`: false} {
		a, b, c := providersABC()
		for range 10 { // the pinned provider fails every call
			b.errs = append(b.errs, errors.New("503"))
		}
		e := newEngine(t, &noopWriter{}, nil, nil, a, b, c)
		dir := budgetProject(t, policy)
		id := e.queue(domain.Task{Instruction: "pinned", ProviderName: "Acme Gateway", ProjectPath: dir})
		if wantFallback {
			e.runOne(id, domain.StatusCompleted)
			if a.calls+c.calls == 0 {
				t.Errorf("%s: no fallback happened", policy)
			}
		} else {
			e.runOne(id, domain.StatusQueued) // a failed attempt is retried, on the same provider
			if a.calls+c.calls != 0 {
				t.Errorf("%s: the task left its pinned provider: a=%d c=%d", policy, a.calls, c.calls)
			}
		}
	}
}

// guarantee: RT4
func TestRouting_LocalOnlyKeepsTheTaskOffCloudProviders(t *testing.T) {
	a, b, c := providersABC()
	e := newEngine(t, &noopWriter{}, nil, nil, a, b, c)
	dir := budgetProject(t, `{"localOnly":true}`)
	e.runOne(e.queue(domain.Task{Instruction: "private", Role: "architect", ProjectPath: dir}), domain.StatusCompleted)
	if a.calls+b.calls != 0 || c.calls != 1 {
		t.Errorf("cloud providers were used: anthropic=%d acme=%d ollama=%d", a.calls, b.calls, c.calls)
	}
	// naming a cloud provider does not get around it, and with no local provider the task waits visibly
	got := e.runOne(e.queue(domain.Task{Instruction: "pinned cloud", ProviderName: "Anthropic", ProjectPath: dir}), domain.StatusNoProvider)
	if !strings.Contains(got.Logs, "localOnly") || a.calls != 0 {
		t.Errorf("logs=%q anthropic=%d", got.Logs, a.calls)
	}
}

// guarantee: RT4
func TestRouting_LocalOnlyWithNoLocalProviderWaitsInsteadOfUsingTheCloud(t *testing.T) {
	a, b, _ := providersABC()
	e := newEngine(t, &noopWriter{}, nil, nil, a, b)
	got := e.runOne(e.queue(domain.Task{Instruction: "private", ProjectPath: budgetProject(t, `{"localOnly":true}`)}), domain.StatusNoProvider)
	if !strings.Contains(got.Logs, "no local provider") || a.calls+b.calls != 0 {
		t.Errorf("logs=%q calls=%d", got.Logs, a.calls+b.calls)
	}
}
