package bootstrap

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/gateway"
	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/activity_claude"
	"nexus-orchestrator/internal/adapters/outbound/activity_continue"
	"nexus-orchestrator/internal/adapters/outbound/activity_network"
	"nexus-orchestrator/internal/adapters/outbound/cmd_runner"
	"nexus-orchestrator/internal/adapters/outbound/embedding_client"
	"nexus-orchestrator/internal/adapters/outbound/fs_watcher"
	"nexus-orchestrator/internal/adapters/outbound/fs_workspace"
	"nexus-orchestrator/internal/adapters/outbound/fs_writer"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/adapters/outbound/sys_scanner"
	"nexus-orchestrator/internal/core/ports"
	"nexus-orchestrator/internal/core/services"
)

// Defaults for Config fields left empty or invalid.
const (
	DefaultListenAddr           = "127.0.0.1:63987"
	DefaultMCPAddr              = "127.0.0.1:63988"
	DefaultScanInterval         = 30 * time.Second
	DefaultIdempotencyRetention = 7 * 24 * time.Hour
)

// Config holds the startup parameters shared by every nexus entry point.
type Config struct {
	DBPath               string        // SQLite file (NEXUS_DB_PATH)
	ListenAddr           string        // REST API address (NEXUS_LISTEN_ADDR)
	MCPAddr              string        // MCP server address (NEXUS_MCP_ADDR)
	ScanInterval         time.Duration // provider re-scan period (NEXUS_SCAN_INTERVAL)
	IdempotencyRetention time.Duration // idempotency key lifetime (NEXUS_IDEMPOTENCY_RETENTION)
	WorkspaceRoots       []string      // allowed workspace roots (NEXUS_WORKSPACE_ROOTS)
}

// ConfigFromEnv reads the configuration from the environment. A scan interval
// that does not parse or is not positive falls back to the default (a
// non-positive interval would panic time.NewTicker).
func ConfigFromEnv() Config {
	cfg := Config{
		DBPath:               os.Getenv("NEXUS_DB_PATH"),
		ListenAddr:           os.Getenv("NEXUS_LISTEN_ADDR"),
		MCPAddr:              os.Getenv("NEXUS_MCP_ADDR"),
		ScanInterval:         DefaultScanInterval,
		IdempotencyRetention: DefaultIdempotencyRetention,
	}
	if v := os.Getenv("NEXUS_SCAN_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.ScanInterval = d
		}
	}
	if v := os.Getenv("NEXUS_WORKSPACE_ROOTS"); v != "" {
		cfg.WorkspaceRoots = filepath.SplitList(v)
	}
	if v := os.Getenv("NEXUS_IDEMPOTENCY_RETENTION"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.IdempotencyRetention = d
		}
	}
	return cfg.withDefaults()
}

// DefaultDBPath is where the database lives when NEXUS_DB_PATH is not set: one file shared by
// every project, ~/.nexus/nexus.db. A relative "nexus.db" would be created in whatever directory the
// process happens to start in, which for a desktop app launched from Finder is "/" and fails.
// A nexus.db in the working directory is still used while no shared database exists, so
// existing setups keep their data.
func DefaultDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "nexus.db"
	}
	shared := filepath.Join(home, ".nexus", "nexus.db")
	if _, err := os.Stat(shared); err != nil {
		if _, err := os.Stat("nexus.db"); err == nil {
			return "nexus.db"
		}
	}
	return shared
}

// withDefaults fills every empty field of the configuration with its default.
func (c Config) withDefaults() Config {
	if c.DBPath == "" {
		c.DBPath = DefaultDBPath()
	}
	if c.ListenAddr == "" {
		c.ListenAddr = DefaultListenAddr
	}
	if c.MCPAddr == "" {
		c.MCPAddr = DefaultMCPAddr
	}
	if c.ScanInterval <= 0 {
		c.ScanInterval = DefaultScanInterval
	}
	if c.IdempotencyRetention <= 0 {
		c.IdempotencyRetention = DefaultIdempotencyRetention
	}
	return c
}

// Runtime is a fully wired nexus process: the orchestration services plus the
// REST and MCP servers, background scanners and the workspace watcher. It is the
// single composition root shared by the desktop app and the headless daemon.
type Runtime struct {
	Config       Config
	Orchestrator *services.OrchestratorService
	Brain        *services.BrainServiceImpl
	Activity     *services.ActivityService
	// Watcher is nil when the filesystem watcher could not be created.
	Watcher *fs_watcher.Watcher

	repo      *repo_sqlite.Repository
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	closeOnce sync.Once
	// failed carries the first error from a server that stopped on its own (for
	// example a port that is already taken), so the caller can exit non-zero.
	failed chan error
}

// newWatcher creates the workspace watcher; tests replace it to make creation fail.
var newWatcher = fs_watcher.New

// newConfinedWriter builds the workspace-confined file writer; tests replace it to fail.
var newConfinedWriter = fs_writer.NewWithRoots

// Start opens the database, wires every service and starts the REST API, the
// MCP server and the background scans. The servers run until ctx is cancelled or
// Close is called. The caller must Close the returned Runtime. Log output is
// also fed to logHub (which may be nil) for the /api/logs and /api/events streams.
func Start(ctx context.Context, cfg Config, logHub *httpapi.LogHub) (*Runtime, error) {
	cfg = cfg.withDefaults()

	workspacePolicy, writer, err := configureWorkspaces(cfg)
	if err != nil {
		return nil, err
	}

	if cfg.DBPath == DefaultDBPath() && filepath.IsAbs(cfg.DBPath) {
		if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o700); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
	}
	repo, err := repo_sqlite.New(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Another tool (an agent with sqlite3) may have edited task rows by hand; make them usable.
	if _, err := repo.RepairForeignRows(ctx); err != nil {
		log.Printf("startup: repair task rows: %v", err)
	}

	rt := &Runtime{Config: cfg, repo: repo, failed: make(chan error, 1)}
	runCtx, cancel := context.WithCancel(ctx)
	rt.cancel = cancel

	// Core services (hexagonal wiring).
	discoverySvc := services.NewDiscoveryService(BuildProviders()...)
	sessionRepo := repo_sqlite.NewSessionRepo(repo)
	brain := services.NewBrainService(repo_sqlite.NewKnowledgeRepo(repo), repo)
	brain.SetWorkspaces(workspacePolicy)
	configureEmbedding(brain)
	orch := services.NewOrchestrator(discoverySvc, repo, writer, sessionRepo,
		services.WithCommandRunner(cmd_runner.New()), services.WithBrain(brain),
		services.WithIdempotencyRetention(cfg.IdempotencyRetention), services.WithWorkspaces(workspacePolicy))
	orch.WithProviderFactory(BuildProviderFromConfig)
	rt.Orchestrator = orch

	providerConfigRepo := repo_sqlite.NewProviderConfigRepo(repo)
	orch.WithProviderConfigRepo(providerConfigRepo)
	orch.WithRuntimeConfigRepo(repo_sqlite.NewRuntimeConfigRepo(repo))
	if rcfg, err := orch.GetRuntimeConfig(runCtx); err != nil {
		log.Printf("startup: get runtime config: %v", err)
	} else if rcfg.QueueCap > 0 {
		orch.WithQueueCap(rcfg.QueueCap)
	}

	aiSessionRepo := repo_sqlite.NewAISessionRepo(repo)
	orch.SetAISessionRepo(aiSessionRepo)

	rt.Brain = brain

	// Real-time workspace change invalidation.
	if w, err := newWatcher(fs_watcher.WithBrain(rt.Brain)); err != nil {
		log.Printf("startup: create fs watcher: %v", err)
	} else {
		rt.Watcher = w
		if cwd, err := os.Getwd(); err == nil && isProjectDir(cwd) {
			if err := w.Watch(cwd); err != nil {
				log.Printf("startup: watch workspace %s: %v", cwd, err)
			} else {
				log.Printf("startup: watching workspace %s for changes", cwd)
			}
		}
	}

	// Activity observatory.
	rt.Activity = services.NewActivityService(repo_sqlite.NewActivityRepo(repo), aiSessionRepo, activityReaders()...)
	rt.Activity.Start()

	// Provider discovery and agent detection.
	scanner := sys_scanner.New()
	scanner.SetWorkspaces(workspacePolicy)
	orch.WithSystemScanner(scanner)
	orch.SetAgentScanner(scanner)
	orch.SetDiscoveredAgentRepo(repo_sqlite.NewDiscoveredAgentRepo(repo))
	services.WithPlanFileRepo(repo_sqlite.NewPlanFileRepo(repo))(orch)
	services.WithUsageRepo(repo_sqlite.NewUsageRepo(repo))(orch) // tokens and cost per call, GET /api/usage

	registerPersistedProviders(runCtx, providerConfigRepo, orch)

	rt.goRun(func() {
		if err := httpapi.StartServerWith(runCtx, orch, rt.Brain, cfg.ListenAddr, httpapi.Extras{
			Activity:   rt.Activity,
			LogHub:     logHub,
			MCPAddr:    cfg.MCPAddr,
			Workspaces: workspacePolicy,
			Gateway:    gatewayHandler(discoverySvc, rt.Brain, orch, workspacePolicy),
		}); err != nil {
			log.Printf("httpapi: %v", err)
			rt.fail(fmt.Errorf("http api: %w", err))
		}
	})
	rt.goRun(func() {
		if err := mcp.StartMCPServerWithWorkspaces(runCtx, orch, rt.Brain, cfg.MCPAddr, workspacePolicy); err != nil {
			log.Printf("mcp: %v", err)
			rt.fail(fmt.Errorf("mcp server: %w", err))
		}
	})
	rt.goRun(func() { rt.scanLoop(runCtx) })
	return rt, nil
}

// configureWorkspaces builds the workspace policy and the file writer confined to it.
// Without configured roots the policy is nil and the writer is unconfined.
func configureWorkspaces(cfg Config) (ports.WorkspacePolicy, ports.FileWriter, error) {
	if len(cfg.WorkspaceRoots) == 0 {
		return nil, fs_writer.New(), nil
	}
	manager, err := fs_workspace.New(cfg.WorkspaceRoots)
	if err != nil {
		return nil, nil, fmt.Errorf("bootstrap: configure workspaces: %w", err)
	}
	confinedWriter, err := newConfinedWriter(cfg.WorkspaceRoots)
	if err != nil {
		return nil, nil, fmt.Errorf("bootstrap: configure workspace writer: %w", err)
	}
	return manager, confinedWriter, nil
}

// registerPersistedProviders registers every persisted, enabled provider; failures are logged.
func registerPersistedProviders(ctx context.Context, store ports.ProviderConfigRepository, orch *services.OrchestratorService) {
	cfgs, err := store.ListProviderConfigs(ctx)
	if err != nil {
		log.Printf("startup: list provider configs: %v", err)
		return
	}
	for _, pc := range cfgs {
		if !pc.Enabled {
			continue
		}
		if err := orch.RegisterCloudProvider(pc); err != nil {
			log.Printf("startup: register persisted provider %q: %v", pc.Name, err)
		}
	}
}

// goRun starts fn in a goroutine that Close waits for.
func (r *Runtime) goRun(fn func()) { r.wg.Go(fn) }

// fail records the first server failure; later ones are dropped.
func (r *Runtime) fail(err error) {
	select {
	case r.failed <- err:
	default:
	}
}

// Failed delivers the error of a server that stopped without being asked to
// (the REST API or MCP listener could not bind or died). It never fires for a
// normal shutdown.
func (r *Runtime) Failed() <-chan error { return r.failed }

// scanLoop performs an immediate provider scan, then repeats it every
// Config.ScanInterval until ctx is cancelled.
func (r *Runtime) scanLoop(ctx context.Context) {
	if _, err := r.Orchestrator.TriggerScan(ctx); err != nil {
		log.Printf("startup: initial scan: %v", err)
	}
	ticker := time.NewTicker(r.Config.ScanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if results, err := r.Orchestrator.TriggerScan(ctx); err != nil {
				log.Printf("discovery: scan error: %v", err)
			} else {
				log.Printf("discovery: found %d providers", len(results))
			}
		case <-ctx.Done():
			return
		}
	}
}

// Close stops the servers and background loops, then the services, then closes
// the database, in that order. It is safe to call more than once.
func (r *Runtime) Close() {
	r.closeOnce.Do(func() {
		r.cancel()
		r.wg.Wait()
		if r.Watcher != nil {
			_ = r.Watcher.Close()
		}
		r.Activity.Stop()
		r.Orchestrator.Stop()
		_ = r.repo.Close()
	})
}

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
