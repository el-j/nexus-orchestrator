package bootstrap_test

import (
	"context"
	"database/sql"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/inbound/httpapi"
	"nexus-orchestrator/internal/adapters/outbound/repo_sqlite"
	"nexus-orchestrator/internal/bootstrap"
	"nexus-orchestrator/internal/core/domain"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
}

func TestConfigFromEnv(t *testing.T) {
	for _, k := range []string{"NEXUS_DB_PATH", "NEXUS_LISTEN_ADDR", "NEXUS_MCP_ADDR", "NEXUS_SCAN_INTERVAL", "NEXUS_IDEMPOTENCY_RETENTION"} {
		t.Setenv(k, "")
	}
	isolate(t)
	t.Chdir(t.TempDir())
	d := bootstrap.ConfigFromEnv()
	if d.DBPath != bootstrap.DefaultDBPath() || d.ListenAddr != "127.0.0.1:63987" || d.MCPAddr != "127.0.0.1:63988" || d.ScanInterval != 30*time.Second || d.IdempotencyRetention != 7*24*time.Hour {
		t.Errorf("defaults: %+v", d)
	}
	t.Setenv("NEXUS_DB_PATH", "/tmp/x.db")
	t.Setenv("NEXUS_LISTEN_ADDR", "0.0.0.0:8080")
	t.Setenv("NEXUS_MCP_ADDR", "0.0.0.0:8081")
	t.Setenv("NEXUS_IDEMPOTENCY_RETENTION", "48h")
	retentionOnly := bootstrap.ConfigFromEnv()
	if retentionOnly.IdempotencyRetention != 48*time.Hour || retentionOnly.ScanInterval != 30*time.Second {
		t.Errorf("retention without custom scan interval: %+v", retentionOnly)
	}
	t.Setenv("NEXUS_SCAN_INTERVAL", "15s")
	c := bootstrap.ConfigFromEnv()
	if c.DBPath != "/tmp/x.db" || c.ListenAddr != "0.0.0.0:8080" || c.MCPAddr != "0.0.0.0:8081" || c.ScanInterval != 15*time.Second || c.IdempotencyRetention != 48*time.Hour {
		t.Errorf("custom: %+v", c)
	}
}

func TestConfigFromEnv_IdempotencyRetentionFallsBackWhenInvalid(t *testing.T) {
	for _, value := range []string{"0s", "-5s", "garbage"} {
		t.Setenv("NEXUS_IDEMPOTENCY_RETENTION", value)
		if got := bootstrap.ConfigFromEnv().IdempotencyRetention; got != 7*24*time.Hour {
			t.Errorf("NEXUS_IDEMPOTENCY_RETENTION=%q: %v, want 7-day default", value, got)
		}
	}
}

// time.NewTicker panics on a non-positive interval; these must be ignored.
func TestConfigFromEnv_IgnoresNonPositiveOrInvalidScanInterval(t *testing.T) {
	for _, v := range []string{"0s", "-5s", "garbage"} {
		t.Setenv("NEXUS_SCAN_INTERVAL", v)
		if got := bootstrap.ConfigFromEnv().ScanInterval; got != 30*time.Second {
			t.Errorf("NEXUS_SCAN_INTERVAL=%q: %v, want the 30s default", v, got)
		}
	}
}

func TestFormatBanner(t *testing.T) {
	b := bootstrap.FormatBanner("v1 — ready", "127.0.0.1:1", "127.0.0.1:2")
	for _, want := range []string{"v1 — ready", "http://127.0.0.1:1/ui", "http://127.0.0.1:1/api/howto", "http://127.0.0.1:2/mcp"} {
		if !strings.Contains(b, want) {
			t.Errorf("banner missing %q", want)
		}
	}
}

func TestStart_WiresServersLoadsPersistedProvidersAndClosesCleanly(t *testing.T) {
	isolate(t)
	cfg := bootstrap.Config{
		DBPath: filepath.Join(t.TempDir(), "rt.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t),
		ScanInterval: 20 * time.Millisecond,
	}
	// Pre-seed state Start must pick up.
	seed, err := repo_sqlite.New(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pcr := repo_sqlite.NewProviderConfigRepo(seed)
	for _, pc := range []domain.ProviderConfig{
		{ID: "a", Name: "seeded", Kind: domain.ProviderKindOllama, BaseURL: "http://127.0.0.1:1", Enabled: true},
		{ID: "b", Name: "off", Kind: domain.ProviderKindOllama, Enabled: false},
		{ID: "c", Name: "broken", Kind: domain.ProviderKindAnthropic, Enabled: true}, // no API key: rejected, logged
	} {
		if err := pcr.SaveProviderConfig(ctx, pc); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo_sqlite.NewRuntimeConfigRepo(seed).SaveRuntimeConfig(ctx, domain.RuntimeConfig{QueueCap: 5}); err != nil {
		t.Fatal(err)
	}
	seed.Close()

	rt, err := bootstrap.Start(ctx, cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if rt.Orchestrator == nil || rt.Brain == nil || rt.Activity == nil {
		t.Fatalf("services not wired: %+v", rt)
	}

	// Both servers start in their own goroutines; wait for each instead of assuming the order.
	for name, url := range map[string]string{
		"REST API":   "http://" + cfg.ListenAddr + "/api/health",
		"MCP server": "http://" + cfg.MCPAddr + "/health",
	} {
		deadline := time.Now().Add(10 * time.Second)
		for {
			resp, err := http.Get(url)
			if err == nil {
				resp.Body.Close()
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s never came up: %v", name, err)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	// The OpenAI-compatible gateway is served on the REST port and lists the daemon's models.
	if resp, err := http.Get("http://" + cfg.ListenAddr + "/v1/models"); err != nil {
		t.Errorf("GET /v1/models: %v", err)
	} else {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"coder"`) {
			t.Errorf("GET /v1/models: HTTP %d %s", resp.StatusCode, body)
		}
	}
	providers, _ := rt.Orchestrator.GetProviders()
	names := map[string]bool{}
	for _, p := range providers {
		names[p.Name] = true
	}
	if !names["Ollama"] || len(providers) < 3 {
		t.Errorf("default plus persisted providers expected, got %v", names)
	}
	if rc, _ := rt.Orchestrator.GetRuntimeConfig(ctx); rc.QueueCap != 5 {
		t.Errorf("persisted queue cap not applied: %d", rc.QueueCap)
	}

	rt.Close()
	rt.Close() // idempotent
	if resp, err := http.Get("http://" + cfg.ListenAddr + "/api/health"); err == nil {
		resp.Body.Close()
		t.Error("REST API still answering after Close")
	}
}

func TestStart_StopsWhenTheParentContextIsCancelled(t *testing.T) {
	isolate(t)
	ctx, cancel := context.WithCancel(context.Background())
	cfg := bootstrap.Config{DBPath: filepath.Join(t.TempDir(), "p.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t)}
	rt, err := bootstrap.Start(ctx, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	done := make(chan struct{})
	go func() { rt.Close(); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Close did not return after the parent context was cancelled")
	}
}

func TestStart_FailsWhenTheDatabaseCannotBeOpened(t *testing.T) {
	isolate(t)
	cfg := bootstrap.Config{DBPath: filepath.Join(t.TempDir(), "no", "such", "dir", "x.db")}
	rt, err := bootstrap.Start(context.Background(), cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "open database") || rt != nil {
		t.Errorf("got %v %v", rt, err)
	}
}

// A listener that cannot bind must surface through Failed, not just a log line.
func TestStart_ReportsAServerThatCannotBind(t *testing.T) {
	isolate(t)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	cfg := bootstrap.Config{
		DBPath: filepath.Join(t.TempDir(), "busy.db"), ListenAddr: taken.Addr().String(), MCPAddr: freeAddr(t),
		ScanInterval: time.Hour,
	}
	rt, err := bootstrap.Start(context.Background(), cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()

	select {
	case err := <-rt.Failed():
		if err == nil || !strings.Contains(err.Error(), "http api") {
			t.Errorf("Failed() = %v, want an http api error", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a busy port was not reported")
	}
}

// Failed stays quiet through a normal shutdown, and only the first failure is kept.
func TestStart_FailedIsQuietOnNormalShutdown(t *testing.T) {
	isolate(t)
	cfg := bootstrap.Config{
		DBPath: filepath.Join(t.TempDir(), "quiet.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t),
		ScanInterval: time.Hour,
	}
	rt, err := bootstrap.Start(context.Background(), cfg, httpapi.NewLogHubWithWriter(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	rt.Close()
	select {
	case err := <-rt.Failed():
		t.Errorf("unexpected failure after a clean close: %v", err)
	default:
	}
}

// A desktop app started from Finder has "/" as its working directory, where a relative
// "nexus.db" cannot be created. The default is one database in the user's home instead, and it
// is created on demand.
func TestDefaultDBPath_IsOneSharedFileInTheHomeDirectory(t *testing.T) {
	isolate(t)
	t.Setenv("NEXUS_DB_PATH", "")
	t.Chdir(t.TempDir())
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".nexus", "nexus.db")
	if got := bootstrap.DefaultDBPath(); got != want {
		t.Fatalf("DefaultDBPath = %q, want %q", got, want)
	}
	rt, err := bootstrap.Start(context.Background(), bootstrap.Config{ListenAddr: freeAddr(t), MCPAddr: freeAddr(t)}, nil)
	if err != nil {
		t.Fatalf("Start with the default database: %v", err)
	}
	defer rt.Close()
	if _, err := os.Stat(want); err != nil {
		t.Errorf("database not created at the default path: %v", err)
	}
}

// Whoever already has a nexus.db in the working directory and no shared one keeps using it.
func TestDefaultDBPath_KeepsAnExistingDatabaseInTheWorkingDirectory(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("nexus.db", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := bootstrap.DefaultDBPath(); got != "nexus.db" {
		t.Errorf("DefaultDBPath = %q, want the legacy nexus.db", got)
	}
	// Once the shared database exists it wins.
	home, _ := os.UserHomeDir()
	_ = os.MkdirAll(filepath.Join(home, ".nexus"), 0o700)
	_ = os.WriteFile(filepath.Join(home, ".nexus", "nexus.db"), nil, 0o600)
	if got := bootstrap.DefaultDBPath(); got != filepath.Join(home, ".nexus", "nexus.db") {
		t.Errorf("DefaultDBPath = %q, want the shared database", got)
	}
}

// An agent that edited the database by hand must not leave rows the daemon cannot use.
func TestStart_RepairsTaskRowsWrittenByAnotherTool(t *testing.T) {
	isolate(t)
	cfg := bootstrap.Config{DBPath: filepath.Join(t.TempDir(), "r.db"), ListenAddr: freeAddr(t), MCPAddr: freeAddr(t)}
	seed, err := repo_sqlite.New(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := seed.Save(ctx, domain.Task{ID: "t1", ProjectPath: "/p", TargetFile: "f", Instruction: "i", Status: domain.StatusQueued, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	seed.Close()
	raw, err := sql.Open("sqlite3", cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`UPDATE tasks SET status = 'IN_PROGRESS', updated_at = '2026-10-15 12:25:52'`); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	rt, err := bootstrap.Start(ctx, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	rt.Close()

	check, err := sql.Open("sqlite3", cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var status, kind string
	if err := check.QueryRow(`SELECT status, typeof(updated_at) FROM tasks WHERE id = 't1'`).Scan(&status, &kind); err != nil {
		t.Fatal(err)
	}
	// The repaired task is then handled like any other (here: no provider is reachable).
	if status == "IN_PROGRESS" || kind != "integer" {
		t.Errorf("row after start: status %q, updated_at %s; want a daemon status and an integer time", status, kind)
	}
}

func TestRuntime_WithEmbeddingEnv(t *testing.T) {
	t.Setenv("NEXUS_EMBEDDING_URL", "http://localhost:11434")
	t.Setenv("NEXUS_EMBEDDING_MODEL", "nomic-embed-text")
	ctx := context.Background()
	dir := t.TempDir()
	cfg := bootstrap.Config{
		DBPath:       filepath.Join(dir, "nexus.db"),
		ListenAddr:   "127.0.0.1:0",
		MCPAddr:      "127.0.0.1:0",
		ScanInterval: 10 * time.Minute,
	}
	rt, err := bootstrap.Start(ctx, cfg, nil)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer rt.Close()
	if rt.Brain == nil {
		t.Fatal("expected Brain to be wired")
	}
}
