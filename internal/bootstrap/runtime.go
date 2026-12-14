package bootstrap

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/inbound/mcp"
	"nexus-orchestrator/internal/adapters/outbound/cmd_runner"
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

// Runtime is a fully wired nexus process: the orchestration services plus the
// REST and MCP servers, background scanners and the workspace watcher. It is the
// single composition root shared by the desktop app and the headless daemon.
type Runtime struct {
	Config       Config
	Orchestrator *services.OrchestratorService
	Brain        *services.BrainServiceImpl
	Activity     *services.ActivityService
	// Capabilities reports the build, API version, auth mode and capabilities of this daemon.
	Capabilities *services.CapabilityService
	// Watcher is nil when the filesystem watcher could not be created.
	Watcher *fs_watcher.Watcher
	// ProxyURL is where the optional reverse proxy (Config.Proxy) answers, "" when it is off. ProxyNote says
	// why it is not on port 80 when "auto" had to take another port.
	ProxyURL, ProxyNote string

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
		services.WithCommandRunner(CommandRunner(cfg)), services.WithBrain(brain),
		services.WithIdempotencyRetention(cfg.IdempotencyRetention), services.WithWorkspaces(workspacePolicy))
	orch.WithProviderFactory(BuildProviderFromConfig)
	rt.Orchestrator = orch
	rt.Capabilities = services.NewCapabilityService(cfg.Build, orch, workspacePolicy, brain != nil)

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

	rt.watchWorkspace()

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

	if err := rt.startProxy(runCtx); err != nil {
		rt.Close()
		return nil, err
	}

	rt.goRun(func() {
		if err := httpapi.StartServerWith(runCtx, orch, rt.Brain, cfg.ListenAddr, httpapi.Extras{
			Activity:     rt.Activity,
			LogHub:       logHub,
			MCPAddr:      cfg.MCPAddr,
			ProxyURL:     rt.ProxyURL,
			Workspaces:   workspacePolicy,
			Capabilities: rt.Capabilities,
			Gateway:      gatewayHandler(discoverySvc, rt.Brain, orch, workspacePolicy),
		}); err != nil {
			log.Printf("httpapi: %v", err)
			rt.fail(fmt.Errorf("http api: %w", err))
		}
	})
	rt.goRun(func() {
		if err := mcp.StartMCPServerWithCapabilities(runCtx, orch, rt.Brain, cfg.MCPAddr, workspacePolicy, rt.Capabilities); err != nil {
			log.Printf("mcp: %v", err)
			rt.fail(fmt.Errorf("mcp server: %w", err))
		}
	})
	rt.goRun(func() { rt.scanLoop(runCtx) })
	return rt, nil
}

// watchWorkspace starts the real-time workspace change invalidation: it watches the working directory
// when that is a project. Failures are logged; the daemon runs without a watcher.
func (r *Runtime) watchWorkspace() {
	if w, err := newWatcher(fs_watcher.WithBrain(r.Brain)); err != nil {
		log.Printf("startup: create fs watcher: %v", err)
	} else {
		r.Watcher = w
		if cwd, err := os.Getwd(); err == nil && isProjectDir(cwd) {
			if err := w.Watch(cwd); err != nil {
				log.Printf("startup: watch workspace %s: %v", cwd, err)
			} else {
				log.Printf("startup: watching workspace %s for changes", cwd)
			}
		}
	}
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

// CommandRunner returns the runner for verification commands: the plain shell runner, or, when
// NEXUS_VERIFY_ALLOW names programs, one that refuses every command outside that scope.
func CommandRunner(cfg Config) ports.CommandRunner {
	plain := cmd_runner.New()
	if len(cfg.VerifyAllow) == 0 {
		return plain
	}
	return cmd_runner.NewScoped(plain, cfg.VerifyAllow)
}
