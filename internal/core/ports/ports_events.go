package ports

import (
	"context"
	"nexus-orchestrator/internal/core/domain"
)

// EventType identifies a task lifecycle event.
type EventType string

// The EventType values broadcast to SSE subscribers and the UI.
const (
	EventTaskQueued     EventType = "task.queued"
	EventTaskProcessing EventType = "task.processing"
	EventTaskCompleted  EventType = "task.completed"
	EventTaskFailed     EventType = "task.failed"
	EventTaskCancelled  EventType = "task.cancelled"
	EventTaskTooLarge   EventType = "task.too_large"
	EventTaskNoProvider EventType = "task.no_provider"
	// EventTaskWaiting: every candidate provider is cooling down; the task waits until its reset.
	EventTaskWaiting EventType = "task.waiting"
	EventTaskDraft   EventType = "task.draft"
	EventTaskBacklog EventType = "task.backlog"
	EventTaskUpdated EventType = "task.updated"
	EventTaskStatus  EventType = "task.status"
	// EventTaskChunk carries a piece of the model's reply while it is being generated.
	EventTaskChunk EventType = "task.chunk"
	// EventTaskRestart tells subscribers to discard the text received so far: a new attempt
	// (retry, next provider, next agent turn) starts.
	EventTaskRestart EventType = "task.restart"
	// EventMissionProgress tells subscribers that the live snapshot of a running task changed (a new turn,
	// step, provider or verification state); they read it again from the missions list.
	EventMissionProgress EventType = "mission.progress"
)

// TaskEvent is emitted by OrchestratorService on task lifecycle changes.
type TaskEvent struct {
	ID     int64             `json:"id,omitempty"`
	Type   EventType         `json:"type"`
	TaskID string            `json:"taskId"`
	Status domain.TaskStatus `json:"status"`
	// Text is the piece of reply of a task.chunk event.
	Text string `json:"text,omitempty"`
	// Seq numbers the chunks of one attempt from 1, so a subscriber that was too slow can see a gap.
	Seq int `json:"seq,omitempty"`
}

// TaskEventReplay is an ordered page of durable status events and the retained
// range metadata needed to tell a client whether its cursor has a gap.
type TaskEventReplay struct {
	Events   []TaskEvent
	OldestID int64
	LatestID int64
	Gap      bool
}

// TaskEventReplaySource reads the durable status-event log. Chunk/restart
// events are intentionally not part of this source.
type TaskEventReplaySource interface {
	ReplayTaskEvents(ctx context.Context, since int64) (TaskEventReplay, error)
	LatestTaskEventID(ctx context.Context) (int64, error)
}

// EventBroadcaster is the optional outbound port for publishing task lifecycle events.
// It must be safe for concurrent use. Implementations must be non-blocking.
type EventBroadcaster interface {
	Broadcast(event TaskEvent)
	BroadcastAISessionEvent(event domain.AISessionEvent)
}

// TaskEventSource is optionally implemented by an Orchestrator that lets in-process adapters
// follow task events (lifecycle, task.chunk, task.restart) as they happen. The channel is
// buffered and an event is dropped when a subscriber falls behind, so publishing never blocks.
// cancel removes the subscription and closes the channel; calling it again is harmless.
type TaskEventSource interface {
	SubscribeTaskEvents() (events <-chan TaskEvent, cancel func())
}

// ActivityBroadcaster is an outbound port for broadcasting activity events
// to connected SSE clients.
type ActivityBroadcaster interface {
	BroadcastActivityEvent(a domain.AIActivity)
}
