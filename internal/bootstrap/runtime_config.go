package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

// Config holds the startup parameters shared by every nexus entry point.
type Config struct {
	DBPath               string           // SQLite file (NEXUS_DB_PATH)
	ListenAddr           string           // REST API address (NEXUS_LISTEN_ADDR)
	MCPAddr              string           // MCP server address (NEXUS_MCP_ADDR)
	ScanInterval         time.Duration    // provider re-scan period (NEXUS_SCAN_INTERVAL)
	IdempotencyRetention time.Duration    // idempotency key lifetime (NEXUS_IDEMPOTENCY_RETENTION)
	WorkspaceRoots       []string         // allowed workspace roots (NEXUS_WORKSPACE_ROOTS)
	Proxy                string           // optional reverse proxy (NEXUS_PROXY): "" (off), "auto" or a port number
	VerifyAllow          []string         // programs a verification command may start with (NEXUS_VERIFY_ALLOW); empty means no restriction
	Build                domain.BuildInfo // which build is running, reported by the capability endpoint; set from linker flags
}

// ConfigFromEnv reads the configuration from the environment. A scan interval
// that does not parse or is not positive falls back to the default (a
// non-positive interval would panic time.NewTicker).
func ConfigFromEnv() Config {
	cfg := Config{
		DBPath:               os.Getenv("NEXUS_DB_PATH"),
		ListenAddr:           os.Getenv("NEXUS_LISTEN_ADDR"),
		MCPAddr:              os.Getenv("NEXUS_MCP_ADDR"),
		Proxy:                strings.TrimSpace(os.Getenv("NEXUS_PROXY")),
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
	for _, program := range strings.Split(os.Getenv("NEXUS_VERIFY_ALLOW"), ",") {
		if program = strings.TrimSpace(program); program != "" {
			cfg.VerifyAllow = append(cfg.VerifyAllow, program)
		}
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
