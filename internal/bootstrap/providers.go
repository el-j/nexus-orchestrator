// Package bootstrap provides shared provider construction logic used by
// all nexus entry points (Wails GUI, daemon, CLI).
package bootstrap

import (
	"fmt"
	"os"
	"strings"

	"nexus-orchestrator/internal/adapters/outbound/llm_anthropic"
	"nexus-orchestrator/internal/adapters/outbound/llm_cli"
	"nexus-orchestrator/internal/adapters/outbound/llm_gemini"
	"nexus-orchestrator/internal/adapters/outbound/llm_lmstudio"
	"nexus-orchestrator/internal/adapters/outbound/llm_ollama"
	"nexus-orchestrator/internal/adapters/outbound/llm_openaicompat"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// defaultOpenAIBaseURL is used for OpenAI-compatible configs without a base URL.
const defaultOpenAIBaseURL = "https://api.openai.com/v1"

// BuildProviders constructs all default LLM provider clients from environment variables.
// Local providers are always included; cloud providers require env-var API keys.
func BuildProviders() []ports.LLMClient {
	lmStudioURL := os.Getenv("NEXUS_LMSTUDIO_URL")
	if lmStudioURL == "" {
		lmStudioURL = llm_lmstudio.DefaultBaseURL
	}
	ollamaURL := os.Getenv("NEXUS_OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = llm_ollama.DefaultBaseURL
	}
	providers := []ports.LLMClient{
		llm_lmstudio.NewLMStudioAdapter(lmStudioURL),
		llm_ollama.NewOllamaAdapter(ollamaURL, "codellama"),
	}
	if key := os.Getenv("NEXUS_OPENAI_API_KEY"); key != "" {
		model := os.Getenv("NEXUS_OPENAI_MODEL")
		if model == "" {
			model = "gpt-4o-mini"
		}
		providers = append(providers, llm_openaicompat.NewAdapter("OpenAI", "https://api.openai.com/v1", key, model))
	}
	if token := os.Getenv("NEXUS_GITHUBCOPILOT_TOKEN"); token != "" {
		model := os.Getenv("NEXUS_GITHUBCOPILOT_MODEL")
		if model == "" {
			model = "gpt-4o"
		}
		providers = append(providers, llm_openaicompat.NewAdapter("GitHub Copilot", "https://api.githubcopilot.com", token, model))
	}
	if key := os.Getenv("NEXUS_ANTHROPIC_API_KEY"); key != "" {
		model := os.Getenv("NEXUS_ANTHROPIC_MODEL")
		if model == "" {
			model = "claude-3-5-sonnet-20241022"
		}
		providers = append(providers, llm_anthropic.NewAdapter(key, model))
	}
	geminiKey := os.Getenv("NEXUS_GEMINI_API_KEY")
	if geminiKey == "" {
		geminiKey = os.Getenv("GEMINI_API_KEY")
	}
	if geminiKey != "" {
		model := os.Getenv("NEXUS_GEMINI_MODEL")
		if model == "" {
			model = os.Getenv("GEMINI_MODEL")
		}
		if model == "" {
			model = "gemini-2.5-pro"
		}
		providers = append(providers, llm_gemini.NewAdapter(geminiKey, model))
	}
	antigravityURL := os.Getenv("NEXUS_ANTIGRAVITY_URL")
	if antigravityURL == "" {
		antigravityURL = "http://127.0.0.1:4315/v1"
	}
	providers = append(providers, llm_openaicompat.NewAdapter("Antigravity", antigravityURL, "", ""))
	return providers
}

// BuildProviderFromConfig constructs a single LLMClient from a ProviderConfig record.
// Injected into OrchestratorService to keep the services package free of adapter imports.
func BuildProviderFromConfig(cfg domain.ProviderConfig) (ports.LLMClient, error) {
	switch cfg.Kind {
	case domain.ProviderKindLMStudio:
		return llm_lmstudio.NewLMStudioAdapter(orDefault(cfg.BaseURL, llm_lmstudio.DefaultBaseURL)), nil
	case domain.ProviderKindOllama:
		return llm_ollama.NewOllamaAdapter(orDefault(cfg.BaseURL, llm_ollama.DefaultBaseURL), cfg.Model), nil
	case domain.ProviderKindOpenAICompat:
		// An unset endpoint means OpenAI itself.
		return llm_openaicompat.NewAdapter(cfg.Name, orDefault(strings.TrimSpace(cfg.BaseURL), defaultOpenAIBaseURL), cfg.APIKey, cfg.Model), nil
	case domain.ProviderKindAnthropic:
		if err := requireKey(cfg, "anthropic"); err != nil {
			return nil, err
		}
		return llm_anthropic.NewAdapter(cfg.APIKey, cfg.Model), nil
	case domain.ProviderKindGemini:
		if err := requireKey(cfg, "gemini"); err != nil {
			return nil, err
		}
		return llm_gemini.NewAdapter(cfg.APIKey, cfg.Model, cfg.BaseURL), nil
	case domain.ProviderKindCLI:
		// BaseURL holds the command line, e.g. "claude -p": a logged-in subscription CLI.
		a, err := llm_cli.NewAdapter(cfg.Name, cfg.BaseURL, cfg.Model)
		if err != nil {
			return nil, err // not "return a, err": that would be a non-nil interface around a nil pointer
		}
		return a, nil
	case domain.ProviderKindDesktopApp, domain.ProviderKindLocalAI, domain.ProviderKindVLLM, domain.ProviderKindTextGenUI:
		return llm_openaicompat.NewAdapter(cfg.Name, v1BaseURL(cfg.BaseURL), cfg.APIKey, cfg.Model), nil
	default:
		return nil, fmt.Errorf("unknown provider kind: %q", cfg.Kind)
	}
}

// orDefault returns v, or def when v is empty.
func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// requireKey fails for a hosted provider that has no API key.
func requireKey(cfg domain.ProviderConfig, kind string) error {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return fmt.Errorf("provider %q (%s): apiKey is required", cfg.Name, kind)
	}
	return nil
}

// v1BaseURL is the OpenAI-style endpoint of a local server: the default when unset, else the URL ending in /v1.
func v1BaseURL(raw string) string {
	switch {
	case raw == "":
		return "http://127.0.0.1:4315/v1"
	case strings.HasSuffix(raw, "/v1"):
		return raw
	}
	return strings.TrimRight(raw, "/") + "/v1"
}
