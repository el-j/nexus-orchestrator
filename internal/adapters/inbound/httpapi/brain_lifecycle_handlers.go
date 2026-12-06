package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// knowledgeLifecycle returns the brain's lifecycle operations, or writes the reason it has none.
func (s *Server) knowledgeLifecycle(w http.ResponseWriter) (ports.KnowledgeLifecycle, bool) {
	if s.brain == nil {
		writeJSONError(w, "brain service not configured", http.StatusServiceUnavailable)
		return nil, false
	}
	life, ok := s.brain.(ports.KnowledgeLifecycle)
	if !ok {
		writeJSONError(w, "this brain service has no knowledge lifecycle", http.StatusNotImplemented)
		return nil, false
	}
	return life, true
}

// writeLifecycleError answers a failed lifecycle call: a malformed request is the caller's, the rest ours.
func writeLifecycleError(w http.ResponseWriter, op string, err error) {
	if errors.Is(err, domain.ErrInvalidRequest) {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("httpapi: knowledge %s: %v", op, err)
	writeJSONError(w, "internal server error", http.StatusInternalServerError)
}

// handleExportKnowledge answers GET /api/brain/export: every entry of a project with its provenance.
func (s *Server) handleExportKnowledge(w http.ResponseWriter, r *http.Request) {
	life, ok := s.knowledgeLifecycle(w)
	if !ok {
		return
	}
	out, err := life.ExportKnowledge(r.Context(), r.URL.Query().Get("projectPath"))
	if err != nil {
		writeLifecycleError(w, "export", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// handlePurgeKnowledge answers POST /api/brain/knowledge/purge: delete the entries a filter selects.
func (s *Server) handlePurgeKnowledge(w http.ResponseWriter, r *http.Request) {
	life, ok := s.knowledgeLifecycle(w)
	if !ok {
		return
	}
	var req domain.KnowledgePurge
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	res, err := life.PurgeKnowledge(r.Context(), req)
	if err != nil {
		writeLifecycleError(w, "purge", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// refreshRequest is the body of POST /api/brain/refresh.
type refreshRequest struct {
	ProjectPath string `json:"projectPath"`
	DryRun      bool   `json:"dryRun"`
}

// handleRefreshKnowledge answers POST /api/brain/refresh: re-read the files the knowledge came from.
func (s *Server) handleRefreshKnowledge(w http.ResponseWriter, r *http.Request) {
	life, ok := s.knowledgeLifecycle(w)
	if !ok {
		return
	}
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	out, err := life.RefreshKnowledge(r.Context(), req.ProjectPath, req.DryRun)
	if err != nil {
		writeLifecycleError(w, "refresh", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
