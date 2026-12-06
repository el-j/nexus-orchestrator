package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig([]string{"--model", "hf:example/model:q4_k_m"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.model != "hf:example/model:q4_k_m" || cfg.addr != "127.0.0.1:63989" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	for _, args := range [][]string{
		{},
		{"--model", " "},
		{"--model", "model.gguf", "--addr", "0.0.0.0:63989"},
		{"--model", "model.gguf", "--addr", "example.com:63989"},
		{"--model", "model.gguf", "unexpected"},
	} {
		if _, err := parseConfig(args); err == nil {
			t.Errorf("parseConfig(%q) unexpectedly succeeded", args)
		}
	}
}

func TestLoopbackGuard(t *testing.T) {
	h := loopbackGuard(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	cases := []struct {
		host, origin string
		status       int
	}{
		{"127.0.0.1:63989", "", http.StatusNoContent},
		{"localhost:63989", "http://localhost:63989", http.StatusNoContent},
		{"[::1]:63989", "http://[::1]:63989", http.StatusNoContent},
		{"evil.example:63989", "", http.StatusForbidden},
		{"127.0.0.1:63989", "https://evil.example", http.StatusForbidden},
		{"127.0.0.1:63989", "http://127.0.0.1:1234", http.StatusForbidden},
		{"127.0.0.1:63989", "null", http.StatusForbidden},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/v1/models", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Errorf("host %q origin %q: got %d, want %d", tc.host, tc.origin, rec.Code, tc.status)
		}
	}
}

func TestRunRejectsOccupiedPortBeforeLoading(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	called := false
	err = run(context.Background(), config{addr: l.Addr().String(), model: "model.gguf"},
		func(...string) (http.Handler, io.Closer, error) {
			called = true
			return nil, nil, errors.New("unexpected load")
		})
	if err == nil || called {
		t.Fatalf("run error = %v, loaded = %v", err, called)
	}
}

func TestRunReportsModelLoadFailure(t *testing.T) {
	want := errors.New("model unavailable")
	err := run(context.Background(), config{addr: "127.0.0.1:0", model: "bad.gguf"},
		func(flags ...string) (http.Handler, io.Closer, error) {
			if !strings.Contains(strings.Join(flags, " "), "bad.gguf") {
				t.Errorf("model missing from flags: %q", flags)
			}
			return nil, nil, want
		})
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

type modelCloser struct{ closed bool }

func (c *modelCloser) Close() error {
	c.closed = true
	return nil
}

type signalCloser chan struct{}

func (c signalCloser) Close() error {
	close(c)
	return nil
}

func TestRunShutsDownAndClosesModel(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	closer := &modelCloser{}
	served := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, config{addr: addr, model: "model.gguf"}, func(flags ...string) (http.Handler, io.Closer, error) {
			if strings.Join(flags, " ") != "-model model.gguf -served-model-name nexus-local" {
				t.Errorf("unexpected model flags: %q", flags)
			}
			return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { close(served) }), closer, nil
		})
	}()
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err := client.Get("http://" + addr + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("model did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	<-served
	cancel()
	err = <-done
	if err != nil || !closer.closed {
		t.Fatalf("run error = %v, model closed = %v", err, closer.closed)
	}
}

func TestRunReportsLoadingAndStopsDuringLoad(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	released := false
	t.Cleanup(func() {
		if !released {
			close(release)
		}
	})
	closed := make(signalCloser)
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, config{addr: addr, model: "model.gguf"}, func(...string) (http.Handler, io.Closer, error) {
			close(started)
			<-release
			return http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), closed, nil
		})
	}()
	<-started
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get("http://" + addr + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("loading status = %d, want 503", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown while loading: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shutdown blocked by model loading")
	}
	close(release)
	released = true
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("model loaded after shutdown was not closed")
	}
}

func TestExecuteExitCodes(t *testing.T) {
	var stderr strings.Builder
	create := func(...string) (http.Handler, io.Closer, error) { return nil, nil, errors.New("load failed") }
	if code := execute(context.Background(), []string{"--bogus"}, &stderr, create); code != 2 {
		t.Fatalf("bad flags exit code = %d, want 2", code)
	}
	if code := execute(context.Background(), []string{"--model", "m.gguf", "--addr", "127.0.0.1:0"}, &stderr, create); code != 1 {
		t.Fatalf("load failure exit code = %d, want 1 (stderr %q)", code, stderr.String())
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ok := func(...string) (http.Handler, io.Closer, error) {
		return http.NotFoundHandler(), io.NopCloser(strings.NewReader("")), nil
	}
	if code := execute(ctx, []string{"--model", "m.gguf", "--addr", "127.0.0.1:0"}, &stderr, ok); code != 0 {
		t.Fatalf("cancelled run exit code = %d, want 0 (stderr %q)", code, stderr.String())
	}
}

func TestRunMainRejectsMissingModel(t *testing.T) {
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"nexus-model"}
	if code := runMain(); code != 2 {
		t.Fatalf("runMain exit code = %d, want 2", code)
	}
}
