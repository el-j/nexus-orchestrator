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

func TestClient_GetCapabilities(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/capabilities" {
			http.Error(w, "wrong route", http.StatusInternalServerError)
			return
		}
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(domain.Capabilities{APIVersion: "1.2.3", Auth: domain.AuthInfo{Active: "bearer"}})
	}))
	defer srv.Close()
	c := httpapi_client.NewClient(srv.URL)

	got, err := c.GetCapabilities(context.Background(), "")
	if err != nil || got.APIVersion != "1.2.3" || got.Auth.Active != "bearer" || gotQuery != "" {
		t.Fatalf("got %+v, %v, query %q", got, err, gotQuery)
	}
	if _, err := c.GetCapabilities(context.Background(), "1.0.0"); err != nil || gotQuery != "clientContract=1.0.0" {
		t.Fatalf("the client version travels as a query parameter: %v, %q", err, gotQuery)
	}
}

func TestClient_GetCapabilities_Failure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer srv.Close()
	if _, err := httpapi_client.NewClient(srv.URL).GetCapabilities(context.Background(), ""); err == nil {
		t.Error("a failing daemon must be reported")
	}
}
