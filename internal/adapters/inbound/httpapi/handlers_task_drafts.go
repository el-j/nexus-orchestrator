package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/go-chi/chi/v5"
)

// handleCreateDraft stores a task in the backlog without running it.
func (s *Server) handleCreateDraft(w http.ResponseWriter, r *http.Request) {
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := s.validateTaskWorkspace(&req.Task, req.WorkspaceID); err != nil {
		writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
		return
	}
	id, err := s.orch.CreateDraft(req.Task)
	if err != nil {
		if errors.Is(err, domain.ErrPathNotAllowed) {
			writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
			return
		}
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "status": "DRAFT"})
}

// handleGetBacklog lists the drafts of a project.
func (s *Server) handleGetBacklog(w http.ResponseWriter, r *http.Request) {
	projectPath := r.URL.Query().Get("project")
	tasks, err := s.orch.GetBacklog(projectPath)
	if err != nil {
		log.Printf("httpapi: get backlog: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}
	computeTaskDurations(tasks)
	writeJSON(w, http.StatusOK, tasks)
}

// handlePromoteTask moves a draft into the queue.
func (s *Server) handlePromoteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	key, hasKey, keyErr := requestIdempotencyKey(r)
	if keyErr != nil {
		writeJSONError(w, domain.ErrInvalidIdempotencyKey.Error(), http.StatusBadRequest)
		return
	}
	var (
		result   ports.PromoteResult
		replayed bool
		err      error
	)
	if hasKey {
		ops, ok := s.orch.(ports.IdempotentTaskOperations)
		if !ok {
			writeJSONError(w, "task idempotency is unavailable", http.StatusServiceUnavailable)
			return
		}
		result, replayed, err = ops.PromoteTaskWithIdempotency(id, key)
	} else {
		result, err = s.orch.PromoteTask(id)
	}
	if err != nil {
		if errors.Is(err, domain.ErrPathNotAllowed) {
			writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
			return
		}
		if errors.Is(err, domain.ErrInvalidIdempotencyKey) {
			writeJSONError(w, domain.ErrInvalidIdempotencyKey.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, domain.ErrIdempotencyConflict) {
			writeJSONError(w, domain.ErrIdempotencyConflict.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, domain.ErrIdempotencyUnsupported) {
			writeJSONError(w, "task idempotency is unavailable", http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, domain.ErrQueueFull) {
			writeQueueFull(w)
			return
		}
		if strings.Contains(err.Error(), "cannot promote task with status") || strings.Contains(err.Error(), "state changed during promotion") {
			writeJSONError(w, err.Error(), http.StatusConflict) // the task is in a state that cannot be queued
			return
		}
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = replayed // Both initial and replayed promotions use the documented 200 result.
	writeJSON(w, http.StatusOK, result)
}

// handleUpdateTask edits a task that has not started.
func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var updates domain.Task
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeJSONError(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	updated, err := s.orch.UpdateTask(id, updates)
	if err != nil {
		if errors.Is(err, domain.ErrPathNotAllowed) {
			writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found", http.StatusNotFound)
			return
		}
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	updated.ComputeDuration()
	writeJSON(w, http.StatusOK, updated)
}
