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
	models, modernErr := listModern(ctx, client, base)
	if modernErr == nil {
		return models, nil
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("lmstudioapi: list models: %w", ctx.Err())
	}
	models, legacyErr := listLegacy(ctx, client, base)
	if legacyErr == nil {
		return models, nil
	}
	return nil, fmt.Errorf("lmstudioapi: native model lists unavailable (v1: %w, v0: %w)", modernErr, legacyErr)
}

// listModern reads the v1 list: the language models and the instances loaded of each.
func listModern(ctx context.Context, client *http.Client, base string) ([]Model, error) {
	var reply struct {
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
	if err := getJSON(ctx, client, base+"/api/v1/models", &reply); err != nil {
		return nil, err
	}
	if reply.Models == nil {
		return nil, fmt.Errorf("lmstudioapi: v1 response has no models array")
	}
	models := make([]Model, 0, len(*reply.Models))
	for _, m := range *reply.Models {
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

// listLegacy reads the v0 list, where a model is loaded when its state says so.
func listLegacy(ctx context.Context, client *http.Client, base string) ([]Model, error) {
	var reply struct {
		Data *[]struct {
			ID    string `json:"id"`
			Type  string `json:"type"`
			State string `json:"state"`
		} `json:"data"`
	}
	if err := getJSON(ctx, client, base+"/api/v0/models", &reply); err != nil {
		return nil, err
	}
	if reply.Data == nil {
		return nil, fmt.Errorf("lmstudioapi: v0 response has no data array")
	}
	models := make([]Model, 0, len(*reply.Data))
	for _, m := range *reply.Data {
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

// getJSON reads one bounded native metadata response.
func getJSON(ctx context.Context, client *http.Client, url string, result any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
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
