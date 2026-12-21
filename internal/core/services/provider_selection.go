package services

import (
	"context"
	"errors"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"slices"
	"strings"
)

// isFrontierRole returns true for complex reasoning, architectural, and planning roles.
func isFrontierRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "architect", "techlead", "planner", "frontier", "deep_debug", "complex", "backend":
		return true
	default:
		return false
	}
}

// isFastLocalRole returns true for routine, formatting, and boilerplate tasks.
func isFastLocalRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "linter", "formatter", "test", "tester", "boilerplate", "fast", "local":
		return true
	default:
		return false
	}
}

// nameHasAny reports whether the provider's name contains any of the lower-case fragments.
func nameHasAny(p ports.LLMClient, fragments ...string) bool {
	name := strings.ToLower(p.ProviderName())
	for _, f := range fragments {
		if strings.Contains(name, f) {
			return true
		}
	}
	return false
}

// isFrontierProvider tests if a provider matches known frontier cloud LLMs.
func isFrontierProvider(p ports.LLMClient) bool {
	return nameHasAny(p, "anthropic", "gemini", "openai", "copilot", "antigravity", "claude")
}

// isFlatRateProvider tests if a provider is a plan with a flat fee (a subscription, the Antigravity CLI,
// the Copilot bridge): the next call costs nothing extra, so routing does not weigh cost for it.
func isFlatRateProvider(p ports.LLMClient) bool {
	return nameHasAny(p, "subscription", "(agy)", "copilot")
}

// isLocalProvider tests if a provider matches known local/on-premise LLMs.
func isLocalProvider(p ports.LLMClient) bool {
	return nameHasAny(p, "ollama", "lmstudio", "lm studio", "localai", "vllm", "local")
}

// resolveProviderWithFallback returns an ordered chain of available LLM providers
// based on task requirements, role-driven routing hints, and health status.
func (o *OrchestratorService) resolveProviderWithFallback(ctx context.Context, task domain.Task) ([]ports.LLMClient, error) {
	// A broken policy file is reported when the rules are applied; here it only means no constraints.
	policy, _, _ := loadWorkspacePolicy(o.workspaces, task.ProjectPath)
	// Case 1: Explicit ProviderName specified
	if task.ProviderName != "" {
		return o.pinnedChain(ctx, task.ProviderName, policy)
	}

	all := o.discovery.GetAllClients()
	if policy.LocalOnly {
		all = slices.DeleteFunc(all, func(c ports.LLMClient) bool { return !isLocalProvider(c) })
		if len(all) == 0 {
			return nil, errors.New("discovery: no local provider available and the project policy sets localOnly")
		}
	}
	if len(all) == 0 {
		return nil, errors.New("discovery: no active provider available")
	}

	// Check if a specific model was requested
	var preferred ports.LLMClient
	if task.ModelID != "" {
		c, err := o.discovery.FindForModel(task.ModelID, task.ProviderHint)
		if err != nil {
			return nil, err
		}
		preferred = c
	}

	alive := o.aliveFor(ctx, all, task)
	if len(alive) == 0 {
		if task.ModelID != "" {
			return nil, fmt.Errorf("discovery: model %q not available on any registered provider", task.ModelID)
		}
		return nil, errors.New("discovery: no active provider available")
	}

	return dedupeCandidates(preferred, orderByRole(alive, task.Role)), nil // never empty: alive is not, and each of its members is either preferred or the first of its key
}

// pinnedChain is the chain for a task that names its provider: that provider first, then, unless the
// policy pins it strictly, every other provider that answers (only local ones under localOnly).
func (o *OrchestratorService) pinnedChain(ctx context.Context, name string, policy domain.ProjectPolicy) ([]ports.LLMClient, error) {
	client, ok := o.discovery.GetClientByName(name)
	if !ok {
		return nil, fmt.Errorf("provider %q not found or not active", name)
	}
	if policy.LocalOnly && !isLocalProvider(client) {
		return nil, fmt.Errorf("provider %q is not local and the project policy sets localOnly", name)
	}
	chain := []ports.LLMClient{client}
	if policy.PinStrict {
		return chain, nil
	}
	for _, c := range o.discovery.GetAllClients() {
		if !strings.EqualFold(c.ProviderName(), client.ProviderName()) && c.Ping(ctx) && (!policy.LocalOnly || isLocalProvider(c)) {
			chain = append(chain, c)
		}
	}
	return chain, nil
}

// aliveFor keeps the providers that discovery's health readings show alive and, when the task names a
// model, offer it. It reads the shared, time-bounded health cache (as DetectActive, FindForModel and the
// provider list do) rather than pinging again, so the routing preview and the run that follows judge
// liveness the same way and start on the same provider; a bridge that answers a ping late is not dropped
// between the two.
func (o *OrchestratorService) aliveFor(ctx context.Context, all []ports.LLMClient, task domain.Task) []ports.LLMClient {
	var alive []ports.LLMClient
	for _, c := range all {
		h := make(chan *providerHealth, 1)
		go func() { h <- o.discovery.cachedHealth(c) }()
		select {
		case <-ctx.Done():
			return nil // a cancel or shutdown while a provider is probed: the caller settles the task
		case health := <-h:
			if health.alive && offersModel(ctx, c, task.ModelID) {
				alive = append(alive, c)
			}
		}
	}
	return alive
}

// offersModel reports whether the provider serves the model: it is the active one or in its model list.
// An empty model is served by every provider.
func offersModel(ctx context.Context, c ports.LLMClient, model string) bool {
	if model == "" || strings.EqualFold(c.ActiveModel(), model) {
		return true
	}
	models, err := c.GetAvailableModels(ctx)
	if err != nil {
		return false
	}
	for _, m := range models {
		if strings.EqualFold(m, model) {
			return true
		}
	}
	return false
}

// orderByRole sorts the providers into the chain the role calls for: routine roles try local ones first,
// demanding roles the frontier ones, anything else the frontier ones when there are any and otherwise the
// order they were found in.
func orderByRole(alive []ports.LLMClient, role string) []ports.LLMClient {
	var frontier, local, other []ports.LLMClient
	for _, c := range alive {
		switch {
		case isFrontierProvider(c):
			frontier = append(frontier, c)
		case isLocalProvider(c):
			local = append(local, c)
		default:
			other = append(other, c)
		}
	}
	chain := func(groups ...[]ports.LLMClient) []ports.LLMClient {
		var out []ports.LLMClient
		for _, g := range groups {
			out = append(out, g...)
		}
		return out
	}
	switch {
	case isFastLocalRole(role):
		return chain(local, other, frontier)
	case isFrontierRole(role), len(frontier) > 0:
		return chain(frontier, other, local)
	default:
		return alive
	}
}

// dedupeCandidates puts the preferred client first and drops repeats. A provider and model are one
// candidate: another model of the same provider is another candidate (the model ladder needs it).
func dedupeCandidates(preferred ports.LLMClient, ordered []ports.LLMClient) []ports.LLMClient {
	var result []ports.LLMClient
	seen := make(map[string]bool)
	if preferred != nil {
		result = append(result, preferred)
		seen[strings.ToLower(cooldownKey(preferred))] = true
	}
	for _, c := range ordered {
		key := strings.ToLower(cooldownKey(c))
		if !seen[key] {
			result = append(result, c)
			seen[key] = true
		}
	}
	return result
}
