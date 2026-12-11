package httpapi_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/core/ports"
)

func TestDurableLiveIgnoresUncommittedForeignStatus(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	repo, err := repo_sqlite.New(filepath.Join(t.TempDir(), "foreign-uncommitted.db"))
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
	hub.Broadcast(ports.TaskEvent{Type: ports.EventType("task.status"), TaskID: "missing", Status: "foreign"})
	hub.Broadcast(ports.TaskEvent{Type: ports.EventTaskChunk, TaskID: "missing", Text: "barrier"})
	got := readUntil(t, reader, `"text":"barrier"`)
	if strings.Contains(got, `"type":"task.status"`) {
		t.Fatalf("published an uncommitted foreign status: %q", got)
	}
}
