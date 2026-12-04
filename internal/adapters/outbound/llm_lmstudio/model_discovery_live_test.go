package llm_lmstudio

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestNativeDiscoveryRealLMStudio(t *testing.T) {
	base := os.Getenv("NEXUS_TEST_LMSTUDIO_URL")
	if base == "" {
		t.Skip("set NEXUS_TEST_LMSTUDIO_URL for real LM Studio discovery")
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(strings.TrimSuffix(base, "/v1") + "/api/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("native model discovery: HTTP %d", resp.StatusCode)
	}
	var result struct {
		Models *[]struct {
			Type      string `json:"type"`
			Instances []struct {
				ID     string `json:"id"`
				Config struct {
					ContextLength int `json:"context_length"`
				} `json:"config"`
			} `json:"loaded_instances"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Models == nil {
		t.Fatal("native response has no models array")
	}
	var want string
	var contextLimit int
	for _, model := range *result.Models {
		if model.Type == "llm" && len(model.Instances) > 0 {
			want = model.Instances[0].ID
			contextLimit = model.Instances[0].Config.ContextLength
			break
		}
	}
	a := NewLMStudioAdapter(base)
	if got := a.ActiveModel(); got != want {
		t.Errorf("active model = %q, want %q", got, want)
	}
	if got := a.ContextLimit(context.Background()); got != contextLimit {
		t.Errorf("context limit = %d, want %d", got, contextLimit)
	}
}

func TestGenerationRealLMStudio(t *testing.T) {
	base := os.Getenv("NEXUS_TEST_LMSTUDIO_URL")
	if base == "" || os.Getenv("NEXUS_TEST_LMSTUDIO_GENERATE") != "1" {
		t.Skip("set NEXUS_TEST_LMSTUDIO_URL and NEXUS_TEST_LMSTUDIO_GENERATE=1 for live generation")
	}
	a := NewLMStudioAdapter(base)
	if model := a.ActiveModel(); model == "" {
		t.Fatal("no loaded model available for generation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	response, err := a.GenerateCode(ctx, "Hello")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(response) == "" {
		t.Fatal("model returned an empty response")
	}
}
