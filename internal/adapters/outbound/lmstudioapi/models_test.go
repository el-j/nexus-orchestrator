package lmstudioapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/lmstudioapi"
)

// serve answers the two native endpoints with the given bodies; an empty body means 404.
func serve(t *testing.T, v1, v0 string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]string{"/api/v1/models": v1, "/api/v0/models": v0}[r.URL.Path]
		if body == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func list(t *testing.T, srv *httptest.Server) ([]lmstudioapi.Model, error) {
	t.Helper()
	return lmstudioapi.ListModels(context.Background(), srv.Client(), srv.URL)
}

func TestListModelsReadsTheNativeV1List(t *testing.T) {
	srv := serve(t, `{"models":[
		{"type":"llm","key":"coder","loaded_instances":[{"id":"coder:1","config":{"context_length":8192}},{"id":""}]},
		{"type":"embedding","key":"embed"},
		{"type":"llm","key":""},
		{"type":"llm","key":"idle"}]}`, "")
	models, err := list(t, srv)
	if err != nil || len(models) != 2 {
		t.Fatalf("models = %+v, %v", models, err)
	}
	if got := models[0]; got.ID != "coder" || len(got.Instances) != 1 || got.Instances[0].ContextLength != 8192 {
		t.Errorf("coder = %+v", got)
	}
	if models[1].ID != "idle" || len(models[1].Instances) != 0 {
		t.Errorf("idle = %+v", models[1])
	}
}

func TestListModelsFallsBackToTheLegacyList(t *testing.T) {
	for name, v1 := range map[string]string{"v1 missing": "", "v1 without models": `{}`, "v1 malformed": `{`} {
		t.Run(name, func(t *testing.T) {
			srv := serve(t, v1, `{"data":[
				{"id":"a","type":"llm","state":"loaded"},
				{"id":"b","type":"vlm","state":"not-loaded"},
				{"id":"c","type":"embeddings"},
				{"id":"","type":"llm"}]}`)
			models, err := list(t, srv)
			if err != nil || len(models) != 2 {
				t.Fatalf("models = %+v, %v", models, err)
			}
			if len(models[0].Instances) != 1 || models[0].Instances[0].ID != "a" || len(models[1].Instances) != 0 {
				t.Errorf("instances = %+v", models)
			}
		})
	}
}

func TestListModelsReportsBothFailures(t *testing.T) {
	for name, tc := range map[string][2]string{
		"both missing":       {"", ""},
		"v0 without data":    {"", `{}`},
		"both without lists": {`{}`, `{}`},
		"v0 malformed":       {"", `[`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := list(t, serve(t, tc[0], tc[1]))
			if err == nil || !strings.Contains(err.Error(), "native model lists unavailable") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestListModelsStopsWhenTheContextEnds(t *testing.T) {
	srv := serve(t, "", `{"data":[]}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := lmstudioapi.ListModels(ctx, srv.Client(), srv.URL); err == nil {
		t.Fatal("a cancelled context returned models")
	}
}

func TestListModelsRejectsUnusableAddresses(t *testing.T) {
	if _, err := lmstudioapi.ListModels(context.Background(), http.DefaultClient, "http://bad host"); err == nil {
		t.Error("an invalid URL was accepted")
	}
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	if _, err := lmstudioapi.ListModels(context.Background(), http.DefaultClient, url); err == nil {
		t.Error("an unreachable server returned models")
	}
}
