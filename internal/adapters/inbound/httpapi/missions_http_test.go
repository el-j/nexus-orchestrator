package httpapi_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/core/domain"
)

func TestHandleListMissions(t *testing.T) {
	orch := newFailOrch()
	ts := httptest.NewServer(httpapi.NewServer(orch, nil, nil).Handler())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/missions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var got []domain.Mission
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&got) != nil || len(got) != 1 || got[0].TaskID != "m1" {
		t.Fatalf("status %d, missions %+v", resp.StatusCode, got)
	}

	orch.errs["Missions"] = errors.New("disk")
	resp2, err := http.Get(ts.URL + "/api/missions")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", resp2.StatusCode)
	}
}
