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
		req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/v1/models", http.NoBody)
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

func TestHostOnly(t *testing.T) {
	for in, want := range map[string]string{"127.0.0.1:80": "127.0.0.1", "[::1]:80": "::1", "[::1]": "::1", "localhost": "localhost"} {
		if got := hostOnly(in); got != want {
			t.Errorf("hostOnly(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRequireLoopback(t *testing.T) {
	if err := requireLoopback(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1}); err != nil {
		t.Errorf("loopback refused: %v", err)
	}
	if err := requireLoopback(&net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}); err == nil {
		t.Error("a public address was accepted")
	}
	if err := requireLoopback(&net.UnixAddr{Name: "/tmp/x", Net: "unix"}); err == nil {
		t.Error("a non-TCP address was accepted")
	}
}

func TestServeOutcome(t *testing.T) {
	if err := serveOutcome(http.ErrServerClosed); err != nil {
		t.Errorf("a deliberate shutdown is an error: %v", err)
	}
	if err := serveOutcome(errors.New("boom")); err == nil {
		t.Error("a serve failure was hidden")
	}
}

type failingCloser struct{}

func (failingCloser) Close() error { return errors.New("close failed") }

func TestCloseModelLogsFailuresAndIgnoresNil(t *testing.T) {
	closeModel(nil, "x")
	closeModel(failingCloser{}, "x")
	closer := &modelCloser{}
	closeModel(closer, "x")
	if !closer.closed {
		t.Error("model not closed")
	}
}

func TestShutdownServerForcesAStuckServerClosed(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	started := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(started)
		<-release
	})}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	go func() {
		resp, err := http.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-started
	err = shutdownServer(srv, done, time.Millisecond)
	close(release)
	if err == nil || !strings.Contains(err.Error(), "shutdown") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunReportsAServerThatStopsOnItsOwn(t *testing.T) {
	for name, factory := range map[string]func(chan struct{}) handlerFactory{
		"during loading": func(release chan struct{}) handlerFactory {
			return func(...string) (http.Handler, io.Closer, error) { <-release; return nil, nil, errors.New("late") }
		},
		"after loading": func(chan struct{}) handlerFactory {
			return func(...string) (http.Handler, io.Closer, error) { return http.NotFoundHandler(), &modelCloser{}, nil }
		},
	} {
		t.Run(name, func(t *testing.T) {
			listeners := make(chan net.Listener, 1)
			old := listen
			listen = func(ctx context.Context, addr string) (net.Listener, error) {
				l, err := old(ctx, addr)
				listeners <- l
				return l, err
			}
			defer func() { listen = old }()
			release := make(chan struct{})
			defer close(release)
			result := make(chan error, 1)
			go func() { result <- run(context.Background(), config{addr: "127.0.0.1:0", model: "m"}, factory(release)) }()
			l := <-listeners
			time.Sleep(50 * time.Millisecond) // let the model load in the "after loading" case
			_ = l.Close()
			select {
			case err := <-result:
				if err == nil || !strings.Contains(err.Error(), "serve") {
					t.Fatalf("err = %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("run did not return after the server failed")
			}
		})
	}
}

func TestRunReportsAModelThatCannotBeClosed(t *testing.T) {
	old := listen
	listeners := make(chan net.Listener, 1)
	listen = func(ctx context.Context, addr string) (net.Listener, error) {
		l, err := old(ctx, addr)
		listeners <- l
		return l, err
	}
	defer func() { listen = old }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- run(ctx, config{addr: "127.0.0.1:0", model: "m"}, func(...string) (http.Handler, io.Closer, error) {
			return http.NotFoundHandler(), failingCloser{}, nil
		})
	}()
	<-listeners
	time.Sleep(50 * time.Millisecond)
	cancel()
	if err := <-result; err == nil || !strings.Contains(err.Error(), "close model") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunClosesAModelThatLoadsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	release := make(chan struct{})
	closed := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- run(ctx, config{addr: "127.0.0.1:0", model: "m"}, func(...string) (http.Handler, io.Closer, error) {
			close(started)
			<-release
			return nil, signalCloser(closed), nil
		})
	}()
	<-started
	cancel()
	<-result
	close(release)
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("a model that finished loading after cancellation was leaked")
	}
}

// publicListener reports a non-loopback address.
type publicListener struct{ net.Listener }

func (publicListener) Addr() net.Addr { return &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1} }

func TestRunRefusesAListenerThatIsNotLoopback(t *testing.T) {
	old := listen
	listen = func(ctx context.Context, addr string) (net.Listener, error) {
		l, err := old(ctx, addr)
		return publicListener{l}, err
	}
	defer func() { listen = old }()
	err := run(context.Background(), config{addr: "127.0.0.1:0", model: "m"}, nil)
	if err == nil || !strings.Contains(err.Error(), "not loopback") {
		t.Fatalf("err = %v", err)
	}
}
