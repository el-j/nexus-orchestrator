package bootstrap_test

import (
	"context"
	"errors"
	"testing"

	"nexus-orchestrator/internal/adapters/outbound/cmd_runner"
	"nexus-orchestrator/internal/bootstrap"
)

func TestVerifyAllowConfigFromEnvironment(t *testing.T) {
	t.Setenv("NEXUS_VERIFY_ALLOW", "go, npm ,,make")
	cfg := bootstrap.ConfigFromEnv()
	if len(cfg.VerifyAllow) != 3 || cfg.VerifyAllow[0] != "go" || cfg.VerifyAllow[1] != "npm" || cfg.VerifyAllow[2] != "make" {
		t.Fatalf("VerifyAllow = %q", cfg.VerifyAllow)
	}
	t.Setenv("NEXUS_VERIFY_ALLOW", "")
	if cfg := bootstrap.ConfigFromEnv(); cfg.VerifyAllow != nil {
		t.Errorf("unset or empty means no restriction, got %q", cfg.VerifyAllow)
	}
}

func TestCommandRunnerIsScopedOnlyWhenAnAllowListIsConfigured(t *testing.T) {
	if _, ok := bootstrap.CommandRunner(bootstrap.Config{}).(*cmd_runner.Runner); !ok {
		t.Error("without an allow-list the plain runner is used")
	}
	scoped := bootstrap.CommandRunner(bootstrap.Config{VerifyAllow: []string{"go"}})
	if _, err := scoped.Run(context.Background(), t.TempDir(), "rm -rf x"); !errors.Is(err, cmd_runner.ErrCommandNotAllowed) {
		t.Errorf("err = %v, want the scope to refuse", err)
	}
}
