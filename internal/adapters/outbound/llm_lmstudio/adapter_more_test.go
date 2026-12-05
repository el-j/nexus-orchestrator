package llm_lmstudio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

type lmState struct {
	model   atomic.Value // string
	ctx     atomic.Int32
	native  atomic.Bool // whether native discovery works
	infoHit atomic.Int32
}

func lmServer(t *testing.T) (*httptest.Server, *lmState) {
	t.Helper()
	st := &lmState{}
	st.model.Store("model-a")
	st.ctx.Store(4096)
	st.native.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/models":
			st.infoHit.Add(1)
			if !st.native.Load() {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{{
				"type": "llm", "key": st.model.Load(), "loaded_instances": []map[string]any{{
					"id": st.model.Load(), "config": map[string]any{"context_length": st.ctx.Load()},
				}},
			}}})
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "fallback-model"}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, st
}

func fast(t *testing.T) {
	t.Helper()
	oldTTL, oldRetry := infoTTL, infoRetry
	infoTTL, infoRetry = 15*time.Millisecond, 15*time.Millisecond
	t.Cleanup(func() { infoTTL, infoRetry = oldTTL, oldRetry })
}

// Users load a different model in LM Studio while the daemon keeps running; the
// adapter must notice instead of pinning the first model forever.
func TestModelInfo_FollowsModelSwapsInsteadOfPinningTheFirstOne(t *testing.T) {
	fast(t)
	srv, st := lmServer(t)
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if a.ActiveModel() != "model-a" || a.ContextLimit(context.Background()) != 4096 {
		t.Fatalf("initial: %q %d", a.ActiveModel(), a.ContextLimit(context.Background()))
	}
	st.model.Store("model-b")
	st.ctx.Store(32768)
	time.Sleep(30 * time.Millisecond)
	if a.ActiveModel() != "model-b" || a.ContextLimit(context.Background()) != 32768 {
		t.Errorf("after a swap: %q %d", a.ActiveModel(), a.ContextLimit(context.Background()))
	}
}

func TestModelInfo_RecoversWhenLMStudioWasDownAtFirstCall(t *testing.T) {
	fast(t)
	var up atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			http.Error(w, "loading", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{{
			"type": "llm", "key": "late-model", "loaded_instances": []map[string]any{{
				"id": "late-model", "config": map[string]any{"context_length": 2048},
			}},
		}}})
	}))
	defer srv.Close()
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if a.ActiveModel() != "" || a.activeModelOrDefault(context.Background()) != "local-model" || a.ContextLimit(context.Background()) != 0 {
		t.Fatal("down: unknown model, safe defaults")
	}
	up.Store(true)
	time.Sleep(30 * time.Millisecond)
	if a.ActiveModel() != "late-model" || a.ContextLimit(context.Background()) != 2048 {
		t.Errorf("must recover once LM Studio is up: %q %d", a.ActiveModel(), a.ContextLimit(context.Background()))
	}
}

func TestModelInfo_FallsBackToAvailableModelsWithoutClaimingTheyAreLoaded(t *testing.T) {
	fast(t)
	srv, st := lmServer(t)
	st.native.Store(false)
	a := NewLMStudioAdapter(srv.URL + "/v1")
	if a.ActiveModel() != "" || a.activeModelOrDefault(context.Background()) != "fallback-model" {
		t.Errorf("fallback should select an available model without calling it active")
	}
	// Server goes away: the last known model is kept.
	srv.Close()
	time.Sleep(30 * time.Millisecond)
	if a.ActiveModel() != "" || a.activeModelOrDefault(context.Background()) != "fallback-model" {
		t.Error("last known available model lost")
	}
}

func TestAccessorsAndErrorPaths(t *testing.T) {
	a := NewLMStudioAdapter("http://example.invalid/v1")
	if a.ProviderName() != "LM Studio" || a.BaseURL() != "http://example.invalid/v1" {
		t.Error("accessors")
	}
	srv, _ := lmServer(t)

	for name, h := range map[string]http.HandlerFunc{
		"500":     func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "x", 500) },
		"garbage": func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "not json") },
		"no choices": func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"choices":[]}`)
		},
	} {
		bad := httptest.NewServer(h)
		b := NewLMStudioAdapter(bad.URL + "/v1")
		if _, err := b.GenerateCode(context.Background(), "p"); err == nil {
			t.Errorf("%s: GenerateCode must fail", name)
		}
		if _, err := b.Chat(context.Background(), []domain.Message{{Role: domain.RoleUser, Content: "x"}}); err == nil {
			t.Errorf("%s: Chat must fail", name)
		}
		if name != "no choices" {
			if _, err := b.GetAvailableModels(context.Background()); err == nil {
				t.Errorf("%s: GetAvailableModels must fail", name)
			}
		}
		bad.Close()
	}
	dead := NewLMStudioAdapter("http://127.0.0.1:1/v1")
	if _, err := dead.GenerateCode(context.Background(), "p"); err == nil {
		t.Error("transport generate")
	}
	if _, err := dead.Chat(context.Background(), nil); err == nil {
		t.Error("transport chat")
	}
	if _, err := dead.GetAvailableModels(context.Background()); err == nil {
		t.Error("transport models")
	}
	if dead.Ping(context.Background()) {
		t.Error("transport ping")
	}
	if !NewLMStudioAdapter(srv.URL + "/v1").Ping(context.Background()) {
		t.Error("ping against a live server")
	}
}
