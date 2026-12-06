package main

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
)

// ListAISessions returns all registered AI sessions.
func (a *App) ListAISessions() ([]domain.AISession, error) {
	sessions, err := a.orchestrator.ListAISessions(context.Background())
	if err != nil {
		return nil, fmt.Errorf("app: list ai sessions: %w", err)
	}
	return sessions, nil
}

// RegisterAISession registers a new AI session and returns it with a server-assigned ID.
func (a *App) RegisterAISession(session domain.AISession) (domain.AISession, error) {
	result, err := a.orchestrator.RegisterAISession(context.Background(), session)
	if err != nil {
		return domain.AISession{}, fmt.Errorf("app: register ai session: %w", err)
	}
	return result, nil
}

// DeregisterAISession removes the AI session with the given ID.
func (a *App) DeregisterAISession(id string) error {
	if err := a.orchestrator.DeregisterAISession(context.Background(), id); err != nil {
		return fmt.Errorf("app: deregister ai session: %w", err)
	}
	return nil
}

// HeartbeatAISession refreshes the last-activity timestamp of the AI session with the given ID.
func (a *App) HeartbeatAISession(id string) error {
	if err := a.orchestrator.HeartbeatAISession(context.Background(), id); err != nil {
		return fmt.Errorf("app: heartbeat ai session: %w", err)
	}
	return nil
}

// PurgeDisconnectedSessions deletes all AI sessions that are disconnected and
// older than 2 hours. Returns the number of sessions purged.
func (a *App) PurgeDisconnectedSessions() (int, error) {
	n, err := a.orchestrator.PurgeDisconnectedSessions(context.Background())
	if err != nil {
		return 0, fmt.Errorf("app: purge disconnected sessions: %w", err)
	}
	return n, nil
}

// ClaimTask assigns a QUEUED task to the given AI session.
func (a *App) ClaimTask(taskID string, sessionID string) (domain.Task, error) {
	t, err := a.orchestrator.ClaimTask(context.Background(), taskID, sessionID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("app: claim task: %w", err)
	}
	t.ComputeDuration()
	return t, nil
}

// UpdateTaskStatus allows an external AI session to report task completion or failure.
func (a *App) UpdateTaskStatus(taskID string, sessionID string, status string, logs string) (domain.Task, error) {
	t, err := a.orchestrator.UpdateTaskStatus(context.Background(), taskID, sessionID, domain.TaskStatus(status), logs)
	if err != nil {
		return domain.Task{}, fmt.Errorf("app: update task status: %w", err)
	}
	t.ComputeDuration()
	return t, nil
}
