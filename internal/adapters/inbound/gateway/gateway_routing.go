package gateway

import (
	"context"
	"errors"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
	"slices"
	"strings"
	"time"
)

// ResolveChain returns the ordered candidate chain and applicable ladder for modelOrRole.
func (g *Gateway) ResolveChain(ctx context.Context, modelOrRole, projectPath string) ([]ports.LLMClient, []string, error) {
	if g.discovery == nil {
		return nil, nil, errors.New("gateway: discovery service not initialized")
	}
	all := g.discovery.GetAllClients()
	if len(all) == 0 {
		return nil, nil, errors.New("gateway: no LLM providers registered")
	}
	if modelOrRole == "" {
		modelOrRole = g.cfg.DefaultRole
	}
	target := strings.TrimSpace(modelOrRole)
	preferred := findPreferredClient(ctx, all, target)

	// Prefer candidates that respond to ping; if none respond, consider all candidates for preview.
	var alive []ports.LLMClient
	for _, c := range all {
		if c.Ping(ctx) {
			alive = append(alive, c)
		}
	}
	candidates := alive
	if len(candidates) == 0 {
		candidates = all
	}

	policy, ok, err := g.readPolicy(ctx, projectPath)
	if err != nil && g.cfg.Policy != nil {
		return nil, nil, fmt.Errorf("gateway: resolve project policy: %w", err)
	}
	if err != nil || !ok {
		policy = domain.ProjectPolicy{}
	}
	ladder := policy.LadderFor(target)

	ordered := make([]ports.LLMClient, len(candidates))
	copy(ordered, candidates)

	if len(ladder) > 0 {
		pos := func(c ports.LLMClient) int {
			for i, r := range ladder {
				if domain.RungMatches(r, c.ProviderName(), c.ActiveModel()) {
					return i
				}
			}
			return len(ladder)
		}
		slices.SortStableFunc(ordered, func(a, b ports.LLMClient) int {
			return pos(a) - pos(b)
		})
	} else {
		ordered = orderProvidersByRole(ordered, target)
	}

	chain := partitionCooling(ordered, g.discovery, time.Now())
	if preferred != nil {
		var deduped []ports.LLMClient
		deduped = append(deduped, preferred)
		for _, c := range chain {
			if !sameProvider(c, preferred) {
				deduped = append(deduped, c)
			}
		}
		chain = deduped
	}

	return chain, ladder, nil
}

// findPreferredClient finds a client matching target name or model.
func findPreferredClient(ctx context.Context, all []ports.LLMClient, target string) ports.LLMClient {
	for _, c := range all {
		if strings.EqualFold(c.ProviderName(), target) {
			return c
		}
	}
	for _, c := range all {
		if strings.EqualFold(c.ActiveModel(), target) {
			return c
		}
		models, err := c.GetAvailableModels(ctx)
		if err == nil {
			for _, m := range models {
				if strings.EqualFold(m, target) {
					return c
				}
			}
		}
	}
	return nil
}

// partitionCooling partitions cooling providers to the tail of the candidate list.
func partitionCooling(ordered []ports.LLMClient, discovery *services.DiscoveryService, now time.Time) []ports.LLMClient {
	var ready, cooling []ports.LLMClient
	for _, c := range ordered {
		if _, isCooling := discovery.Cooldown(c, now); isCooling {
			cooling = append(cooling, c)
		} else {
			ready = append(ready, c)
		}
	}
	return append(ready, cooling...)
}

// orderProvidersByRole sorts providers giving preference to frontier or local providers depending on role.
func orderProvidersByRole(alive []ports.LLMClient, role string) []ports.LLMClient {
	r := strings.ToLower(role)
	var frontier, local, other []ports.LLMClient
	for _, c := range alive {
		name := strings.ToLower(c.ProviderName())
		switch {
		case strings.Contains(name, "anthropic") || strings.Contains(name, "gemini") || strings.Contains(name, "openai") || strings.Contains(name, "copilot"):
			frontier = append(frontier, c)
		case strings.Contains(name, "ollama") || strings.Contains(name, "lmstudio") || strings.Contains(name, "local"):
			local = append(local, c)
		default:
			other = append(other, c)
		}
	}

	if r == "architect" || r == "planner" || r == "reviewer" {
		return append(append(frontier, other...), local...)
	}
	return append(append(local, other...), frontier...)
}

// sameProvider compares two providers by name and active model.
func sameProvider(a, b ports.LLMClient) bool {
	return strings.EqualFold(a.ProviderName(), b.ProviderName()) && a.ActiveModel() == b.ActiveModel()
}
