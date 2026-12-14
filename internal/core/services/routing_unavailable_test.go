package services_test

import (
	"strings"
	"testing"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// With no model requested and every provider down in the health cache, the chain is refused.
func TestResolveChain_RefusesWhenEveryProviderIsDown(t *testing.T) {
	down := &scriptLLM{name: "p", alive: false}
	orch := services.NewOrchestrator(services.NewDiscoveryService(down), newFaultyRepo(), &noopWriter{}, nil, services.WithDisableBackgroundWorkers())
	t.Cleanup(orch.Stop)
	_, err := orch.ResolveChain(domain.Task{})
	if err == nil || !strings.Contains(err.Error(), "no active provider") {
		t.Errorf("err = %v", err)
	}
}

// Keeps the intent of the old flip scenario: discovery finds a provider for the model, but none the run
// may use offers it (here localOnly leaves only a local provider without the model), so the error names
// the model rather than starting elsewhere.
func TestResolveChain_NamesTheModelWhenNoUsableProviderOffersIt(t *testing.T) {
	root := projectWith(t, `{"localOnly":true}`)
	cloud := &scriptLLM{name: "openai", alive: true, model: "big", models: []string{"big"}}
	local := &scriptLLM{name: "ollama", alive: true, model: "small", models: []string{"small"}}
	orch := services.NewOrchestrator(services.NewDiscoveryService(cloud, local), newFaultyRepo(), &noopWriter{}, nil, services.WithDisableBackgroundWorkers())
	t.Cleanup(orch.Stop)
	_, err := orch.ResolveChain(domain.Task{ModelID: "big", ProjectPath: root})
	if err == nil || !strings.Contains(err.Error(), `model "big" not available`) {
		t.Errorf("err = %v", err)
	}
}
