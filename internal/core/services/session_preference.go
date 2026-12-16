package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// SetAISessionPreference records which provider and model do the work of a session. The provider must be
// one that is registered; an empty provider clears the preference, and a model needs a provider. Tasks that
// carry the session's id and name no provider of their own inherit the choice when they are submitted.
func (o *OrchestratorService) SetAISessionPreference(ctx context.Context, id, provider, model string) (domain.AISession, error) {
	o.mu.Lock()
	repo := o.aiSessionRepo
	o.mu.Unlock()
	if repo == nil {
		return domain.AISession{}, errors.New("orchestrator: set session preference: no session repo configured")
	}
	if provider == "" && model != "" {
		return domain.AISession{}, fmt.Errorf("orchestrator: set session preference: %w: a model needs a provider", domain.ErrInvalidRequest)
	}
	if provider != "" {
		if _, ok := o.discovery.GetClientByName(provider); !ok {
			return domain.AISession{}, fmt.Errorf("orchestrator: set session preference: %w: provider %q is not registered", domain.ErrInvalidRequest, provider)
		}
	}
	s, err := repo.GetAISessionByID(ctx, id)
	if err != nil {
		return domain.AISession{}, fmt.Errorf("orchestrator: set session preference: %w", err)
	}
	s.PreferredProvider, s.PreferredModel, s.UpdatedAt = provider, model, time.Now()
	if err := repo.SaveAISession(ctx, s); err != nil {
		return domain.AISession{}, fmt.Errorf("orchestrator: set session preference: %w", err)
	}
	return s, nil
}

// applySessionPreference gives a task of an agent session the session's preferred provider and model when
// the task names no provider itself. A task of an unknown session, or of one without a preference, is left
// as it is: the preference is a default, never a reason to refuse work.
func (o *OrchestratorService) applySessionPreference(ctx context.Context, task *domain.Task) {
	if task.AISessionID == "" || task.ProviderName != "" {
		return
	}
	o.mu.Lock()
	repo := o.aiSessionRepo
	o.mu.Unlock()
	if repo == nil {
		return
	}
	s, err := repo.GetAISessionByID(ctx, task.AISessionID)
	if err != nil || s.PreferredProvider == "" {
		return
	}
	task.ProviderName = s.PreferredProvider
	if task.ModelID == "" {
		task.ModelID = s.PreferredModel
	}
}
