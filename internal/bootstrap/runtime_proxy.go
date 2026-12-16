package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net"
	"strconv"

	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/adapters/inbound/httpproxy"
)

// serveProxy runs the proxy server; tests replace it to make the server fail.
var serveProxy = httpproxy.Serve

// startProxy starts the optional reverse proxy (Config.Proxy) in front of the REST and MCP servers. It
// does nothing when the proxy is off. The listener is bound here, before the servers start, so a port
// that cannot be had fails startup and the discovery document can name the address that was chosen.
func (r *Runtime) startProxy(ctx context.Context) error {
	cfg := r.Config
	if cfg.Proxy == "" {
		return nil
	}
	host, _, _ := net.SplitHostPort(cfg.ListenAddr) // a malformed address leaves host empty; the REST server reports it
	ln, reason, err := httpproxy.Listen(host, cfg.Proxy, net.Listen)
	if err != nil {
		return err
	}
	r.ProxyURL = proxyURL(cfg.ListenAddr, host, ln.Addr().(*net.TCPAddr).Port)
	r.ProxyNote = reason
	if reason != "" {
		reason = " (" + reason + ")"
	}
	log.Printf("proxy: %s answers on %s%s", r.ProxyURL, ln.Addr(), reason)
	r.goRun(func() {
		if err := serveProxy(ctx, ln, httpproxy.Handler(cfg.ListenAddr, cfg.MCPAddr)); err != nil {
			log.Printf("proxy: %v", err)
			r.fail(fmt.Errorf("proxy: %w", err))
		}
	})
	return nil
}

// proxyURL is the name a user types for the proxy: nexus.localhost on a loopback bind (it always
// resolves to this machine and the guard accepts it), "localhost" for a wildcard bind, otherwise the
// bind host. Port 80 is left out of the URL.
func proxyURL(listenAddr, host string, port int) string {
	name := host
	switch {
	case httpguard.IsLoopbackAddr(listenAddr):
		name = "nexus.localhost"
	case host == "" || host == "0.0.0.0" || host == "::":
		name = "localhost"
	}
	if port == 80 {
		return "http://" + name
	}
	return "http://" + net.JoinHostPort(name, strconv.Itoa(port))
}
