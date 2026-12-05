package llm_lmstudio

import (
	"context"
	"log"

	"nexus-orchestrator/internal/adapters/outbound/lmstudioapi"
)

type modelSnapshot struct {
	active       string
	available    string
	contextLimit int
}

// fetchModelInfo prefers native loaded-instance information over OpenAI's model list.
func (a *Adapter) fetchModelInfo(ctx context.Context) (modelSnapshot, bool) {
	models, nativeErr := lmstudioapi.ListModels(ctx, a.httpClient, a.nativeBase)
	if nativeErr == nil {
		var info modelSnapshot
		for _, model := range models {
			if info.available == "" {
				info.available = model.ID
			}
			if info.active == "" && len(model.Instances) > 0 {
				info.active = model.Instances[0].ID
				if model.Instances[0].ContextLength > 0 {
					info.contextLimit = model.Instances[0].ContextLength
				}
			}
		}
		return info, true
	}
	available, err := a.GetAvailableModels(ctx)
	if err != nil {
		log.Printf("lmstudio: model discovery failed: native: %v; compatible: %v", nativeErr, err)
		return modelSnapshot{}, false
	}
	log.Printf("lmstudio: native model discovery unavailable; loaded model is unknown: %v", nativeErr)
	var info modelSnapshot
	if len(available) > 0 {
		info.available = available[0]
	}
	return info, true
}
