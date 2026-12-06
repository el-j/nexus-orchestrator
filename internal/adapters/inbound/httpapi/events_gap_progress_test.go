package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/ports"
)

type prunedTailReplay struct{ calls chan int64 }

func (s *prunedTailReplay) LatestTaskEventID(context.Context) (int64, error) {
	return 1, nil
}

func (s *prunedTailReplay) ReplayTaskEvents(_ context.Context, since int64) (ports.TaskEventReplay, error) {
	s.calls <- since
	return ports.TaskEventReplay{Gap: since < 2, OldestID: 1, LatestID: 2}, nil
}

func TestGapWithPrunedTailAdvancesLiveCursor(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	source := &prunedTailReplay{calls: make(chan int64, 4)}
	server := httptest.NewServer(httpapi.NewServer(newFailOrch(), nil, httpapi.NewHub()).
		WithEventReplaySource(source).Handler())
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
	if first := <-source.calls; first != 1 {
		t.Fatalf("initial cursor = %d, want 1", first)
	}
	select {
	case next := <-source.calls:
		if next != 2 {
			t.Fatalf("cursor after reported gap = %d, want 2", next)
		}
	case <-ctx.Done():
		t.Fatal("live polling did not advance")
	}
}
