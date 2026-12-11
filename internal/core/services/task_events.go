package services

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// statusEventType maps a TaskStatus to its corresponding EventType.
var statusEventMap = map[domain.TaskStatus]ports.EventType{
	domain.StatusQueued:     ports.EventTaskQueued,
	domain.StatusProcessing: ports.EventTaskProcessing,
	domain.StatusCompleted:  ports.EventTaskCompleted,
	domain.StatusFailed:     ports.EventTaskFailed,
	domain.StatusCancelled:  ports.EventTaskCancelled,
	domain.StatusTooLarge:   ports.EventTaskTooLarge,
	domain.StatusNoProvider: ports.EventTaskNoProvider,
	domain.StatusWaiting:    ports.EventTaskWaiting,
	domain.StatusDraft:      ports.EventTaskDraft,
	domain.StatusBacklog:    ports.EventTaskBacklog,
}

// statusEventType returns the event that announces a task status.
func statusEventType(s domain.TaskStatus) ports.EventType {
	if eventType, ok := statusEventMap[s]; ok {
		return eventType
	}
	return ports.EventTaskStatus
}

// emit publishes a TaskEvent if a broadcaster is configured.
// It acquires the mutex only to read the broadcaster pointer, then releases it
// before calling Broadcast so the hub's own lock is never nested under o.mu.
func (o *OrchestratorService) emit(taskID string, status domain.TaskStatus) {
	o.recordOutcome(taskID, status)
	o.dispatch(ports.TaskEvent{
		Type:   statusEventType(status),
		TaskID: taskID,
		Status: status,
	})
	switch status {
	case domain.StatusCompleted:
		o.signalWorker()
	case domain.StatusFailed, domain.StatusCancelled:
		o.failBlockedDependents(taskID, status)
	}
}

// ReplayTaskEvents exposes the repository's durable status-event window to
// inbound adapters without coupling the core service to SQLite.
func (o *OrchestratorService) ReplayTaskEvents(ctx context.Context, since int64) (ports.TaskEventReplay, error) {
	source, ok := o.repo.(ports.TaskEventReplaySource)
	if !ok {
		return ports.TaskEventReplay{}, fmt.Errorf("orchestrator: replay task events: durable event replay unavailable")
	}
	return source.ReplayTaskEvents(ctx, since)
}

// LatestTaskEventID returns the durable task status-event sequence high-water mark.
func (o *OrchestratorService) LatestTaskEventID(ctx context.Context) (int64, error) {
	source, ok := o.repo.(ports.TaskEventReplaySource)
	if !ok {
		return 0, fmt.Errorf("orchestrator: latest task event ID: durable event replay unavailable")
	}
	return source.LatestTaskEventID(ctx)
}
