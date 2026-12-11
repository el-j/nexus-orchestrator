package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// sseSink records what an event stream writes and can start failing after a number of writes.
type sseSink struct {
	header   http.Header
	buf      bytes.Buffer
	writes   int
	failFrom int // 1-based write number from which writes fail; 0 never fails
	flushes  int
}

func newSink(failFrom int) *sseSink { return &sseSink{header: http.Header{}, failFrom: failFrom} }

func (s *sseSink) Header() http.Header { return s.header }
func (s *sseSink) WriteHeader(int)     {}
func (s *sseSink) Flush()              { s.flushes++ }
func (s *sseSink) Write(p []byte) (int, error) {
	s.writes++
	if s.failFrom > 0 && s.writes >= s.failFrom {
		return 0, errors.New("client went away")
	}
	return s.buf.Write(p)
}

func newStream(sink *sseSink, last int64) *eventStream {
	return &eventStream{w: sink, flusher: sink, lastID: last}
}

func statusEvent(id int64) ports.TaskEvent {
	return ports.TaskEvent{ID: id, Type: ports.EventTaskCompleted, TaskID: "t", Status: domain.StatusCompleted}
}

func TestEventStatusAndSSEID(t *testing.T) {
	wakeup := string(taskEventSSE(statusEvent(7)))
	if event, ok := eventStatus([]byte(wakeup)); !ok || event.TaskID != "t" {
		t.Errorf("status wakeup = %+v, %t", event, ok)
	}
	if _, ok := eventStatus([]byte("data: {not json}\n\n")); ok {
		t.Error("malformed payload accepted")
	}
	if _, ok := eventStatus([]byte(": keep-alive\n\n")); ok {
		t.Error("message without data accepted")
	}
	chunk := taskEventSSE(ports.TaskEvent{ID: 3, Type: ports.EventTaskChunk, TaskID: "t", Text: "x"})
	if event, ok := eventStatus(chunk); ok || event.ID != 0 {
		t.Errorf("chunk treated as status: %+v, %t", event, ok)
	}
	for message, want := range map[string]int64{
		"id: 5\ndata: x\n\n": 5,
		"data: x\n\n":        0,
		"id: 5":              0,
		"id: five\ndata: x":  0,
		"":                   0,
	} {
		if got := sseEventID([]byte(message)); got != want {
			t.Errorf("sseEventID(%q) = %d, want %d", message, got, want)
		}
	}
}

func TestEventCursorParsing(t *testing.T) {
	for url, want := range map[string]struct {
		cursor int64
		has    bool
		err    bool
	}{
		"/api/events":                 {0, false, false},
		"/api/events?since=4":         {4, true, false},
		"/api/events?since=1&since=2": {0, true, true},
		"/api/events?since=-1":        {0, true, true},
		"/api/events?since=abc":       {0, true, true},
	} {
		cursor, has, err := eventCursor(httptest.NewRequest(http.MethodGet, url, http.NoBody))
		if cursor != want.cursor || has != want.has || (err != nil) != want.err {
			t.Errorf("%s: cursor=%d has=%t err=%v", url, cursor, has, err)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/api/events?since=1", http.NoBody)
	req.Header.Set("Last-Event-ID", " 9 ")
	if cursor, has, err := eventCursor(req); cursor != 9 || !has || err != nil {
		t.Errorf("Last-Event-ID wins: cursor=%d has=%t err=%v", cursor, has, err)
	}
}

func TestDeliverReplayAdvancesTheCursorPastGapsAndPrunedTails(t *testing.T) {
	t.Run("gap before the retained range", func(t *testing.T) {
		sink := newSink(0)
		es := newStream(sink, 2)
		ok := es.deliverReplay(ports.TaskEventReplay{Gap: true, OldestID: 10, LatestID: 12,
			Events: []ports.TaskEvent{statusEvent(1), statusEvent(10), statusEvent(11), statusEvent(12)}})
		if !ok || es.lastID != 12 || !strings.Contains(sink.buf.String(), "replay-gap") || strings.Contains(sink.buf.String(), "id: 1\n") {
			t.Fatalf("ok=%t lastID=%d output=%q", ok, es.lastID, sink.buf.String())
		}
	})
	t.Run("nothing retained", func(t *testing.T) {
		es := newStream(newSink(0), 2)
		if !es.deliverReplay(ports.TaskEventReplay{Gap: true, OldestID: 0, LatestID: 40}) || es.lastID != 40 {
			t.Fatalf("lastID = %d", es.lastID)
		}
	})
	t.Run("pruned tail is skipped once", func(t *testing.T) {
		es := newStream(newSink(0), 5)
		if !es.deliverReplay(ports.TaskEventReplay{Gap: true, OldestID: 6, LatestID: 20, Events: []ports.TaskEvent{statusEvent(6)}}) || es.lastID != 20 {
			t.Fatalf("lastID = %d", es.lastID)
		}
	})
	t.Run("client is gone", func(t *testing.T) {
		es := newStream(newSink(1), 0)
		if es.deliverReplay(ports.TaskEventReplay{Events: []ports.TaskEvent{statusEvent(1)}}) {
			t.Fatal("write failure not reported")
		}
	})
}

type failingReplay struct {
	events ports.TaskEventReplay
	err    error
	latest int64
}

func (f failingReplay) ReplayTaskEvents(context.Context, int64) (ports.TaskEventReplay, error) {
	return f.events, f.err
}
func (f failingReplay) LatestTaskEventID(context.Context) (int64, error) { return f.latest, f.err }

func TestRelayTaskMessageDeduplicatesByCursor(t *testing.T) {
	s := NewServer(nil, nil, NewHub())
	sink := newSink(0)
	es := newStream(sink, 5)
	old := []byte("id: 4\ndata: {\"type\":\"task.chunk\"}\n\n")
	if !s.relayTaskMessage(context.Background(), es, old, true) || sink.writes != 0 {
		t.Fatalf("an already delivered id was forwarded (%d writes)", sink.writes)
	}
	fresh := []byte("id: 6\ndata: {\"type\":\"task.chunk\"}\n\n")
	if !s.relayTaskMessage(context.Background(), es, fresh, true) || es.lastID != 6 || sink.writes != 1 {
		t.Fatalf("fresh id: lastID=%d writes=%d", es.lastID, sink.writes)
	}
	if s.relayTaskMessage(context.Background(), newStream(newSink(1), 0), fresh, false) {
		t.Fatal("write failure not reported")
	}
}

func TestReplayFailuresEndTheStream(t *testing.T) {
	s := NewServer(nil, nil, NewHub()).WithEventReplaySource(failingReplay{err: errors.New("db closed")})
	es := newStream(newSink(0), 0)
	if s.pollReplay(context.Background(), es) {
		t.Error("poll failure did not end the stream")
	}
	if s.relayStatusWakeup(context.Background(), es, statusEvent(1)) {
		t.Error("wakeup failure did not end the stream")
	}
}

func TestHandleEventsCursorAndReplayErrors(t *testing.T) {
	get := func(s *Server, url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.handleEvents(rec, httptest.NewRequest(http.MethodGet, url, http.NoBody))
		return rec
	}
	if rec := get(NewServer(nil, nil, NewHub()), "/api/events?since=1"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("cursor without replay support: %d", rec.Code)
	}
	if rec := get(NewServer(nil, nil, NewHub()), "/api/events?since=x"); rec.Code != http.StatusBadRequest {
		t.Errorf("invalid cursor: %d", rec.Code)
	}
	broken := NewServer(nil, nil, NewHub()).WithEventReplaySource(failingReplay{err: errors.New("db closed")})
	if rec := get(broken, "/api/events"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no cursor and failing store: %d", rec.Code)
	}
	if rec := get(broken, "/api/events?since=1"); rec.Code != http.StatusInternalServerError {
		t.Errorf("cursor and failing replay: %d", rec.Code)
	}
	rec := httptest.NewRecorder()
	broken.handleLatestEventID(rec, httptest.NewRequest(http.MethodGet, "/api/events/latest", http.NoBody))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("latest with failing store: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	NewServer(nil, nil, NewHub()).handleLatestEventID(rec, httptest.NewRequest(http.MethodGet, "/api/events/latest", http.NoBody))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("latest without store: %d", rec.Code)
	}
}

func TestHandleEventsStopsWhenTheInitialReplayCannotBeWritten(t *testing.T) {
	source := failingReplay{events: ports.TaskEventReplay{Events: []ports.TaskEvent{statusEvent(1)}}}
	s := NewServer(nil, nil, NewHub()).WithEventReplaySource(source)
	done := make(chan struct{})
	sink := newSink(2)
	go func() {
		s.handleEvents(sink, httptest.NewRequest(http.MethodGet, "/api/events?since=0", http.NoBody))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream kept running after the client stopped receiving")
	}
	if sink.writes < 2 {
		t.Errorf("writes = %d, want the failing write to have been attempted", sink.writes)
	}
}

func TestHandleEventsEndsWhenThePeriodicCatchUpFails(t *testing.T) {
	old := eventPollInterval
	eventPollInterval = 5 * time.Millisecond
	t.Cleanup(func() { eventPollInterval = old })
	source := &flakyReplay{}
	s := NewServer(nil, nil, NewHub()).WithEventReplaySource(source)
	done := make(chan struct{})
	go func() {
		s.handleEvents(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/events", http.NoBody))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end after the catch-up failed")
	}
}

// flakyReplay succeeds for the subscription itself and fails every later catch-up.
type flakyReplay struct{ calls atomic.Int32 }

func (f *flakyReplay) ReplayTaskEvents(context.Context, int64) (ports.TaskEventReplay, error) {
	if f.calls.Add(1) == 1 {
		return ports.TaskEventReplay{}, nil
	}
	return ports.TaskEventReplay{}, errors.New("db closed")
}
func (f *flakyReplay) LatestTaskEventID(context.Context) (int64, error) { return 0, nil }

// A quiet stream must keep sending something, or a proxy with an idle limit (60 to 120 seconds is
// common) closes it and the consumer sees the stream die every few minutes.
func TestHandleEventsSendsAKeepAliveCommentOnAQuietStream(t *testing.T) {
	old := eventKeepAliveInterval
	eventKeepAliveInterval = 10 * time.Millisecond
	t.Cleanup(func() { eventKeepAliveInterval = old })
	s := NewServer(nil, nil, NewHub())
	ctx, cancel := context.WithCancel(context.Background())
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		s.handleEvents(rec, httptest.NewRequest(http.MethodGet, "/api/events", http.NoBody).WithContext(ctx))
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(rec.Body.String(), ": keep-alive") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if !strings.Contains(rec.Body.String(), ": keep-alive\n\n") {
		t.Errorf("a quiet stream sent no keep-alive comment: %q", rec.Body.String())
	}
}

func TestHandleEventsEndsWhenTheKeepAliveCannotBeWritten(t *testing.T) {
	old := eventKeepAliveInterval
	eventKeepAliveInterval = 5 * time.Millisecond
	t.Cleanup(func() { eventKeepAliveInterval = old })
	sink := newSink(2) // the preamble is write 1, the first keep-alive fails
	s := NewServer(nil, nil, NewHub())
	done := make(chan struct{})
	go func() {
		s.handleEvents(sink, httptest.NewRequest(http.MethodGet, "/api/events", http.NoBody))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream kept running after the keep-alive failed")
	}
}
