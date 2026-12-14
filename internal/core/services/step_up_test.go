package services

import (
	"context"
	"testing"

	"nexus-orchestrator/internal/core/ports"
)

// stepClient is a provider whose name, model and liveness a test sets.
type stepClient struct {
	ports.LLMClient
	name, model string
	alive       bool
}

func (c *stepClient) Ping(context.Context) bool { return c.alive }
func (c *stepClient) ProviderName() string      { return c.name }
func (c *stepClient) ActiveModel() string       { return c.model }
func (c *stepClient) BaseURL() string           { return "" }
func (c *stepClient) GetAvailableModels(context.Context) ([]string, error) {
	return []string{c.model}, nil
}
func (c *stepClient) ContextLimit(context.Context) int { return 0 }

// A failed verification is corrected by a stronger model, never by a weaker or a dead one. Without a
// ladder the chain order is all there is to go by, so a task that pins its provider stays on it, and a
// candidate that does not answer is skipped.
func TestStepUp(t *testing.T) {
	pinnedModel := &stepClient{alive: true, name: "Claude", model: "opus"}
	weaker := &stepClient{alive: true, name: "Claude", model: "haiku"}
	dead := &stepClient{alive: false, name: "Antigravity", model: "gone"}
	other := &stepClient{alive: true, name: "Gemini", model: "pro"}

	newOrch := func(clients ...ports.LLMClient) *OrchestratorService {
		return &OrchestratorService{discovery: NewDiscoveryService(clients...)}
	}

	t.Run("a task that pinned its provider stays on it", func(t *testing.T) {
		o := newOrch(pinnedModel, weaker)
		run := &runHandle{chain: []ports.LLMClient{pinnedModel, weaker}, pinned: true}
		if got := o.stepUp(run, pinnedModel); got != pinnedModel {
			t.Fatalf("stepped from the pinned model to %s/%s", got.ProviderName(), got.ActiveModel())
		}
	})
	t.Run("without a ladder the next candidate that answers is used", func(t *testing.T) {
		o := newOrch(pinnedModel, dead, other)
		run := &runHandle{chain: []ports.LLMClient{pinnedModel, dead, other}}
		if got := o.stepUp(run, pinnedModel); got != other {
			t.Fatalf("got %s/%s, want the live candidate %s", got.ProviderName(), got.ActiveModel(), other.ProviderName())
		}
	})
	t.Run("when no candidate answers the run stays where it is", func(t *testing.T) {
		o := newOrch(pinnedModel, dead)
		run := &runHandle{chain: []ports.LLMClient{pinnedModel, dead}}
		if got := o.stepUp(run, pinnedModel); got != pinnedModel {
			t.Fatalf("moved to a dead candidate %s", got.ProviderName())
		}
	})
}
