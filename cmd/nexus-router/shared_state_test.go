package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// These tests pin docs/router-vs-daemon.md: with NEXUS_ADDR set, the router's read-only commands show the
// daemon's state, but `prompt` and `serve` still route over the router's own providers and share nothing
// with the daemon: no provider configuration, no usage ledger, no cooldowns.

// recorder is a daemon that answers the read-only calls and remembers every path it was asked.
type recorder struct {
	mu    sync.Mutex
	paths []string
}

func (r *recorder) handler(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.paths = append(r.paths, req.Method+" "+req.URL.Path)
	r.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch req.URL.Path {
	case "/api/providers":
		_, _ = io.WriteString(w, `[{"name":"DaemonProvider","active":true,"baseURL":"http://daemon-side"}]`)
	case "/api/routing":
		_, _ = io.WriteString(w, `{"role":"coder","order":[{"position":1,"provider":"DaemonProvider","model":"d-1"}]}`)
	default:
		http.NotFound(w, req)
	}
}

func (r *recorder) seen() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.paths...)
}

// localOllama is a provider only the router can see: it is reached through NEXUS_OLLAMA_URL.
func localOllama(t *testing.T) (url string, chats func() int) {
	t.Helper()
	var mu sync.Mutex
	n := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"models":[{"name":"router-local"}]}`)
	})
	mux.HandleFunc("/api/show", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"model_info":{"llama.context_length":8192}}`)
	})
	answer := func(w http.ResponseWriter, body map[string]any) {
		mu.Lock()
		n++
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(body)
	}
	mux.HandleFunc("/api/generate", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"response": "from the router's own provider", "done": true})
	})
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"message": map[string]string{"content": "from the router's own provider"}, "done": true})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, func() int { mu.Lock(); defer mu.Unlock(); return n }
}

func runRouter(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb)
	return out.String() + errb.String(), code
}

// guarantee: GW1
func TestRouter_WithADaemonAddressItsReadOnlyCommandsShowTheDaemonsState(t *testing.T) {
	d := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(d.handler))
	defer srv.Close()
	ollama, _ := localOllama(t)
	t.Setenv("NEXUS_ADDR", srv.URL)
	t.Setenv("NEXUS_OLLAMA_URL", ollama)

	// With a daemon address `routing` is the daemon's command and needs --project, which the standalone one defaults to ".".
	for _, args := range [][]string{{"status"}, {"providers"}, {"routing", "--project", "/p"}} {
		out, code := runRouter(t, args...)
		if code != 0 || !strings.Contains(out, "DaemonProvider") || strings.Contains(out, "router-local") {
			t.Errorf("%v: code %d, output must be the daemon's view only:\n%s", args, code, out)
		}
	}
}

// guarantee: GW2
func TestRouter_WithADaemonAddressPromptStillUsesTheRoutersOwnProvidersAndTellsTheDaemonNothing(t *testing.T) {
	d := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(d.handler))
	defer srv.Close()
	ollama, chats := localOllama(t)
	t.Setenv("NEXUS_ADDR", srv.URL)
	t.Setenv("NEXUS_OLLAMA_URL", ollama)
	t.Chdir(t.TempDir())

	out, code := runRouter(t, "prompt", "say something")
	if code != 0 || !strings.Contains(out, "from the router's own provider") {
		t.Fatalf("prompt: code %d\n%s", code, out)
	}
	if chats() == 0 {
		t.Error("the prompt must reach the router's own provider")
	}
	if seen := d.seen(); len(seen) != 0 {
		t.Errorf("the daemon was contacted (%v): configuration, usage and cooldowns are not shared", seen)
	}
}

// guarantee: GW3
func TestRouter_WithoutADaemonAddressItDescribesItsOwnProviders(t *testing.T) {
	ollama, _ := localOllama(t)
	t.Setenv("NEXUS_ADDR", "")
	t.Setenv("NEXUS_OLLAMA_URL", ollama)
	out, code := runRouter(t, "providers")
	if code != 0 || !strings.Contains(out, "router-local") || strings.Contains(out, "DaemonProvider") {
		t.Errorf("code %d\n%s", code, out)
	}
}
