// Package main is the entry point for the nexus-daemon binary.
// It runs the full nexusOrchestrator orchestration engine without the desktop GUI,
// suitable for headless server environments or automated workflows.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/inbound/httpguard"
	"nexus-orchestrator/internal/bootstrap"
	"nexus-orchestrator/internal/core/domain"
)

var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

// main runs the daemon and exits with its status.
func main() {
	os.Exit(runMain(os.Args[1:], os.Stdout))
}

// runMain prints the version and returns 0 when args ask for it (--version, -version or
// version), so the installer can check the binary without starting a daemon. Otherwise it
// installs signal handling and the log hub, runs the daemon and returns the process exit code. It is separate from main so deferred cleanup
// (signal.NotifyContext's stop) runs before os.Exit.
func runMain(args []string, out io.Writer) int {
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-version" || args[0] == "version") {
		fmt.Fprintf(out, "nexus-daemon %s (%s %s)\n", version, commit, buildDate)
		return 0
	}
	// Capture log output for SSE streaming before anything logs.
	logHub := httpapi.NewLogHub()
	log.SetOutput(logHub)

	// Cancel on SIGINT / SIGTERM — drives HTTP graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := bootstrap.ConfigFromEnv()
	cfg.Build = domain.BuildInfo{Version: version, Commit: commit, BuildDate: buildDate}
	if err := run(ctx, cfg, logHub, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "daemon:", err)
		return 1
	}
	return 0
}

// run starts the shared runtime (services, REST API, MCP server, scanners) and
// blocks until ctx is cancelled, then shuts everything down gracefully. It
// returns an error when startup cannot proceed (for example, the database
// cannot be opened) or when the REST or MCP server stops on its own (for
// example, its port is taken). Output for humans (the
// ready banner and shutdown notice) is written to out.
func run(ctx context.Context, cfg bootstrap.Config, logHub *httpapi.LogHub, out io.Writer) error {
	log.Printf("nexus-daemon %s (%s %s) starting...", version, commit, buildDate)
	rt, err := bootstrap.Start(ctx, cfg, logHub)
	if err != nil {
		return err
	}
	defer rt.Close()

	// Print a human- and AI-readable ready banner once both servers are about to start.
	go func() {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprint(out, formatBanner(version, rt.Config.ListenAddr, rt.Config.MCPAddr, splitHosts(os.Getenv("NEXUS_ALLOWED_HOSTS")), rt.ProxyURL, rt.ProxyNote))
	}()

	select {
	case <-ctx.Done():
		fmt.Fprintln(out, "nexusOrchestrator daemon shutting down.")
		return nil
	case err := <-rt.Failed():
		return fmt.Errorf("server stopped: %w", err)
	}
}

// splitHosts splits a comma-separated host list (as in NEXUS_ALLOWED_HOSTS).
func splitHosts(s string) []string {
	return strings.Split(s, ",")
}

// reachableNames returns the host names, besides the bind address, that the guard accepts for a
// server listening on addr. A loopback bind accepts *.localhost, so nexus.localhost is listed.
// Any other bind skips the Host check, so each exact (not wildcard) allowed host is listed.
func reachableNames(addr string, allowedHosts []string) []string {
	if httpguard.IsLoopbackAddr(addr) {
		return []string{"nexus.localhost"}
	}
	var names []string
	seen := map[string]bool{}
	for _, h := range allowedHosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" || strings.ContainsAny(h, "*/:@ ") || seen[h] {
			continue
		}
		seen[h] = true
		names = append(names, h)
	}
	return names
}

// formatBanner builds the human- and AI-readable startup banner box. It is pure: allowedHosts is
// the NEXUS_ALLOWED_HOSTS list, passed in rather than read from the environment. proxyURL is where the
// optional reverse proxy answers ("" when it is off) and proxyNote says why it is not on port 80.
func formatBanner(ver, addr, mcpAddr string, allowedHosts []string, proxyURL, proxyNote string) string {
	banner := bootstrap.FormatBanner(ver+" — ready", addr, mcpAddr)
	names := reachableNames(addr, allowedHosts)
	if len(names) == 0 && proxyURL == "" {
		return banner
	}
	port := ""
	if _, p, err := net.SplitHostPort(addr); err == nil && p != "" {
		port = ":" + p
	}
	var b strings.Builder
	b.WriteString(strings.TrimSuffix(banner, "\n"))
	for _, n := range names {
		fmt.Fprintf(&b, "  Also at    →  http://%s%s\n", n, port)
	}
	if proxyURL != "" {
		fmt.Fprintf(&b, "  Proxy      →  %s", proxyURL)
		if proxyNote != "" {
			fmt.Fprintf(&b, "  (%s)", proxyNote)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}
