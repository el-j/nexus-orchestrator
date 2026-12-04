//go:build e2e

package e2e_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/adapters/outbound/llm_openaicompat"
)

func TestLiveProvider(t *testing.T) {
	baseURL := os.Getenv("NEXUS_MODEL_LIVE_URL")
	if baseURL == "" {
		t.Skip("set NEXUS_MODEL_LIVE_URL to test a running model service")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	provider := llm_openaicompat.NewAdapter("Nexus Local", baseURL, "", "nexus-local")
	models, err := provider.GetAvailableModels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0] != "nexus-local" {
		t.Fatalf("unexpected models: %v", models)
	}
	response, err := provider.GenerateCode(ctx, "Reply in one short sentence: say hello.")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(response) == "" {
		t.Fatal("model returned an empty response")
	}
}
