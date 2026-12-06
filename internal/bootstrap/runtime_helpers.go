package bootstrap

import (
	"fmt"
	"net/http"
	"nexus-orchestrator/internal/adapters/inbound/gateway"
	"nexus-orchestrator/internal/adapters/outbound/activity_claude"
	"nexus-orchestrator/internal/adapters/outbound/activity_continue"
	"nexus-orchestrator/internal/adapters/outbound/activity_network"
	"nexus-orchestrator/internal/adapters/outbound/embedding_client"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
	"os"
	"path/filepath"
)

// activityReaders returns the passive activity sources present on this machine:
// Claude and Continue session logs when their folders exist, plus network probes.
func activityReaders() []ports.ActivityReader {
	var readers []ports.ActivityReader
	if homeDir, err := os.UserHomeDir(); err == nil {
		if _, err := os.Stat(filepath.Join(homeDir, ".claude")); err == nil {
			readers = append(readers, activity_claude.NewClaudeJSONLReader(), activity_claude.NewClaudeHistoryReader())
		}
		if _, err := os.Stat(filepath.Join(homeDir, ".continue")); err == nil {
			readers = append(readers, activity_continue.NewContinueSessionReader())
		}
	}
	return append(readers, activity_network.NewNetworkProbeReader())
}

// FormatBanner builds the human- and AI-readable "ready" box printed at startup.
// headline is the first line, for example "v1.2.3 — ready".
func FormatBanner(headline, listenAddr, mcpAddr string) string {
	httpBase := "http://" + listenAddr
	return fmt.Sprintf("\n"+
		"┌────────────────────────────────────────────────────────┐\n"+
		"│  nexusOrchestrator %-35s │\n"+
		"├────────────────────────────────────────────────────────┤\n"+
		"│  HTTP API  →  %-39s  │\n"+
		"│  Dashboard →  %-39s  │\n"+
		"│  How-to    →  %-39s  │\n"+
		"│  Discovery →  %-39s  │\n"+
		"│  MCP       →  %-39s  │\n"+
		"└────────────────────────────────────────────────────────┘\n\n",
		headline, httpBase, httpBase+"/ui", httpBase+"/api/howto", httpBase+"/.well-known/nexus.json", "http://"+mcpAddr+"/mcp")
}

// projectMarkers are the files and directories whose presence makes a directory a project root.
var projectMarkers = []string{".git", ".nexus", "go.mod", "package.json", "Cargo.toml", "pyproject.toml"}

// isProjectDir reports whether dir looks like a project root worth watching. The filesystem root
// and the home directory never are, even if they contain a marker: a desktop app started from
// Finder has "/" as its working directory.
func isProjectDir(dir string) bool {
	dir = filepath.Clean(dir)
	if dir == filepath.Dir(dir) {
		return false
	}
	if home, err := os.UserHomeDir(); err == nil && filepath.Clean(home) == dir {
		return false
	}
	for _, m := range projectMarkers {
		if _, err := os.Stat(filepath.Join(dir, m)); err == nil {
			return true
		}
	}
	return false
}

// configureEmbedding wires an optional embedding provider if NEXUS_EMBEDDING_URL is set.
func configureEmbedding(brain *services.BrainServiceImpl) {
	if embedURL := os.Getenv("NEXUS_EMBEDDING_URL"); embedURL != "" {
		brain.SetEmbeddingProvider(embedding_client.NewClient(embedding_client.Config{
			BaseURL: embedURL,
			Model:   os.Getenv("NEXUS_EMBEDDING_MODEL"),
		}))
	}
}

// gatewayHandler builds the OpenAI-compatible gateway the REST API serves under /v1: it routes through
// the daemon's own providers, puts the memory of the project named in X-Nexus-Project in front of the
// conversation and enters what each call consumed in the usage ledger.
func gatewayHandler(discovery *services.DiscoveryService, brain ports.BrainService, ledger *services.OrchestratorService, workspaces ports.WorkspacePolicy) http.Handler {
	cfg := gateway.Config{Context: gateway.NewBrainContext(brain), Usage: ledger}
	if workspaces != nil {
		cfg.Policy = ledger
	}
	return gateway.NewServer(cfg, gateway.NewGateway(cfg, discovery)).Routes()
}
