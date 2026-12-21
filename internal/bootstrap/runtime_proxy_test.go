package bootstrap_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/bootstrap"
)

func proxyConfig(t *testing.T, proxy string) bootstrap.Config {
	t.Helper()
	return bootstrap.Config{
		DBPath: filepath.Join(t.TempDir(), "p.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t),
		ScanInterval: time.Hour, Proxy: proxy,
	}
}

func getVia(t *testing.T, addr, host, path string) (int, string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		req, _ := http.NewRequest(http.MethodGet, "http://"+addr+path, http.NoBody)
		req.Host = host
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			b, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			// 502: the proxy is up and its backend (started a moment later) is not yet.
			if resp.StatusCode != http.StatusBadGateway || time.Now().After(deadline) {
				return resp.StatusCode, string(b)
			}
		} else if time.Now().After(deadline) {
			t.Fatalf("%s never answered: %v", addr, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestConfigFromEnv_ReadsTheProxySetting(t *testing.T) {
	t.Setenv("NEXUS_PROXY", "")
	if got := bootstrap.ConfigFromEnv().Proxy; got != "" {
		t.Errorf("default proxy %q, want off", got)
	}
	t.Setenv("NEXUS_PROXY", " auto ")
	if got := bootstrap.ConfigFromEnv().Proxy; got != "auto" {
		t.Errorf("proxy %q, want auto", got)
	}
}

func TestStart_WithoutTheProxySettingNothingExtraListens(t *testing.T) {
	isolate(t)
	rt, err := bootstrap.Start(context.Background(), proxyConfig(t, ""), httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if rt.ProxyURL != "" || rt.ProxyNote != "" {
		t.Errorf("proxy reported without being asked for: %q %q", rt.ProxyURL, rt.ProxyNote)
	}
}

func TestStart_ProxyOnAPortServesRESTAndMCPAndStopsWithTheDaemon(t *testing.T) {
	isolate(t)
	proxyAddr := freeAddr(t)
	_, port, _ := net.SplitHostPort(proxyAddr)
	cfg := proxyConfig(t, port)
	rt, err := bootstrap.Start(context.Background(), cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if want := "http://nexus.localhost:" + port; rt.ProxyURL != want || rt.ProxyNote != "" {
		t.Errorf("ProxyURL %q (want %q), note %q", rt.ProxyURL, want, rt.ProxyNote)
	}
	if code, body := getVia(t, proxyAddr, "nexus.localhost:"+port, "/api/health"); code != http.StatusOK || !strings.Contains(body, "ok") {
		t.Errorf("REST through the proxy: %d %q", code, body)
	}
	if code, _ := getVia(t, proxyAddr, "nexus.localhost:"+port, "/mcp/health"); code != http.StatusOK && code != http.StatusNotFound {
		t.Errorf("MCP through the proxy: %d", code)
	}
	if code, _ := getVia(t, proxyAddr, "rebind.evil.example", "/api/health"); code != http.StatusForbidden {
		t.Errorf("a foreign Host through the proxy: %d, want 403 from the daemon's own guard", code)
	}
	_, doc := getVia(t, proxyAddr, "nexus.localhost:"+port, "/.well-known/nexus.json")
	if !strings.Contains(doc, `"proxy_url":"`+rt.ProxyURL+`"`) {
		t.Errorf("the discovery document does not name the proxy: %s", doc)
	}
	rt.Close()
	if c, err := net.DialTimeout("tcp", proxyAddr, 500*time.Millisecond); err == nil {
		_ = c.Close()
		t.Error("the proxy port still accepts connections after Close")
	}
}

func TestStart_ProxyAutoReportsTheAddressItChose(t *testing.T) {
	isolate(t)
	rt, err := bootstrap.Start(context.Background(), proxyConfig(t, "auto"), httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	u, err := url.Parse(rt.ProxyURL)
	if err != nil || u.Hostname() != "nexus.localhost" {
		t.Fatalf("ProxyURL %q: %v", rt.ProxyURL, err)
	}
	port := u.Port()
	if port == "" {
		port = "80"
	} else if rt.ProxyNote == "" {
		t.Errorf("a port other than 80 needs a reason, got none")
	}
	if code, body := getVia(t, "127.0.0.1:"+port, "nexus.localhost", "/api/health"); code != http.StatusOK {
		t.Errorf("health through %s: %d %q", rt.ProxyURL, code, body)
	}
}

func TestStart_ProxyOnABusyOrInvalidPortFailsStartup(t *testing.T) {
	isolate(t)
	busy := freeAddr(t)
	l, err := net.Listen("tcp", busy)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(busy)
	for _, spec := range []string{port, "not-a-port"} {
		rt, err := bootstrap.Start(context.Background(), proxyConfig(t, spec), httpapi.NewLogHubWithWriter(io.Discard))
		if err == nil {
			rt.Close()
			t.Errorf("proxy %q: startup succeeded", spec)
			continue
		}
		if !strings.Contains(err.Error(), "proxy") {
			t.Errorf("proxy %q: error %q does not say what failed", spec, err)
		}
	}
}

func TestStart_ProxyOnAWildcardBindNamesTheHost(t *testing.T) {
	isolate(t)
	cfg := proxyConfig(t, "auto")
	_, p, _ := net.SplitHostPort(cfg.ListenAddr)
	cfg.ListenAddr = "0.0.0.0:" + p
	rt, err := bootstrap.Start(context.Background(), cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if !strings.HasPrefix(rt.ProxyURL, "http://localhost") {
		t.Errorf("a wildcard bind should be reported as localhost, got %q", rt.ProxyURL)
	}
}

func TestProxyURL_NamesTheHostAndLeavesPort80Out(t *testing.T) {
	for _, c := range []struct {
		listen, host string
		port         int
		want         string
	}{
		{"127.0.0.1:63987", "127.0.0.1", 80, "http://nexus.localhost"},
		{"127.0.0.1:63987", "127.0.0.1", 8080, "http://nexus.localhost:8080"},
		{"0.0.0.0:63987", "0.0.0.0", 80, "http://localhost"},
		{":63987", "", 8081, "http://localhost:8081"},
		{"[::]:63987", "::", 80, "http://localhost"},
		{"10.1.2.3:63987", "10.1.2.3", 80, "http://10.1.2.3"},
	} {
		if got := bootstrap.ProxyURL(c.listen, c.host, c.port); got != c.want {
			t.Errorf("ProxyURL(%q, %q, %d) = %q, want %q", c.listen, c.host, c.port, got, c.want)
		}
	}
}

func TestStart_ReportsAProxyServerThatStopsOnItsOwn(t *testing.T) {
	isolate(t)
	defer bootstrap.SetServeProxy(func(context.Context, net.Listener, http.Handler) error { return errors.New("proxy boom") })()
	rt, err := bootstrap.Start(context.Background(), proxyConfig(t, "auto"), httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	select {
	case err := <-rt.Failed():
		if !strings.Contains(err.Error(), "proxy boom") {
			t.Errorf("Failed() = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a proxy that stopped on its own was not reported")
	}
}
