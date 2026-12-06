package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

const (
	defaultWaitSeconds = 300
	maxWaitSeconds     = 3600
)

// waitPollInterval is how often wait_for_task re-reads the task. With an event feed this only
// catches events that were dropped; without one it is the only way to notice the end.
var waitPollInterval = 2 * time.Second

// progressFunc reports one progress message to the caller of a tool; nil when the caller did
// not ask for progress or the transport cannot carry it.
type progressFunc func(message string)

// toolWaitForTask blocks until the task has left the queue (it completed, failed, was cancelled
// and so on) or the timeout passes, and returns the task like get_task. While it waits it reports
// the reply as the model writes it through progress, if given. A timeout is not an error: the
// task is returned as it is, with timedOut set.
func (s *Server) toolWaitForTask(ctx context.Context, args json.RawMessage, progress progressFunc) (callToolResult, error) {
	var p struct {
		ID             string `json:"id"`
		TimeoutSeconds int    `json:"timeoutSeconds"`
	}
	if err := json.Unmarshal(args, &p); err != nil {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "invalid wait_for_task params"}
	}
	if p.ID == "" {
		return callToolResult{}, &mcpError{code: codeInvalidParams, msg: "id is required"}
	}
	timeout := time.Duration(clampSeconds(p.TimeoutSeconds)) * time.Second

	w := &taskWaiter{id: p.ID, progress: progress, deadline: time.NewTimer(timeout), tick: time.NewTicker(waitPollInterval)}
	defer w.deadline.Stop()
	defer w.tick.Stop()
	// Subscribe before the first read so an event between the two cannot be lost.
	if src, ok := s.orch.(ports.TaskEventSource); ok {
		var cancel func()
		w.events, cancel = src.SubscribeTaskEvents()
		defer cancel()
	}

	for {
		task, err := s.orch.GetTask(p.ID)
		if err != nil {
			return callToolResult{}, fmt.Errorf("mcp: wait_for_task: %w", err)
		}
		if !isUnsettled(task.Status) {
			return waitResult(task, false)
		}
		timedOut, err := w.await(ctx)
		if err != nil {
			return callToolResult{}, err
		}
		if timedOut {
			if task, err = s.orch.GetTask(p.ID); err != nil {
				return callToolResult{}, fmt.Errorf("mcp: wait_for_task: %w", err)
			}
			return waitResult(task, true)
		}
	}
}

// isUnsettled reports whether a task is still on its way (queued, running or held back).
func isUnsettled(status domain.TaskStatus) bool {
	return status == domain.StatusQueued || status == domain.StatusProcessing || status == domain.StatusWaiting
}

// taskWaiter holds what one wait_for_task call waits on: the task's event feed (nil without one),
// the overall deadline and the poll tick.
type taskWaiter struct {
	id       string
	events   <-chan ports.TaskEvent
	progress progressFunc
	deadline *time.Timer
	tick     *time.Ticker
}

// await blocks until the task is worth reading again (a status event or the poll tick, timedOut
// false), the deadline passes (timedOut true) or ctx ends (an error). Events that only carry
// output are passed to progress and do not end the wait.
func (w *taskWaiter) await(ctx context.Context) (timedOut bool, err error) {
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-w.deadline.C:
			return true, nil
		case <-w.tick.C:
			return false, nil
		case ev, ok := <-w.events:
			if !ok {
				w.events = nil // the feed ended; the poll carries on alone
				continue
			}
			if w.isStatusChange(ev) {
				return false, nil
			}
		}
	}
}

// isStatusChange reports whether an event of this task changes its status. Output and restart
// events of the task go to progress; other tasks' events are ignored.
func (w *taskWaiter) isStatusChange(ev ports.TaskEvent) bool {
	if ev.TaskID != w.id {
		return false
	}
	switch ev.Type {
	case ports.EventTaskChunk:
		w.report(ev.Text)
		return false
	case ports.EventTaskRestart:
		w.report("↻ new attempt")
		return false
	}
	return true
}

// report sends one progress message when the caller asked for progress.
func (w *taskWaiter) report(message string) {
	if w.progress != nil {
		w.progress(message)
	}
}

// clampSeconds applies the default for an unset (or negative) timeout and the upper bound.
func clampSeconds(n int) int {
	switch {
	case n <= 0:
		return defaultWaitSeconds
	case n > maxWaitSeconds:
		return maxWaitSeconds
	}
	return n
}

// waitResult is the task as get_task shows it, plus timedOut when the wait ran out.
func waitResult(task domain.Task, timedOut bool) (callToolResult, error) {
	b, err := json.Marshal(struct {
		domain.Task
		TimedOut bool `json:"timedOut,omitempty"`
	}{task, timedOut})
	if err != nil {
		return callToolResult{}, fmt.Errorf("mcp: wait_for_task: marshal: %w", err)
	}
	return textResult(string(b)), nil
}

// ----- Progress over Streamable HTTP -----

// progressMeta is the "_meta" member of a tools/call request.
type progressMeta struct {
	ProgressToken json.RawMessage `json:"progressToken"`
}

// startProgress switches the response to a server-sent event stream when the caller asked for
// progress (a progressToken in _meta, and text/event-stream in Accept) and the connection can
// flush. It returns the progress function and the writer to send the final reply with, which
// frames it as one more event. Otherwise it returns nil and w unchanged: the reply is plain JSON.
func startProgress(w http.ResponseWriter, r *http.Request, meta progressMeta) (progressFunc, http.ResponseWriter) {
	flusher, ok := w.(http.Flusher)
	if len(meta.ProgressToken) == 0 || !ok || !strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		return nil, w
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	fw := &eventWriter{ResponseWriter: w, flusher: flusher}
	n := 0
	return func(message string) {
		n++
		note, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"method":  "notifications/progress",
			"params":  map[string]any{"progressToken": meta.ProgressToken, "progress": n, "message": message},
		})
		_, _ = fw.Write(note)
	}, fw
}

// eventWriter writes every Write call as one server-sent "message" event and flushes it.
type eventWriter struct {
	http.ResponseWriter
	flusher http.Flusher
}

// Write sends p (one JSON-RPC message) as an event.
func (e *eventWriter) Write(p []byte) (int, error) {
	if _, err := fmt.Fprintf(e.ResponseWriter, "event: message\ndata: %s\n\n", strings.TrimSpace(string(p))); err != nil {
		return 0, err
	}
	e.flusher.Flush()
	return len(p), nil
}

// ----- Schema -----

// waitToolDefs lists wait_for_task for tools/list.
func waitToolDefs() []toolDef {
	return []toolDef{{
		Name: "wait_for_task",
		Description: "Block until a task has finished (completed, failed, cancelled, …) and return it like get_task. " +
			"Send a progressToken in _meta and Accept: text/event-stream to receive the model's reply as " +
			"notifications/progress while it is written. A timeout returns the task as it is with timedOut: true.",
		InputSchema: inputSchema{
			Type: "object",
			Properties: map[string]property{
				"id":             {Type: "string", Description: "Task ID returned by submit_task."},
				"timeoutSeconds": {Type: "integer", Description: "How long to wait (default 300, max 3600)."},
			},
			Required: []string{"id"},
		},
	}}
}
