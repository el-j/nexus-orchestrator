package gateway

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/services"
)

// ApplyPolicyBudget trims inbound messages according to project policy or client-specified budget.
func ApplyPolicyBudget(msgs []domain.Message, projectPath string, clientBudget int) []domain.Message {
	budget := clientBudget
	if budget <= 0 && projectPath != "" {
		if policy, ok, _ := services.LoadProjectPolicy(projectPath); ok && policy.HistoryBudget > 0 {
			budget = policy.HistoryBudget
		}
	}
	if budget > 0 {
		return services.TrimHistoryTokens(msgs, budget)
	}
	return msgs
}

// readPolicy uses the configured confined policy manager when present.
func (g *Gateway) readPolicy(ctx context.Context, projectPath string) (domain.ProjectPolicy, bool, error) {
	if g.cfg.Policy != nil {
		if projectPath == "" {
			return domain.ProjectPolicy{}, false, nil
		}
		return g.cfg.Policy.GetProjectPolicy(ctx, projectPath)
	}
	return services.LoadProjectPolicy(projectPath)
}

// applyPolicyBudget applies the same budget using the configured policy manager.
func (g *Gateway) applyPolicyBudget(ctx context.Context, msgs []domain.Message, projectPath string, clientBudget int) ([]domain.Message, error) {
	budget := clientBudget
	if budget <= 0 && projectPath != "" {
		policy, ok, err := g.readPolicy(ctx, projectPath)
		if err != nil && g.cfg.Policy != nil {
			return nil, fmt.Errorf("gateway: resolve project policy: %w", err)
		}
		if ok && policy.HistoryBudget > 0 {
			budget = policy.HistoryBudget
		}
	}
	if budget > 0 {
		return services.TrimHistoryTokens(msgs, budget), nil
	}
	return msgs, nil
}
