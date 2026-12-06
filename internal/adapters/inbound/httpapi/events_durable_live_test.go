package httpapi_test

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestDurableLiveStatusEventsUseTransactionOrder(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "live-order.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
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
	task := domain.Task{ID: "ordering", ProjectPath: t.TempDir(), Instruction: "fixture",
		Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := repo.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(context.Background(), task.ID, domain.StatusCompleted); err != nil {
		t.Fatal(err)
	}
	// Committed notifications may arrive in the reverse order.
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskCompleted, TaskID: task.ID, Status: domain.StatusCompleted})
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskQueued, TaskID: task.ID, Status: domain.StatusQueued})
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskChunk, TaskID: task.ID, Text: "barrier"})
	got := readUntil(t, reader, `"text":"barrier"`)
	if strings.Count(got, "id: 1\n") != 1 || strings.Count(got, "id: 2\n") != 1 ||
		strings.Index(got, "id: 1\n") > strings.Index(got, "id: 2\n") ||
		strings.Count(got, `"type":"task.queued"`) != 1 ||
		strings.Count(got, `"type":"task.completed"`) != 1 {
		t.Fatalf("durable live transitions were unnumbered, duplicated or unordered: %q", got)
	}
}

func TestDurableLiveIgnoresUncommittedStatusNotifications(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "uncommitted.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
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
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskFailed, TaskID: "missing", Status: domain.StatusFailed})
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskChunk, TaskID: "missing", Text: "barrier"})
	got := readUntil(t, reader, `"text":"barrier"`)
	if strings.Contains(got, `"type":"task.failed"`) {
		t.Fatalf("published an uncommitted status: %q", got)
	}
}

// A committed status must not depend on receiving a lossy hub wakeup.
func TestDurableLiveCatchesStatusWithoutWakeup(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "lost-wakeup.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(repo).Handler())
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
	now := time.Now()
	if err := repo.Save(ctx, domain.Task{ID: "unwoken", Instruction: "fixture",
		ProjectPath: t.TempDir(), Status: domain.StatusQueued, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	got := readUntil(t, reader, `"type":"task.queued"`)
	if !strings.Contains(got, "id: 1\n") {
		t.Fatalf("status without wakeup was not numbered: %q", got)
	}
}

type unavailableReplay struct{}

func (unavailableReplay) LatestTaskEventID(context.Context) (int64, error) {
	return 0, errors.New("injected store error")
}
func (unavailableReplay) ReplayTaskEvents(context.Context, int64) (ports.TaskEventReplay, error) {
	return ports.TaskEventReplay{}, errors.New("injected store error")
}

func TestDurableLiveDoesNotFallBackToUnnumberedOnStoreFailure(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	handler := httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(unavailableReplay{}).Handler()
	rec := httptest.NewRecorder()
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", http.NoBody).WithContext(ctx))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable durable store returned %d, want 503", rec.Code)
	}
}
