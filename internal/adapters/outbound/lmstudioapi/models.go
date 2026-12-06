// Package lmstudioapi reads LM Studio's native model metadata.
package lmstudioapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Instance describes a loaded LLM instance.
type Instance struct {
	ID            string
	ContextLength int
}

// Model describes an available LLM and its loaded instances.
type Model struct {
	ID        string
	Instances []Instance
}

// ListModels reads native v1 model metadata, falling back to the legacy v0 list.
func ListModels(ctx context.Context, client *http.Client, base string) ([]Model, error) {
	var modern struct {
		Models *[]struct {
			Type      string `json:"type"`
			Key       string `json:"key"`
			Instances []struct {
				ID     string `json:"id"`
				Config struct {
					ContextLength int `json:"context_length"`
				} `json:"config"`
			} `json:"loaded_instances"`
		} `json:"models"`
	}
	modernErr := getJSON(ctx, client, base+"/api/v1/models", &modern)
	if modernErr == nil && modern.Models != nil {
		models := make([]Model, 0, len(*modern.Models))
		for _, m := range *modern.Models {
			if m.Type != "llm" || m.Key == "" {
				continue
			}
			model := Model{ID: m.Key}
			for _, instance := range m.Instances {
				if instance.ID != "" {
					model.Instances = append(model.Instances, Instance{ID: instance.ID, ContextLength: instance.Config.ContextLength})
				}
			}
			models = append(models, model)
		}
		return models, nil
	}
	if modernErr == nil {
		modernErr = fmt.Errorf("lmstudioapi: v1 response has no models array")
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("lmstudioapi: list models: %w", ctx.Err())
	}
	var legacy struct {
		Data *[]struct {
			ID    string `json:"id"`
			Type  string `json:"type"`
			State string `json:"state"`
		} `json:"data"`
	}
	legacyErr := getJSON(ctx, client, base+"/api/v0/models", &legacy)
	if legacyErr == nil && legacy.Data != nil {
		models := make([]Model, 0, len(*legacy.Data))
		for _, m := range *legacy.Data {
			if (m.Type != "llm" && m.Type != "vlm") || m.ID == "" {
				continue
			}
			model := Model{ID: m.ID}
			if m.State == "loaded" {
				model.Instances = []Instance{{ID: m.ID}}
			}
			models = append(models, model)
		}
		return models, nil
	}
	if legacyErr == nil {
		legacyErr = fmt.Errorf("lmstudioapi: v0 response has no data array")
	}
	return nil, fmt.Errorf("lmstudioapi: native model lists unavailable (v1: %w, v0: %w)", modernErr, legacyErr)
}

// getJSON reads one bounded native metadata response.
func getJSON(ctx context.Context, client *http.Client, url string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("lmstudioapi: request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("lmstudioapi: request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("lmstudioapi: unexpected status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 10<<20)).Decode(result); err != nil {
		return fmt.Errorf("lmstudioapi: decode response: %w", err)
	}
	return nil
}
