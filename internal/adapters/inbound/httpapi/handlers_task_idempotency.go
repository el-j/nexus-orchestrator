package httpapi

import (
	"errors"
	"log"
	"net/http"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/go-chi/chi/v5"
)

// requestIdempotencyKey distinguishes an absent header (legacy request) from
// an explicitly empty or duplicated header (invalid key).
func requestIdempotencyKey(r *http.Request) (string, bool, error) {
	values := r.Header.Values("Idempotency-Key")
	if len(values) == 0 {
		return "", false, nil
	}
	if len(values) != 1 || domain.ValidateIdempotencyKey(values[0]) != nil {
		return "", true, domain.ErrInvalidIdempotencyKey
	}
	return values[0], true, nil
}

// handleGetTaskByIdempotencyKey resolves an outcome while its key is retained.
func (s *Server) handleGetTaskByIdempotencyKey(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if err := domain.ValidateIdempotencyKey(key); err != nil {
		writeJSONError(w, domain.ErrInvalidIdempotencyKey.Error(), http.StatusBadRequest)
		return
	}
	ops, ok := s.orch.(ports.IdempotentTaskOperations)
	if !ok {
		writeJSONError(w, "task idempotency is unavailable", http.StatusServiceUnavailable)
		return
	}
	task, err := ops.GetTaskByIdempotencyKey(key)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found for idempotency key", http.StatusNotFound)
			return
		}
		if errors.Is(err, domain.ErrInvalidIdempotencyKey) {
			writeJSONError(w, domain.ErrInvalidIdempotencyKey.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("httpapi: get task by idempotency key: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	task.ComputeDuration()
	writeJSON(w, http.StatusOK, task)
}
