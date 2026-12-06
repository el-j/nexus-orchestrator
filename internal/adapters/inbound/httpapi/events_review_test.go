package httpapi_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestNoCursorDoesNotPublishStatusWithoutPersistedTransition(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	hub := httpapi.NewHub()
	source := &replaySourceStub{latest: 1}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, hub).WithEventReplaySource(source).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	readUntil(t, reader, `"type":"connected"`)
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskFailed, TaskID: "legacy", Status: domain.StatusFailed})
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskChunk, TaskID: "legacy", Text: "barrier"})
	if got := readUntil(t, reader, `"text":"barrier"`); strings.Contains(got, `"task.failed"`) {
		t.Fatalf("uncommitted live status was published: %q", got)
	}
}

func TestReplayNumbersForeignStatusAliases(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	source := &replaySourceStub{replay: ports.TaskEventReplay{Events: []ports.TaskEvent{
		{ID: 1, Type: ports.EventType("task.in_progress"), TaskID: "foreign", Status: domain.TaskStatus("in_progress")},
	}}}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).WithEventReplaySource(source).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events?since=0", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got := readUntil(t, bufio.NewReader(resp.Body), `"taskId":"foreign"`)
	if !strings.Contains(got, "id: 1\n") || !strings.Contains(got, `"id":1`) {
		t.Fatalf("persisted status has no replay cursor: %q", got)
	}
}

func TestNoCursorDeliversNewTransitionsInJournalOrder(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	hub := httpapi.NewHub()
	source := &replaySourceStub{latest: 1, replay: ports.TaskEventReplay{Events: []ports.TaskEvent{
		{ID: 2, Type: ports.EventTaskFailed, TaskID: "unrelated", Status: domain.StatusFailed},
		{ID: 3, Type: ports.EventTaskCompleted, TaskID: "live", Status: domain.StatusCompleted},
	}}}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, hub).WithEventReplaySource(source).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	readUntil(t, reader, `"type":"connected"`)
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskCompleted, TaskID: "live", Status: domain.StatusCompleted})
	got := readUntil(t, reader, `"taskId":"live"`)
	if !strings.Contains(got, "id: 2\n") || !strings.Contains(got, "id: 3\n") ||
		strings.Index(got, "id: 2\n") > strings.Index(got, "id: 3\n") {
		t.Fatalf("unexpected no-cursor live event order: %q", got)
	}
}

type boundaryReplaySource struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (s *boundaryReplaySource) LatestTaskEventID(context.Context) (int64, error) { return 3, nil }

func (s *boundaryReplaySource) ReplayTaskEvents(ctx context.Context, since int64) (ports.TaskEventReplay, error) {
	first := false
	s.once.Do(func() { first = true })
	maxID := int64(3)
	if first {
		maxID = 2
		close(s.entered)
		select {
		case <-s.release:
		case <-ctx.Done():
			return ports.TaskEventReplay{}, ctx.Err()
		}
	}
	events := make([]ports.TaskEvent, 0)
	for id := since + 1; id <= maxID; id++ {
		events = append(events, ports.TaskEvent{ID: id, Type: ports.EventTaskCompleted,
			TaskID: "boundary", Status: domain.StatusCompleted})
	}
	return ports.TaskEventReplay{Events: events, OldestID: 1, LatestID: maxID}, nil
}

func TestReplayLiveBoundaryOrdersAndDeduplicates(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	hub := httpapi.NewHub()
	source := &boundaryReplaySource{entered: make(chan struct{}), release: make(chan struct{})}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, hub).WithEventReplaySource(source).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	type response struct {
		resp *http.Response
		err  error
	}
	responses := make(chan response, 1)
	go func() {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events?since=0", http.NoBody)
		if err != nil {
			responses <- response{err: err}
			return
		}
		resp, err := http.DefaultClient.Do(req) //nolint:bodyclose // the receiving test closes the body
		responses <- response{resp: resp, err: err}
	}()
	select {
	case <-source.entered:
	case <-ctx.Done():
		t.Fatal("replay did not start")
	}
	for _, id := range []int64{2, 3} {
		hub.Broadcast(ports.TaskEvent{ID: id, Type: ports.EventTaskCompleted, TaskID: "boundary", Status: domain.StatusCompleted})
	}
	close(source.release)
	result := <-responses
	if result.err != nil {
		t.Fatal(result.err)
	}
	body := result.resp.Body
	defer body.Close()
	got := readUntil(t, bufio.NewReader(body), `"id":3`)
	if strings.Count(got, "id: 1\n") != 1 || strings.Count(got, "id: 2\n") != 1 ||
		strings.Count(got, "id: 3\n") != 1 ||
		strings.Index(got, "id: 1\n") > strings.Index(got, "id: 2\n") ||
		strings.Index(got, "id: 2\n") > strings.Index(got, "id: 3\n") {
		t.Fatalf("replay/live boundary lost, duplicated or reordered events: %q", got)
	}
}
