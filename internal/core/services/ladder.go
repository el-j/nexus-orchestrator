package services

import (
	"slices"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// rungOf returns the index of the first ladder rung that fits c, or -1.
func rungOf(ladder []string, c ports.LLMClient) int {
	for i, r := range ladder {
		if domain.RungMatches(r, c.ProviderName(), c.ActiveModel()) {
			return i
		}
	}
	return -1
}

// routeChain orders the candidate providers of a task: first by the project's ladder for the task's
// role (cheapest rung first; providers outside the ladder after its rungs), then providers whose plan
// allowance is nearly used up behind the others (see routeByQuota). It never removes a candidate. A
// task that names its provider is left alone. It returns the chain and the ladder that applies.
func (o *OrchestratorService) routeChain(chain []ports.LLMClient, task domain.Task) ([]ports.LLMClient, []string) {
	policy, ok, err := loadWorkspacePolicy(o.workspaces, task.ProjectPath)
	if err != nil || !ok {
		policy = domain.ProjectPolicy{}
	}
	o.enforceBudgets(chain, policy)
	if task.ProviderName != "" {
		return chain, nil
	}
	out := slices.Clone(chain)
	ladder := policy.LadderFor(task.Role)
	if len(ladder) == 0 {
		if cfg, cfgErr := o.GetRuntimeConfig(o.dbCtx()); cfgErr == nil && len(cfg.DefaultLadder) > 0 {
			ladder = (domain.ProjectPolicy{Ladder: cfg.DefaultLadder}).LadderFor(task.Role)
		}
	}
	if len(ladder) > 0 {
		pos := func(c ports.LLMClient) int {
			if i := rungOf(ladder, c); i >= 0 {
				return i
			}
			return len(ladder)
		}
		slices.SortStableFunc(out, func(a, b ports.LLMClient) int { return pos(a) - pos(b) })
	} else {
		out = OrderChainByAffinity(out, task, 0)
	}
	return o.partitionByQuota(out, policy.QuotaLimit()), ladder
}

// stepUp returns the provider that should correct a failed verification instead of cur: the nearest
// rung above cur's that is not cooling down. Without a ladder it is the next candidate of the chain
// (see nextCandidate). It returns cur when cur is not on the ladder or already on its top rung, and
// always when the task pinned its provider: the operator chose who does the work, and the chain behind
// a pinned provider holds whatever else answers, which may be a weaker model.
func (o *OrchestratorService) stepUp(run *runHandle, cur ports.LLMClient) ports.LLMClient {
	if run.pinned {
		return cur
	}
	if len(run.ladder) == 0 {
		return o.nextCandidate(run, cur)
	}
	here := rungOf(run.ladder, cur)
	if here < 0 {
		return cur
	}
	var best ports.LLMClient
	bestRung := len(run.ladder)
	now := time.Now()
	for _, c := range run.chain {
		r := rungOf(run.ladder, c)
		if r <= here || r >= bestRung {
			continue
		}
		if _, cooling := o.discovery.Cooldown(c, now); cooling || !o.discovery.cachedHealth(c).alive {
			continue
		}
		best, bestRung = c, r
	}
	if best == nil {
		return cur
	}
	return best
}

// nextCandidate returns the candidate after cur in the task's chain that is not cooling down, so that a
// failed verification is not corrected by the very model that just failed or by one that does not answer;
// cur when there is none.
func (o *OrchestratorService) nextCandidate(run *runHandle, cur ports.LLMClient) ports.LLMClient {
	at := slices.IndexFunc(run.chain, func(c ports.LLMClient) bool { return cooldownKey(c) == cooldownKey(cur) })
	now := time.Now()
	for _, c := range run.chain[at+1:] { // cur always comes from the chain; were it not, the whole chain is the candidates
		if _, cooling := o.discovery.Cooldown(c, now); !cooling && o.discovery.cachedHealth(c).alive {
			return c
		}
	}
	return cur
}
