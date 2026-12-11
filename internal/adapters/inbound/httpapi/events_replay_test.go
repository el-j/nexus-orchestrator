package httpapi_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type replaySourceStub struct {
	replay ports.TaskEventReplay
	cursor atomic.Int64
	latest int64
}

func (s *replaySourceStub) ReplayTaskEvents(_ context.Context, since int64) (ports.TaskEventReplay, error) {
	s.cursor.Store(since)
	replay := s.replay
	replay.Events = make([]ports.TaskEvent, 0)
	for _, event := range s.replay.Events {
		if event.ID > since {
			replay.Events = append(replay.Events, event)
		}
	}
	return replay, nil
}

func (s *replaySourceStub) LatestTaskEventID(context.Context) (int64, error) { return s.latest, nil }

// guarantee: E1
// guarantee: E2
func TestEventsReplayUsesCursorAndPreservesOrderedStatusIDs(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	source := &replaySourceStub{
		latest: 3,
		replay: ports.TaskEventReplay{
			OldestID: 1,
			LatestID: 3,
			Events: []ports.TaskEvent{
				{ID: 1, Type: ports.EventTaskQueued, TaskID: "t1", Status: domain.StatusQueued},
				{ID: 2, Type: ports.EventTaskProcessing, TaskID: "t1", Status: domain.StatusProcessing},
				{ID: 3, Type: ports.EventTaskCompleted, TaskID: "t1", Status: domain.StatusCompleted},
			},
		},
	}
	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(source).Handler()
	server := httptest.NewServer(handler)
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events?since=2", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Last-Event-ID", "1") // Header takes precedence over query.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	got := readUntil(t, reader, `"id":3`)
	if resp.StatusCode != http.StatusOK || source.cursor.Load() != 1 {
		t.Fatalf("status/cursor = %d/%d, want 200/1", resp.StatusCode, source.cursor.Load())
	}
	if !strings.Contains(got, "id: 2\ndata:") || !strings.Contains(got, `"id":2`) ||
		!strings.Contains(got, "id: 3\ndata:") || !strings.Contains(got, `"id":3`) {
		t.Fatalf("replayed status events missing IDs or order: %q", got)
	}
	if strings.Contains(got, "task.chunk") || strings.Contains(got, "task.restart") || strings.Contains(got, "id: 1") {
		t.Fatalf("replay included an old or non-status event: %q", got)
	}
}

func TestEventsReconnectReplaysTerminalStatusFromSQLite(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_EVENTS", "10000")
	t.Setenv("NEXUS_EVENT_REPLAY_MAX_AGE", "24h")
	ctx := context.Background()
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	task := domain.Task{
		ID: "terminal-task", ProjectPath: t.TempDir(), TargetFile: "out.go",
		Instruction: "fixture", Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := repo.Save(ctx, task); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, task.ID, domain.StatusCompleted); err != nil {
		t.Fatal(err)
	}

	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(repo).Handler()
	server := httptest.NewServer(handler)
	defer server.Close()
	streamCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, server.URL+"/api/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Last-Event-ID", "1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got := readUntil(t, bufio.NewReader(resp.Body), `"id":2`)
	if !strings.Contains(got, "id: 2\ndata:") ||
		!strings.Contains(got, `"taskId":"terminal-task"`) ||
		!strings.Contains(got, `"status":"COMPLETED"`) {
		t.Fatalf("reconnected terminal status missing from replay: %q", got)
	}
}

// guarantee: E3
func TestEventsReplayGapAndLatestCursorEndpoint(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	source := &replaySourceStub{
		latest: 5,
		replay: ports.TaskEventReplay{
			OldestID: 4,
			LatestID: 5,
			Gap:      true,
			Events: []ports.TaskEvent{{
				ID: 4, Type: ports.EventTaskFailed, TaskID: "t2", Status: domain.StatusFailed,
			}},
		},
	}
	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(source).Handler()
	server := httptest.NewServer(handler)
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events?since=1", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	stream := readUntil(t, bufio.NewReader(resp.Body), `"id":4`)
	cancel()
	resp.Body.Close()
	if !strings.Contains(stream, "event: replay-gap") ||
		!strings.Contains(stream, `"oldestId":4`) ||
		!strings.Contains(stream, `"latestId":5`) ||
		!strings.Contains(stream, "id: 4") {
		t.Fatalf("replay gap was not explicit before retained events: %q", stream)
	}

	latest := httptest.NewRecorder()
	handler.ServeHTTP(latest, httptest.NewRequest(http.MethodGet, "/api/events/latest", http.NoBody))
	var response struct {
		ID int64 `json:"id"`
	}
	if latest.Code != http.StatusOK || json.Unmarshal(latest.Body.Bytes(), &response) != nil || response.ID != 5 {
		t.Fatalf("latest cursor response = %d %q", latest.Code, latest.Body.String())
	}
}

func TestEventReplayStillRequiresConfiguredAPIToken(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "test-token")
	source := &replaySourceStub{latest: 5}
	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(source).Handler()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events/latest", http.NoBody))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated latest event request status = %d, want 401", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/events/latest", http.NoBody)
	req.Header.Set("Authorization", "Bearer test-token")
	authorized := httptest.NewRecorder()
	handler.ServeHTTP(authorized, req)
	if authorized.Code != http.StatusOK {
		t.Fatalf("authenticated latest event request status = %d", authorized.Code)
	}
	for _, path := range []string{"/api/events?since=1", "/api/events/latest"} {
		req := httptest.NewRequest(http.MethodGet, path, http.NoBody)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without token: got %d", path, rec.Code)
		}
		req = httptest.NewRequest(http.MethodGet, path, http.NoBody)
		req.Header.Set("Authorization", "Bearer test-token")
		req.Header.Set("Origin", "https://evil.example")
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s with foreign origin: got %d", path, rec.Code)
		}
	}
}

func TestEventsRejectInvalidReplayCursor(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	source := &replaySourceStub{}
	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(source).Handler()
	for _, path := range []string{"/api/events?since=-1", "/api/events?since=1&since=2", "/api/events?since=invalid"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, http.NoBody))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s status = %d, want 400", path, rec.Code)
		}
	}
}

// A durable transition must reach a cursor subscriber even if the hub drops
// the corresponding notification and no subsequent event wakes the stream.
func TestCursorStreamCatchesUpWithoutHubNotification(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "catchup.db"))
	if err != nil {
		t.Fatal(err)
	}

	defer repo.Close()
	task := domain.Task{ID: "slow-task", ProjectPath: t.TempDir(), TargetFile: "out.go",
		Instruction: "fixture", Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := repo.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(repo).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/events?since=1", http.NoBody)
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
	if err := repo.UpdateStatus(context.Background(), task.ID, domain.StatusCompleted); err != nil {
		t.Fatal(err)
	}
	got := readUntil(t, reader, `"id":2`)
	if !strings.Contains(got, `"status":"COMPLETED"`) || !strings.Contains(got, "id: 2") {
		t.Fatalf("missed durable terminal transition: %q", got)
	}
}

func TestNoCursorIsLiveOnlyAndChunksHaveNoID(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	task := domain.Task{ID: "live-task", ProjectPath: t.TempDir(), TargetFile: "out.go",
		Instruction: "fixture", Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := repo.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	hub := httpapi.NewHub()
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, hub).WithEventReplaySource(repo).Handler())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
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
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskChunk, TaskID: task.ID, Text: "progress", Seq: 1})
	chunk := readUntil(t, reader, `"text":"progress"`)
	if strings.Contains(chunk, "id:") || strings.Contains(chunk, `"task.queued"`) {
		t.Fatalf("no-cursor stream replayed history or numbered a chunk: %q", chunk)
	}
	if err := repo.UpdateStatus(context.Background(), task.ID, domain.StatusCompleted); err != nil {
		t.Fatal(err)
	}
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskCompleted, TaskID: task.ID, Status: domain.StatusCompleted})
	got := readUntil(t, reader, `"status":"COMPLETED"`)
	if !strings.Contains(got, "id: 2") || !strings.Contains(got, `"id":2`) {
		t.Fatalf("live status did not include its cursor: %q", got)
	}
}
