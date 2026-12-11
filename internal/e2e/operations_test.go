//go:build e2e

package e2e_test

import (
	"net/http"
	"testing"

	"nexus-orchestrator/internal/core/domain"
)

// guarantee: OB4
// A real daemon reports its own operations over REST and answers every request with a correlation ID.
func TestRealDaemonReportsOperationsAndEchoesRequestIDs(t *testing.T) {
	d := startDaemon(t, nil, daemonOpts{})
	d.waitHealthy()
	project := t.TempDir()
	d.do(http.MethodPost, "/api/tasks/draft", map[string]any{"projectPath": project, "instruction": "ops"}, nil)

	var got domain.Operations
	if code := d.do(http.MethodGet, "/api/ops?projectPath="+project, nil, &got); code != http.StatusOK {
		t.Fatalf("HTTP %d", code)
	}
	if got.Backlog["DRAFT"] < 1 || got.Cost.WindowHours != 24 || got.Ingestion == nil {
		t.Errorf("report = %+v", got)
	}
	var store *domain.ServiceReadiness
	for i := range got.Services {
		if got.Services[i].Name == "store" {
			store = &got.Services[i]
		}
	}
	if store == nil || !store.Ready {
		t.Errorf("the store of a running daemon is ready: %+v", got.Services)
	}

	req, _ := http.NewRequest(http.MethodGet, d.http+"/api/ops", http.NoBody)
	req.Header.Set("X-Request-ID", "e2e-trace-1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("X-Request-ID") != "e2e-trace-1" {
		t.Errorf("echoed ID = %q", resp.Header.Get("X-Request-ID"))
	}
}
