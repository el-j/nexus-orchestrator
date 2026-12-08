package httpapi_client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/httpapi_client"
	"nexus-orchestrator/internal/core/domain"
)

func TestClient_GetOperations(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ops" {
			http.Error(w, "wrong route", http.StatusInternalServerError)
			return
		}
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(domain.Operations{Ready: true})
	}))
	defer srv.Close()
	c := httpapi_client.NewClient(srv.URL)
	if got, err := c.GetOperations(context.Background(), ""); err != nil || !got.Ready || gotQuery != "" {
		t.Fatalf("%+v %v %q", got, err, gotQuery)
	}
	if _, err := c.GetOperations(context.Background(), "/p x"); err != nil || gotQuery != "projectPath=%2Fp+x" {
		t.Fatalf("%v %q", err, gotQuery)
	}
}

func TestClient_GetOperations_Failure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer srv.Close()
	if _, err := httpapi_client.NewClient(srv.URL).GetOperations(context.Background(), ""); err == nil {
		t.Error("a failing daemon must be reported")
	}
}
