package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"nexus-orchestrator/internal/core/domain"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// handleListKnowledge lists the stored entries of a project, optionally of one kind.
func (s *Server) handleListKnowledge(w http.ResponseWriter, r *http.Request) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return
	}

	projectPath := r.URL.Query().Get("projectPath")
	if projectPath == "" {
		writeJSONError(w, "projectPath query parameter is required", http.StatusBadRequest)
		return
	}
	kind := r.URL.Query().Get("kind")

	entries, err := s.brain.ListKnowledge(r.Context(), projectPath, kind)
	if err != nil {
		writeJSONError(w, fmt.Errorf("httpapi: brain: list-knowledge: %w", err).Error(), http.StatusInternalServerError)
		return
	}

	if entries == nil {
		entries = []domain.ProjectKnowledge{}
	}
	writeJSON(w, http.StatusOK, entries)
}

// handleDeleteKnowledge removes one knowledge entry by id.
func (s *Server) handleDeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return
	}

	id := chi.URLParam(r, "id") // the route pattern /{id} never matches an empty segment

	err := s.brain.DeleteKnowledge(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "knowledge entry not found", http.StatusNotFound)
			return
		}
		writeJSONError(w, fmt.Errorf("httpapi: brain: delete-knowledge: %w", err).Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleGetFileMap returns the project's file map, narrowed to a focus area when one is given.
func (s *Server) handleGetFileMap(w http.ResponseWriter, r *http.Request) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return
	}

	projectPath := r.URL.Query().Get("projectPath")
	if projectPath == "" {
		writeJSONError(w, "projectPath query parameter is required", http.StatusBadRequest)
		return
	}
	focusArea := r.URL.Query().Get("focusArea")

	filePaths, err := s.brain.GetFileMap(r.Context(), projectPath, focusArea)
	if err != nil {
		writeJSONError(w, fmt.Errorf("httpapi: brain: get-file-map: %w", err).Error(), http.StatusInternalServerError)
		return
	}

	if filePaths == nil {
		filePaths = []string{}
	}
	writeJSON(w, http.StatusOK, map[string][]string{"filePaths": filePaths})
}

// handleGetOnboardingContext returns the short summary an agent reads before it touches a project.
func (s *Server) handleGetOnboardingContext(w http.ResponseWriter, r *http.Request) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return
	}

	projectPath := r.URL.Query().Get("projectPath")
	if projectPath == "" {
		writeJSONError(w, "projectPath query parameter is required", http.StatusBadRequest)
		return
	}

	maxTokens := 800
	if mtStr := r.URL.Query().Get("maxTokens"); mtStr != "" {
		if parsed, err := strconv.Atoi(mtStr); err == nil && parsed > 0 {
			maxTokens = parsed
		}
	}

	summary, err := s.brain.GetOnboardingContext(r.Context(), projectPath, maxTokens)
	if err != nil {
		if errors.Is(err, domain.ErrPathNotAllowed) {
			writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
			return
		}
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"projectPath": projectPath,
		"maxTokens":   maxTokens,
		"content":     summary,
	})
}

// handleUpsertKnowledge serves POST /api/brain/knowledge: it stores one knowledge entry (a lesson, a
// convention, a glossary term) sent as JSON, without a file. Required: projectPath, kind, topic, content.
func (s *Server) handleUpsertKnowledge(w http.ResponseWriter, r *http.Request) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return
	}
	// The router already limits every body to 1 MiB (maxBodySize), which is MaxIngestBytes, so a larger
	// entry fails here as a MaxBytesError; a decoded entry is therefore never over the limit.
	var k domain.ProjectKnowledge
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSONError(w, "content is too large", http.StatusRequestEntityTooLarge)
			return
		}
		writeJSONError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	switch {
	case strings.TrimSpace(k.ProjectPath) == "" || strings.TrimSpace(k.Topic) == "" || strings.TrimSpace(k.Content) == "":
		writeJSONError(w, "projectPath, topic and content are required", http.StatusBadRequest)
		return
	case !k.Kind.IsValid():
		writeJSONError(w, "kind must be one of architecture, convention, file_map, learning, glossary, task_summary", http.StatusBadRequest)
		return
	}
	stored, err := s.brain.IngestKnowledge(r.Context(), k)
	if err != nil {
		log.Printf("httpapi: upsert knowledge %q: %v", k.Topic, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, stored)
}
