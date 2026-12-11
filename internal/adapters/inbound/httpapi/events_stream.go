package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// eventPollInterval is how often a durable subscriber catches up from the journal; tests shorten it.
var eventPollInterval = time.Second

// eventKeepAliveInterval is how often a quiet stream sends a comment line so that proxies and clients with
// an idle limit keep the connection open; tests shorten it.
var eventKeepAliveInterval = 15 * time.Second

// eventStream is the per-connection state of one /api/events subscriber.
type eventStream struct {
	w       http.ResponseWriter
	flusher http.Flusher
	lastID  int64
}

// handleEvents serves a Server-Sent Events stream that multiplexes task lifecycle
// events (default event type) and log entries (event: log).
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if s.hub == nil {
		writeJSONError(w, "SSE not configured", http.StatusServiceUnavailable)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	cursor, hasCursor, ok := s.resolveEventCursor(w, r)
	if !ok {
		return
	}
	taskCh := s.hub.Subscribe()
	defer s.hub.Unsubscribe(taskCh)
	var replay ports.TaskEventReplay
	if s.eventReplay != nil {
		// Subscribe before draining so transitions racing the initial high-water
		// mark or replay query appear in the journal, the live channel, or both.
		var err error
		replay, err = s.eventReplay.ReplayTaskEvents(r.Context(), cursor)
		if err != nil {
			writeJSONError(w, "could not read task event replay", http.StatusInternalServerError)
			return
		}
	}
	logCh, unsubscribeLogs := s.subscribeLogs()
	defer unsubscribeLogs()

	writeStreamPreamble(w, flusher)
	es := &eventStream{w: w, flusher: flusher, lastID: cursor}
	if hasCursor || len(replay.Events) > 0 || replay.Gap {
		if !es.deliverReplay(replay) {
			return
		}
	}
	// Hub notifications are deliberately lossy. Durable subscribers periodically
	// catch up even when the last notification was dropped by a full queue.
	tick, stopTicker := s.replayTicks()
	defer stopTicker()
	s.relayEvents(r.Context(), es, taskCh, logCh, tick, hasCursor)
}

// subscribeLogs subscribes to the log stream when there is one. The channel is nil otherwise, which
// blocks forever in a select, and the returned function undoes the subscription.
func (s *Server) subscribeLogs() (chan domain.LogEntry, func()) {
	if s.logHub == nil {
		return nil, func() {}
	}
	ch := s.logHub.Subscribe()
	return ch, func() { s.logHub.Unsubscribe(ch) }
}

// writeStreamPreamble sends the SSE headers and the first "connected" message.
func writeStreamPreamble(w http.ResponseWriter, flusher http.Flusher) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, "data: {\"type\":\"connected\"}\n\n")
	flusher.Flush()
}

// replayTicks returns the channel that says when to catch up from the journal, or nil when there is
// no journal, and the function that stops it.
func (s *Server) replayTicks() (<-chan time.Time, func()) {
	if s.eventReplay == nil {
		return nil, func() {}
	}
	ticker := time.NewTicker(eventPollInterval)
	return ticker.C, ticker.Stop
}

// relayEvents forwards task events, journal catch-ups and log entries to the client until it goes away
// or a write fails.
func (s *Server) relayEvents(ctx context.Context, es *eventStream, taskCh <-chan []byte, logCh <-chan domain.LogEntry, tick <-chan time.Time, hasCursor bool) {
	keepAlive := time.NewTicker(eventKeepAliveInterval)
	defer keepAlive.Stop()
	for {
		select {
		case <-keepAlive.C:
			if !es.writeKeepAlive() {
				return
			}
		case <-tick:
			if !s.pollReplay(ctx, es) {
				return
			}
		case msg, ok := <-taskCh:
			if !ok || !s.relayTaskMessage(ctx, es, msg, hasCursor) {
				return
			}
		case entry, ok := <-logCh:
			if !ok {
				return
			}
			es.writeLog(entry)
		case <-ctx.Done():
			return
		}
	}
}

// writeKeepAlive sends an SSE comment, which clients ignore, and reports whether the connection is still writable.
func (e *eventStream) writeKeepAlive() bool {
	if _, err := fmt.Fprint(e.w, ": keep-alive\n\n"); err != nil {
		return false
	}
	e.flusher.Flush()
	return true
}

// resolveEventCursor picks the replay start. It writes the error response itself
// and reports ok=false when the stream cannot be served.
func (s *Server) resolveEventCursor(w http.ResponseWriter, r *http.Request) (cursor int64, hasCursor, ok bool) {
	cursor, hasCursor, err := eventCursor(r)
	if err != nil {
		writeJSONError(w, "invalid event cursor", http.StatusBadRequest)
		return 0, false, false
	}
	if hasCursor {
		if s.eventReplay == nil {
			writeJSONError(w, "event replay not configured", http.StatusServiceUnavailable)
			return 0, false, false
		}
		return cursor, true, true
	}
	if s.eventReplay != nil {
		// Capture the high-water mark before subscribing: without an explicit
		// cursor, events that predate the connection remain intentionally absent.
		cursor, err = s.eventReplay.LatestTaskEventID(r.Context())
		if err != nil {
			log.Printf("httpapi: establish task event cursor: %v", err)
			writeJSONError(w, "could not read latest task event ID", http.StatusServiceUnavailable)
			return 0, false, false
		}
	}
	return cursor, false, true
}

// deliverReplay writes a replay batch and advances the cursor; false means the client is gone.
func (e *eventStream) deliverReplay(batch ports.TaskEventReplay) bool {
	if batch.Gap {
		writeReplayGap(e.w, e.lastID, batch, e.flusher)
		if batch.OldestID > e.lastID+1 {
			e.lastID = batch.OldestID - 1
		} else if batch.OldestID == 0 {
			e.lastID = batch.LatestID
		}
	}
	for _, event := range batch.Events {
		if event.ID <= e.lastID {
			continue
		}
		if _, err := e.w.Write(taskEventSSE(event)); err != nil {
			return false
		}
		e.lastID = event.ID
		e.flusher.Flush()
	}
	// Once the gap has been reported and all retained events delivered, a
	// pruned tail must not cause the same gap on every subsequent poll.
	if batch.Gap && batch.LatestID > e.lastID {
		e.lastID = batch.LatestID
	}
	return true
}

// writeLog emits one log entry as an "event: log" frame.
func (e *eventStream) writeLog(entry domain.LogEntry) {
	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	fmt.Fprintf(e.w, "event: log\ndata: %s\n\n", data)
	e.flusher.Flush()
}

// pollReplay catches the subscriber up from the durable journal; false ends the stream.
func (s *Server) pollReplay(ctx context.Context, es *eventStream) bool {
	batch, err := s.eventReplay.ReplayTaskEvents(ctx, es.lastID)
	if err != nil {
		log.Printf("httpapi: poll task status events: %v", err)
		return false
	}
	return es.deliverReplay(batch)
}

// relayTaskMessage forwards one hub message; false ends the stream.
func (s *Server) relayTaskMessage(ctx context.Context, es *eventStream, msg []byte, hasCursor bool) bool {
	if event, status := eventStatus(msg); status && s.eventReplay != nil {
		return s.relayStatusWakeup(ctx, es, event)
	}
	if hasCursor {
		if eventID := sseEventID(msg); eventID > 0 {
			if eventID <= es.lastID {
				return true
			}
			es.lastID = eventID
		}
	}
	if _, err := es.w.Write(msg); err != nil {
		return false
	}
	es.flusher.Flush()
	return true
}

// relayStatusWakeup replays committed transitions after a status notification.
func (s *Server) relayStatusWakeup(ctx context.Context, es *eventStream, event ports.TaskEvent) bool {
	newEvents, err := s.eventReplay.ReplayTaskEvents(ctx, es.lastID)
	if err != nil {
		log.Printf("httpapi: read task status events: %v", err)
		return false
	}
	matched := false
	for _, stored := range newEvents.Events {
		if stored.TaskID == event.TaskID && stored.Status == event.Status && stored.Type == event.Type {
			matched = true
			break
		}
	}
	if !matched {
		log.Printf("httpapi: ignored status wakeup for task %s (%s): no new committed transition (possibly already delivered or before subscription)", event.TaskID, event.Status)
	}
	return es.deliverReplay(newEvents)
}

// eventStatus extracts a task status notification from a hub message.
func eventStatus(message []byte) (ports.TaskEvent, bool) {
	for _, line := range strings.Split(string(message), "\n") {
		if strings.HasPrefix(line, "data: ") {
			var event ports.TaskEvent
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event); err != nil {
				return ports.TaskEvent{}, false
			}
			return event, isReplayableStatusType(event.Type)
		}
	}
	return ports.TaskEvent{}, false
}

// writeReplayGap tells clients the requested cursor predates the retained event range.
func writeReplayGap(w http.ResponseWriter, cursor int64, replay ports.TaskEventReplay, flusher http.Flusher) {
	gap, _ := json.Marshal(struct {
		Type     string `json:"type"`
		Since    int64  `json:"since"`
		OldestID int64  `json:"oldestId"`
		LatestID int64  `json:"latestId"`
	}{"replay-gap", cursor, replay.OldestID, replay.LatestID})
	fmt.Fprintf(w, "event: replay-gap\ndata: %s\n\n", gap)
	flusher.Flush()
}

// eventCursor parses Last-Event-ID or the additive ?since cursor.
func eventCursor(r *http.Request) (int64, bool, error) {
	raw, present := r.URL.Query()["since"]
	value := ""
	hasCursor := false
	if header := strings.TrimSpace(r.Header.Get("Last-Event-ID")); header != "" {
		value, hasCursor = header, true
	} else if present {
		if len(raw) != 1 {
			return 0, true, fmt.Errorf("httpapi: multiple since cursors")
		}
		value, hasCursor = raw[0], true
	}
	if !hasCursor {
		return 0, false, nil
	}
	cursor, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || cursor < 0 {
		return 0, true, fmt.Errorf("httpapi: invalid event cursor")
	}
	return cursor, true, nil
}

// sseEventID reads a numeric SSE id field from a queued message.
func sseEventID(message []byte) int64 {
	line, _, ok := strings.Cut(string(message), "\n")
	if !ok || !strings.HasPrefix(line, "id: ") {
		return 0
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(line, "id: "), 10, 64)
	if err != nil {
		return 0
	}
	return id
}
