package llm_lmstudio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestNativeDiscoveryUsesLoadedLLMInstance(t *testing.T) {
	var unexpected atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/models" {
			unexpected.Store(true)
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"models":[
			{"type":"embedding","key":"embedding","loaded_instances":[{"id":"embedding","config":{"context_length":128}}]},
			{"type":"llm","key":"available","loaded_instances":[]},
			{"type":"llm","key":"loaded","loaded_instances":[{"id":"loaded-instance","config":{"context_length":8192}}]}
		]}`)
	}))
	defer srv.Close()
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if got := a.ActiveModel(); got != "loaded-instance" {
		t.Errorf("active model = %q, want loaded-instance", got)
	}
	if got := a.ContextLimit(context.Background()); got != 8192 {
		t.Errorf("context limit = %d, want 8192", got)
	}
	if unexpected.Load() {
		t.Error("discovery called an unexpected endpoint")
	}
}

func TestNativeDiscoveryClearsUnloadedModelAndAutoselectsLLM(t *testing.T) {
	fast(t)
	var loaded atomic.Bool
	loaded.Store(true)
	var selected string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/models":
			instances := `[]`
			if loaded.Load() {
				instances = `[{"id":"instance","config":{"context_length":4096}}]`
			}
			fmt.Fprintf(w, `{"models":[{"type":"embedding","key":"embedding","loaded_instances":[]},{"type":"llm","key":"available","loaded_instances":%s}]}`, instances)
		case "/v1/chat/completions":
			var body struct {
				Model string `json:"model"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			selected = body.Model
			fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if got := a.ActiveModel(); got != "instance" {
		t.Fatalf("initial active model = %q", got)
	}
	loaded.Store(false)
	a.infoMu.Lock()
	a.infoAt = a.infoAt.Add(-infoTTL)
	a.infoTried = a.infoTried.Add(-infoRetry)
	a.infoMu.Unlock()
	if got := a.ActiveModel(); got != "" {
		t.Errorf("unloaded active model = %q, want unknown", got)
	}
	if got := a.ContextLimit(context.Background()); got != 0 {
		t.Errorf("unloaded context limit = %d, want unknown", got)
	}
	if _, err := a.GenerateCode(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	if selected != "available" {
		t.Errorf("generation model = %q, want available LLM", selected)
	}
}

func TestNativeDiscoverySupportsLegacyModelList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/models":
			http.NotFound(w, r)
		case "/api/v0/models":
			fmt.Fprint(w, `{"data":[{"id":"first","type":"llm","state":"not-loaded"},{"id":"legacy-loaded","type":"llm","state":"loaded","max_context_length":32768}]}`)
		default:
			http.NotFound(w, r)
		}

	}))
	defer srv.Close()
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if got := a.ActiveModel(); got != "legacy-loaded" {
		t.Errorf("active model = %q, want legacy-loaded", got)
	}
	if got := a.ContextLimit(context.Background()); got != 0 {
		t.Errorf("legacy max context is not the loaded context: %d", got)
	}
}
