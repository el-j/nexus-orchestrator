// Package httpproxy is an optional reverse proxy in front of the daemon's REST and MCP servers, so that
// Nexus can be reached without a port in the URL (http://nexus.localhost). It forwards requests unchanged,
// including Host and Origin, so the daemon's own guard decides who may call it.
package httpproxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// preferredPort is tried first by "auto".
	preferredPort = 80
	// fallbackFrom and fallbackTo bound the ports "auto" tries after 80.
	fallbackFrom, fallbackTo = 8080, 8099
)

// ListenFunc has the signature of net.Listen; tests pass a fake to simulate busy ports.
type ListenFunc func(network, addr string) (net.Listener, error)

// Listen binds the proxy listener on host. spec is "auto" (port 80, then 8080 to 8099, then any free port)
// or one port number (that port only). It returns the listener and, when "auto" could not use port 80,
// the reason, for the log and the banner.
func Listen(host, spec string, listen ListenFunc) (net.Listener, string, error) {
	if spec != "auto" {
		port, err := strconv.Atoi(spec)
		if err != nil || port < 1 || port > 65535 {
			return nil, "", fmt.Errorf("proxy: %q is neither \"auto\" nor a port number from 1 to 65535", spec)
		}
		ln, err := bind(listen, net.JoinHostPort(host, spec))
		if err != nil {
			return nil, "", fmt.Errorf("proxy: port %d: %w", port, err)
		}
		return ln, "", nil
	}
	if ln, err := bind(listen, net.JoinHostPort(host, strconv.Itoa(preferredPort))); err == nil {
		return ln, "", nil
	}
	reason := fmt.Sprintf("port %d is in use or not allowed", preferredPort)
	for port := fallbackFrom; port <= fallbackTo; port++ {
		if ln, err := bind(listen, net.JoinHostPort(host, strconv.Itoa(port))); err == nil {
			return ln, reason, nil
		}
	}
	ln, err := bind(listen, net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, "", fmt.Errorf("proxy: no free port: %w", err)
	}
	return ln, reason, nil
}

// bind listens on addr and checks that the port is really free. A BSD or macOS kernel lets a specific
// address (127.0.0.1:8080) be bound next to a wildcard one held by another program, and then sends some
// or all connections to the other program. So the port counts as free only when the wildcard address can
// be bound as well, and the listener must see a connection made to its own address.
func bind(listen ListenFunc, addr string) (net.Listener, error) {
	if _, port, err := net.SplitHostPort(addr); err == nil && port != "0" {
		wild, err := listen("tcp", net.JoinHostPort("", port))
		if err != nil {
			return nil, err
		}
		_ = wild.Close()
	}
	ln, err := listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	accepted := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			_ = c.Close()
		}
		accepted <- err
	}()
	probe, err := (&net.Dialer{Timeout: time.Second}).DialContext(context.Background(), "tcp", ln.Addr().String())
	if err == nil {
		_ = probe.Close()
		select {
		case err = <-accepted:
		case <-time.After(time.Second):
			err = errors.New("another program answers on this port")
		}
	}
	if err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("the port is shared with another program or unreachable: %w", err)
	}
	return ln, nil
}

// dialAddr turns a listen address into one that can be dialled: a wildcard host becomes loopback.
func dialAddr(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}

// Handler forwards /mcp and /mcp/* to the MCP server at mcpAddr and everything else to the REST server at
// restAddr. Both are listen addresses (host:port). Responses are flushed as they arrive, so event streams
// work, and the request's Host and Origin are not rewritten.
func Handler(restAddr, mcpAddr string) http.Handler {
	rest, mcp := forwarder(restAddr), forwarder(mcpAddr)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/mcp" || strings.HasPrefix(r.URL.Path, "/mcp/") {
			mcp.ServeHTTP(w, r)
			return
		}
		rest.ServeHTTP(w, r)
	})
}

// forwarder is a reverse proxy to one backend that keeps the incoming Host header.
func forwarder(addr string) *httputil.ReverseProxy {
	target := &url.URL{Scheme: "http", Host: dialAddr(addr)}
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.Host = pr.In.Host
			pr.Out.Header["Origin"] = pr.In.Header["Origin"]
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, "nexus proxy: backend unreachable: "+err.Error(), http.StatusBadGateway)
		},
	}
}

// Serve serves h on ln until ctx ends, then shuts down (open event streams are cut after a short grace
// period). It returns nil after a clean stop and the listener's error otherwise.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		grace, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if srv.Shutdown(grace) != nil {
			_ = srv.Close()
		}
	}()
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		<-stopped
		return nil
	}
	return err
}
