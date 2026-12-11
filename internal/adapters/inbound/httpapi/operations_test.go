package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

func TestOperations_ReportsTheDaemonOverREST(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "")
	orch := &mockOrchestrator{
		getQueueResult:     []domain.Task{{ID: "a", Status: domain.StatusQueued}, {ID: "b", Status: domain.StatusFailed, Logs: "no luck"}},
		getProvidersResult: []ports.ProviderInfo{{Name: "p", Active: true}},
	}
	ts := httptest.NewServer(httpapi.NewServer(orch, nil, nil).Handler())
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL + "/api/ops")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got domain.Operations
	_ = json.NewDecoder(resp.Body).Decode(&got)
	if resp.StatusCode != http.StatusOK || !got.Ready || got.Backlog["QUEUED"] != 1 || got.Errors.Failed != 1 || got.Errors.Recent[0].Reason != "no luck" || got.Routing.Active != 1 {
		t.Errorf("HTTP %d, %+v", resp.StatusCode, got)
	}
}

func TestOperations_ANotReadyDaemonStillAnswers200(t *testing.T) {
	orch := &mockOrchestrator{getQueueErr: errors.New("db locked")}
	ts := httptest.NewServer(httpapi.NewServer(orch, nil, nil).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Get(ts.URL + "/api/ops")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got domain.Operations
	_ = json.NewDecoder(resp.Body).Decode(&got)
	if resp.StatusCode != http.StatusOK || got.Ready {
		t.Errorf("HTTP %d ready=%v", resp.StatusCode, got.Ready)
	}
}

type brokenOps struct{}

func (brokenOps) GetOperations(context.Context, string) (domain.Operations, error) {
	return domain.Operations{}, errors.New("secret detail")
}

func TestOperations_ReporterFailureIsA500WithoutTheCause(t *testing.T) {
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).WithOperations(brokenOps{}).Handler())
	t.Cleanup(ts.Close)
	resp, err := http.Get(ts.URL + "/api/ops")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body bytes.Buffer
	_, _ = body.ReadFrom(resp.Body)
	if resp.StatusCode != http.StatusInternalServerError || strings.Contains(body.String(), "secret detail") {
		t.Errorf("HTTP %d %s", resp.StatusCode, body.String())
	}
}

// guarantee: OB2
func TestRequestID_EveryResponseCarriesOneAndAGoodClientIDIsKept(t *testing.T) {
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler())
	t.Cleanup(ts.Close)
	get := func(id string) string {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/health", http.NoBody)
		if id != "" {
			req.Header.Set(httpapi.RequestIDHeader, id)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.Header.Get(httpapi.RequestIDHeader)
	}
	if got := get("billing-42.a_b"); got != "billing-42.a_b" {
		t.Errorf("a well-formed ID is kept: %q", got)
	}
	generated := get("")
	if len(generated) != 16 || generated == get("") {
		t.Errorf("a missing ID is generated and differs per request: %q", generated)
	}
	for _, bad := range []string{"has space", "new\\nline", strings.Repeat("a", 65), "semi;colon"} {
		if got := get(bad); got == bad || len(got) != 16 {
			t.Errorf("a malformed ID %q must be replaced, got %q", bad, got)
		}
	}
}

// guarantee: OB3
func TestAccessLog_NeverWritesQueryStringsHeadersOrBodies(t *testing.T) {
	t.Setenv("NEXUS_API_TOKEN", "tok-secret-123456")
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	ts := httptest.NewServer(httpapi.NewServer(&mockOrchestrator{}, nil, nil).Handler())
	t.Cleanup(ts.Close)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/tasks/draft?apiKey=sk-leak-QUERY999&q=private+prompt+text", strings.NewReader(`{"instruction":"BODYSECRET"}`))
	req.Header.Set("Authorization", "Bearer wrong-HEADERSECRET")
	req.Header.Set(httpapi.RequestIDHeader, "trace-7")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	logged := buf.String()
	if !strings.Contains(logged, "id=trace-7") || !strings.Contains(logged, "401") {
		t.Fatalf("the failure must be logged with its request ID: %q", logged)
	}
	for _, leak := range []string{"sk-leak", "private+prompt", "private prompt", "HEADERSECRET", "BODYSECRET", "tok-secret"} {
		if strings.Contains(logged, leak) {
			t.Errorf("the log contains %q: %s", leak, logged)
		}
	}
}
