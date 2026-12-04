package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/go-chi/chi/v5"
)

type taskOutputError struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

// writeTaskOutputError returns a stable machine-readable task-output error.
func writeTaskOutputError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(taskOutputError{Code: code, Error: message})
}

// handleGetTaskOutput returns only an explicitly captured durable result.
func (s *Server) handleGetTaskOutput(w http.ResponseWriter, r *http.Request) {
	reader, ok := s.orch.(ports.TaskOutputReader)
	if !ok {
		writeTaskOutputError(w, http.StatusInternalServerError, "output_storage_failure", "task output storage is unavailable")
		return
	}
	output, err := reader.GetTaskOutput(chi.URLParam(r, "id"))
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, output)
	case errors.Is(err, domain.ErrNotFound):
		writeTaskOutputError(w, http.StatusNotFound, "task_not_found", "task not found")
	case errors.Is(err, domain.ErrTaskOutputUnavailable):
		writeTaskOutputError(w, http.StatusNotFound, "output_unavailable", "task output was not captured or is unavailable")
	case errors.Is(err, domain.ErrTaskOutputNotTerminal):
		writeTaskOutputError(w, http.StatusConflict, "task_not_terminal", "task has not reached a terminal state")
	case errors.Is(err, domain.ErrTaskOutputFailed):
		writeTaskOutputError(w, http.StatusConflict, "task_failed", "task did not complete successfully")
	case errors.Is(err, domain.ErrTaskOutputCancelled):
		writeTaskOutputError(w, http.StatusConflict, "task_cancelled", "task was cancelled")
	case errors.Is(err, domain.ErrTaskOutputTooLarge):
		writeTaskOutputError(w, http.StatusRequestEntityTooLarge, "output_too_large", "task output exceeds the capture limit")
	case errors.Is(err, domain.ErrTaskOutputInvalidUTF8):
		writeTaskOutputError(w, http.StatusUnprocessableEntity, "invalid_output_encoding", "task output is not valid UTF-8")
	default:
		log.Printf("httpapi: get task output %s: storage failure", chi.URLParam(r, "id"))
		writeTaskOutputError(w, http.StatusInternalServerError, "output_storage_failure", "task output could not be read")
	}
}
