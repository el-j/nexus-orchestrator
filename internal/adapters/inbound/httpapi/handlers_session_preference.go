package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"nexus-orchestrator/internal/core/domain"

	"github.com/go-chi/chi/v5"
)

// handleSetAISessionPreference answers PATCH /api/ai-sessions/{id}: it chooses the provider and model that
// do the session's work. A provider that is not registered is the caller's mistake (400).
func (s *Server) handleSetAISessionPreference(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body sessionPreferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	session, err := s.orch.SetAISessionPreference(r.Context(), id, body.PreferredProvider, body.PreferredModel)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, session)
	case errors.Is(err, domain.ErrNotFound):
		writeJSONError(w, "ai session not found", http.StatusNotFound)
	case errors.Is(err, domain.ErrInvalidRequest):
		writeJSONError(w, err.Error(), http.StatusBadRequest)
	default:
		log.Printf("httpapi: set ai session preference %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
	}
}
