package httpproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeListen answers net.Listen for a scripted set of busy ports and records what was tried.
type fakeListen struct {
	busy  map[string]bool
	tried []string
}

func (f *fakeListen) listen(_, addr string) (net.Listener, error) {
	if strings.HasPrefix(addr, ":") { // the wildcard check: busy exactly when the specific address is
		if f.busy["127.0.0.1"+addr] {
			return nil, errors.New("address already in use")
		}
		return net.Listen("tcp", "127.0.0.1:0")
	}
	f.tried = append(f.tried, addr)
	if f.busy[addr] {
		return nil, errors.New("address already in use")
	}
	return net.Listen("tcp", "127.0.0.1:0") // a real listener: the test only checks which address was asked for
}

func TestListen_AutoTakesPort80WhenItIsFree(t *testing.T) {
	f := &fakeListen{}
	ln, reason, err := Listen("127.0.0.1", "auto", f.listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if reason != "" || len(f.tried) != 1 || f.tried[0] != "127.0.0.1:80" {
		t.Errorf("reason %q, tried %v", reason, f.tried)
	}
}

func TestListen_AutoTakesTheNextFreePortAndSaysWhy(t *testing.T) {
	f := &fakeListen{busy: map[string]bool{"127.0.0.1:80": true, "127.0.0.1:8080": true}}
	ln, reason, err := Listen("127.0.0.1", "auto", f.listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if f.tried[len(f.tried)-1] != "127.0.0.1:8081" {
		t.Errorf("tried %v", f.tried)
	}
	if !strings.Contains(reason, "port 80") || !strings.Contains(reason, "in use or not allowed") {
		t.Errorf("reason %q", reason)
	}
}

func TestListen_AutoFallsBackToAnyFreePortWhenTheWholeRangeIsBusy(t *testing.T) {
	f := &fakeListen{busy: map[string]bool{"127.0.0.1:80": true}}
	for p := 8080; p <= 8099; p++ {
		f.busy[fmt.Sprintf("127.0.0.1:%d", p)] = true
	}
	ln, reason, err := Listen("127.0.0.1", "auto", f.listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if f.tried[len(f.tried)-1] != "127.0.0.1:0" || reason == "" {
		t.Errorf("tried %v, reason %q", f.tried, reason)
	}
}

func TestListen_SkipsAPortWhoseWildcardAddressIsTaken(t *testing.T) {
	f := &fakeListen{busy: map[string]bool{"127.0.0.1:80": true}}
	ln, reason, err := Listen("127.0.0.1", "auto", f.listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if f.tried[len(f.tried)-1] != "127.0.0.1:8080" || !strings.Contains(reason, "port 80") {
		t.Errorf("tried %v, reason %q", f.tried, reason)
	}
}

func TestListen_AutoFailsWhenNothingCanBeBound(t *testing.T) {
	failing := func(string, string) (net.Listener, error) { return nil, errors.New("no sockets") }
	if _, _, err := Listen("127.0.0.1", "auto", failing); err == nil || !strings.Contains(err.Error(), "no sockets") {
		t.Errorf("err = %v", err)
	}
}

func TestListen_AnExplicitPortIsTheOnlyOneTried(t *testing.T) {
	f := &fakeListen{}
	ln, reason, err := Listen("127.0.0.1", "9123", f.listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if reason != "" || len(f.tried) != 1 || f.tried[0] != "127.0.0.1:9123" {
		t.Errorf("reason %q, tried %v", reason, f.tried)
	}
	busy := &fakeListen{busy: map[string]bool{"127.0.0.1:9123": true}}
	if _, _, err := Listen("127.0.0.1", "9123", busy.listen); err == nil || !strings.Contains(err.Error(), "9123") {
		t.Errorf("a busy explicit port must fail and name the port, got %v", err)
	}
}

func TestListen_RejectsASpecThatIsNeitherAutoNorAPort(t *testing.T) {
	for _, spec := range []string{"abc", "0", "-1", "70000", ""} {
		if _, _, err := Listen("127.0.0.1", spec, net.Listen); err == nil {
			t.Errorf("spec %q was accepted", spec)
		}
	}
}

func TestDialAddr_ReplacesWildcardHostsWithLoopback(t *testing.T) {
	for in, want := range map[string]string{
		"127.0.0.1:63987": "127.0.0.1:63987",
		"0.0.0.0:63987":   "127.0.0.1:63987",
		":63987":          "127.0.0.1:63987",
		"[::]:63987":      "127.0.0.1:63987",
		"nexus:63987":     "nexus:63987",
		"no-port":         "no-port",
	} {
		if got := dialAddr(in); got != want {
			t.Errorf("dialAddr(%q) = %q, want %q", in, got, want)
		}
	}
}

func backend(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s host=%s origin=%s", name, r.URL.Path, r.Host, r.Header.Get("Origin"))
	}))
}

func get(t *testing.T, url, host, origin string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, http.NoBody)
	if host != "" {
		req.Host = host
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestHandler_RoutesMCPToTheMCPServerAndTheRestToTheRESTServer(t *testing.T) {
	rest, mcp := backend("rest"), backend("mcp")
	defer rest.Close()
	defer mcp.Close()
	p := httptest.NewServer(Handler(strings.TrimPrefix(rest.URL, "http://"), strings.TrimPrefix(mcp.URL, "http://")))
	defer p.Close()
	for path, want := range map[string]string{
		"/api/health": "rest /api/health", "/ui": "rest /ui", "/.well-known/nexus.json": "rest ",
		"/mcp": "mcp /mcp", "/mcp/x": "mcp /mcp/x", "/mcpish": "rest /mcpish",
	} {
		if _, body := get(t, p.URL+path, "nexus.localhost", ""); !strings.HasPrefix(body, want) {
			t.Errorf("%s answered %q, want prefix %q", path, body, want)
		}
	}
}

func TestHandler_PassesHostAndOriginThroughUnchanged(t *testing.T) {
	rest := backend("rest")
	defer rest.Close()
	p := httptest.NewServer(Handler(strings.TrimPrefix(rest.URL, "http://"), "127.0.0.1:1"))
	defer p.Close()
	_, body := get(t, p.URL+"/api/health", "nexus.localhost", "http://nexus.localhost")
	if !strings.Contains(body, "host=nexus.localhost") || !strings.Contains(body, "origin=http://nexus.localhost") {
		t.Errorf("the backend saw %q", body)
	}
}

func TestHandler_AnswersBadGatewayWhenTheBackendIsDown(t *testing.T) {
	dead := httptest.NewServer(nil)
	addr := strings.TrimPrefix(dead.URL, "http://")
	dead.Close()
	p := httptest.NewServer(Handler(addr, addr))
	defer p.Close()
	if code, _ := get(t, p.URL+"/api/health", "", ""); code != http.StatusBadGateway {
		t.Errorf("status %d, want 502", code)
	}
}

func TestHandler_StreamsServerSentEventsWithoutBuffering(t *testing.T) {
	release := make(chan struct{})
	rest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: one\n\n")
		w.(http.Flusher).Flush()
		<-release
		fmt.Fprint(w, "data: two\n\n")
	}))
	defer rest.Close()
	defer close(release)
	p := httptest.NewServer(Handler(strings.TrimPrefix(rest.URL, "http://"), "127.0.0.1:1"))
	defer p.Close()
	resp, err := http.Get(p.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	// If the first event is held back, the timer closes the body and the Read below fails.
	stuck := time.AfterFunc(3*time.Second, func() { _ = resp.Body.Close() })
	buf := make([]byte, 64)
	n, err := resp.Body.Read(buf)
	stuck.Stop()
	if err != nil || !strings.Contains(string(buf[:n]), "data: one") {
		t.Fatalf("the first event did not arrive while the stream was still open: %q, %v", buf[:n], err)
	}
}

func TestServe_StopsWhenTheContextEnds(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, http.NotFoundHandler()) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve returned %v after a clean stop", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return")
	}
}

func TestServe_ReportsAListenerThatFails(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_ = ln.Close() // Serve on a closed listener fails at once
	if err := Serve(context.Background(), ln, http.NotFoundHandler()); err == nil {
		t.Error("Serve on a closed listener returned nil")
	}
}

func TestServe_CutsAnOpenEventStreamAfterTheGracePeriod(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	open := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "data: hi\n\n")
		w.(http.Flusher).Flush()
		close(open)
		<-r.Context().Done() // a stream that only ends when the connection is cut
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, h) }()
	resp, err := http.Get("http://" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	<-open
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve returned %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("an open stream kept the proxy from stopping")
	}
}

// sharedListener stands for a bind the OS allowed although another program also holds the port (a
// specific address next to a wildcard one): connections to its address reach the other program, so its
// Accept never sees them.
type sharedListener struct{ net.Listener }

func (s sharedListener) Accept() (net.Conn, error) {
	return nil, errors.New("the port is shared with another program")
}

func TestListen_SkipsAPortThatAnotherProgramAlsoHolds(t *testing.T) {
	other, err := net.Listen("tcp", "127.0.0.1:0") // the other program: it accepts the probe
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	go func() {
		for {
			c, err := other.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	calls := 0
	listen := func(_, addr string) (net.Listener, error) {
		if strings.HasPrefix(addr, ":") {
			return net.Listen("tcp", "127.0.0.1:0")
		}
		calls++
		if calls == 1 { // port 80: allowed by the OS but shared
			return sharedListener{other}, nil
		}
		return net.Listen("tcp", "127.0.0.1:0")
	}
	ln, reason, err := Listen("127.0.0.1", "auto", listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if calls < 2 || !strings.Contains(reason, "port 80") {
		t.Errorf("a shared port 80 must be skipped: calls %d, reason %q", calls, reason)
	}
	explicit := func(_, addr string) (net.Listener, error) {
		if strings.HasPrefix(addr, ":") {
			return net.Listen("tcp", "127.0.0.1:0")
		}
		return sharedListener{other}, nil
	}
	if _, _, err := Listen("127.0.0.1", "9124", explicit); err == nil || !strings.Contains(err.Error(), "9124") {
		t.Errorf("an explicit port that is shared must fail and name the port, got %v", err)
	}
}

func TestListen_SkipsAPortWhoseProbeCannotConnect(t *testing.T) {
	dead, _ := net.Listen("tcp", "127.0.0.1:0")
	deadAddr := dead.Addr()
	_ = dead.Close()
	calls := 0
	listen := func(_, addr string) (net.Listener, error) {
		if strings.HasPrefix(addr, ":") {
			return net.Listen("tcp", "127.0.0.1:0")
		}
		calls++
		if calls == 1 {
			return addrListener{Listener: mustListen(t), addr: deadAddr}, nil // its address refuses connections
		}
		return net.Listen("tcp", "127.0.0.1:0")
	}
	ln, _, err := Listen("127.0.0.1", "auto", listen)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if calls < 2 {
		t.Errorf("an unreachable port must be skipped (calls %d)", calls)
	}
}

type addrListener struct {
	net.Listener
	addr net.Addr
}

func (a addrListener) Addr() net.Addr { return a.addr }

func mustListen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return ln
}

// silentListener never sees a connection: its Accept blocks until the listener is closed, as when the
// connections go to another program that does answer.
type silentListener struct {
	net.Listener
	closed chan struct{}
}

func (s silentListener) Accept() (net.Conn, error) { <-s.closed; return nil, errors.New("closed") }
func (s silentListener) Close() error              { close(s.closed); return s.Listener.Close() }

func TestListen_SkipsAPortWhereTheProbeIsAnsweredByAnotherProgram(t *testing.T) {
	other := mustListen(t)
	defer other.Close()
	go func() {
		for {
			c, err := other.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	listen := func(_, addr string) (net.Listener, error) {
		if strings.HasPrefix(addr, ":") {
			return net.Listen("tcp", "127.0.0.1:0")
		}
		return silentListener{Listener: other, closed: make(chan struct{})}, nil
	}
	if _, _, err := Listen("127.0.0.1", "9125", listen); err == nil || !strings.Contains(err.Error(), "9125") {
		t.Errorf("err = %v", err)
	}
}

func TestListen_FailsWhenOnlyTheSpecificAddressCannotBeBound(t *testing.T) {
	listen := func(_, addr string) (net.Listener, error) {
		if strings.HasPrefix(addr, ":") {
			return net.Listen("tcp", "127.0.0.1:0")
		}
		return nil, errors.New("cannot assign requested address")
	}
	if _, _, err := Listen("10.9.9.9", "9126", listen); err == nil || !strings.Contains(err.Error(), "cannot assign") {
		t.Errorf("err = %v", err)
	}
}
