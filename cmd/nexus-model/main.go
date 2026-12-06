// Command nexus-model serves an opt-in local inference model.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/townsendmerino/goinfer/server"
)

type config struct {
	addr  string
	model string
}

// parseConfig accepts a model and a loopback-only listen address.
func parseConfig(args []string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("nexus-model", flag.ContinueOnError)
	fs.StringVar(&cfg.addr, "addr", "127.0.0.1:63989", "loopback listen address")
	fs.StringVar(&cfg.model, "model", "", "local model path or hf:owner/repository:quant reference")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() != 0 || strings.TrimSpace(cfg.model) == "" {
		return cfg, errors.New("model is required and positional arguments are not supported")
	}
	host, _, err := net.SplitHostPort(cfg.addr)
	if err != nil || !isLoopbackHost(host) {
		return cfg, fmt.Errorf("listen address must contain a loopback host and port: %q", cfg.addr)
	}
	return cfg, nil
}

// isLoopbackHost recognizes localhost and loopback IP addresses.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// loopbackGuard blocks nonlocal Host and cross-origin browser requests.
func loopbackGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		} else {
			host = strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
		}
		if !isLoopbackHost(host) {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		origins := r.Header.Values("Origin")
		if len(origins) > 0 {
			origin, err := url.Parse(origins[0])
			if len(origins) != 1 || err != nil || origin.Scheme != "http" ||
				!strings.EqualFold(origin.Host, r.Host) || origin.User != nil ||
				origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" {
				http.Error(w, "invalid origin", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type handlerFactory func(...string) (http.Handler, io.Closer, error)

type loadedModel struct {
	handler http.Handler
	closer  io.Closer
	err     error
}

type handlerSlot struct {
	handler http.Handler
}

// run serves loading responses until the model is ready and shuts down on cancellation.
func run(ctx context.Context, cfg config, create handlerFactory) (result error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.addr)
	if err != nil {
		return fmt.Errorf("nexus-model: listen: %w", err)
	}
	defer func() { _ = listener.Close() }()
	if addr, ok := listener.Addr().(*net.TCPAddr); !ok || !addr.IP.IsLoopback() {
		return fmt.Errorf("nexus-model: listen address is not loopback: %s", listener.Addr())
	}

	var handler atomic.Pointer[handlerSlot]
	handler.Store(&handlerSlot{handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "model is loading", http.StatusServiceUnavailable)
	})})
	srv := &http.Server{Handler: loopbackGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.Load().handler.ServeHTTP(w, r)
	})), ReadHeaderTimeout: 10 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	log.Printf("nexus-model: loading model; listening on http://%s/v1", listener.Addr())

	loadCtx, stopLoading := context.WithCancel(ctx)
	defer stopLoading()
	loaded := make(chan loadedModel)
	go func() {
		h, closer, err := create("-model", cfg.model, "-served-model-name", "nexus-local")
		select {
		case loaded <- loadedModel{handler: h, closer: closer, err: err}:
		case <-loadCtx.Done():
			if closer != nil {
				if err := closer.Close(); err != nil {
					log.Printf("nexus-model: close model after canceled load: %v", err)
				}
			}
		}
	}()
	shutdown := func() error {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("nexus-model: shutdown: %w", errors.Join(err, srv.Close()))
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("nexus-model: serve: %w", err)
		}
		return nil
	}
	select {
	case model := <-loaded:
		if model.err != nil {
			return errors.Join(fmt.Errorf("nexus-model: load model: %w", model.err), shutdown())
		}
		defer func() {
			if err := model.closer.Close(); err != nil {
				result = errors.Join(result, fmt.Errorf("nexus-model: close model: %w", err))
			}
		}()
		handler.Store(&handlerSlot{handler: model.handler})
		log.Printf("nexus-model: model ready")
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("nexus-model: serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		return shutdown()
	}
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("nexus-model: serve: %w", err)
		}
	case <-ctx.Done():
		return shutdown()
	}
	return nil
}

// execute parses args, serves until interrupted and returns the process exit code.
func execute(ctx context.Context, args []string, stderr io.Writer, create handlerFactory) int {
	cfg, err := parseConfig(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if err := run(ctx, cfg, create); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// runMain wires process signals to execute so deferred cleanup runs before os.Exit.
func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return execute(ctx, os.Args[1:], os.Stderr, server.NewHandler)
}

// main runs the standalone model service.
func main() {
	os.Exit(runMain())
}
