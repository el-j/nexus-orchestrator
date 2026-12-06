package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"nexus-orchestrator/internal/core/domain"
	"strings"

	"github.com/go-chi/chi/v5"
)

// handleClaimTask lets a session take a queued task to work on itself.
func (s *Server) handleClaimTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SessionID == "" {
		writeJSONError(w, "sessionId is required", http.StatusBadRequest)
		return
	}
	task, err := s.orch.ClaimTask(r.Context(), id, body.SessionID)
	if err != nil {
		if errors.Is(err, domain.ErrPathNotAllowed) {
			writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task or session not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "does not match task project") {
			writeJSONError(w, err.Error(), http.StatusForbidden)
			return
		}
		if strings.Contains(err.Error(), "not QUEUED") || strings.Contains(err.Error(), "is disconnected") {
			writeJSONError(w, err.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, domain.ErrTaskOutputUnsupported) {
			writeJSONError(w, domain.ErrTaskOutputUnsupported.Error(), http.StatusConflict)
			return
		}
		log.Printf("httpapi: claim task %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	task.ComputeDuration()
	writeJSON(w, http.StatusOK, task)
}

// handleUpdateTaskStatus lets the claiming session report progress, a result or a failure.
func (s *Server) handleUpdateTaskStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		SessionID string `json:"sessionId"`
		Status    string `json:"status"`
		Logs      string `json:"logs"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SessionID == "" || body.Status == "" {
		writeJSONError(w, "sessionId and status are required", http.StatusBadRequest)
		return
	}
	if body.Status != "COMPLETED" && body.Status != "FAILED" {
		writeJSONError(w, "status must be COMPLETED or FAILED", http.StatusBadRequest)
		return
	}
	task, err := s.orch.UpdateTaskStatus(r.Context(), id, body.SessionID, domain.TaskStatus(body.Status), body.Logs)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "does not own") {
			writeJSONError(w, err.Error(), http.StatusForbidden)
			return
		}
		if strings.Contains(err.Error(), "not PROCESSING") || strings.Contains(err.Error(), "invalid target status") {
			writeJSONError(w, err.Error(), http.StatusConflict)
			return
		}
		log.Printf("httpapi: update task status %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	task.ComputeDuration()
	writeJSON(w, http.StatusOK, task)
}

// handleHeartbeatTask keeps a claimed task from being released as stale.
func (s *Server) handleHeartbeatTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	// "sessionId" is canonical (as for /claim and /status); "session_id" is
	// accepted for older callers and the MCP parameter naming.
	var body struct {
		SessionID       string `json:"sessionId"`
		LegacySessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, "sessionId is required", http.StatusBadRequest)
		return
	}
	sessionID := body.SessionID
	if sessionID == "" {
		sessionID = body.LegacySessionID
	}
	if sessionID == "" {
		writeJSONError(w, "sessionId is required", http.StatusBadRequest)
		return
	}
	if err := s.orch.HeartbeatTask(r.Context(), taskID, sessionID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task or session not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "not processing") ||
			strings.Contains(err.Error(), "not claimed by session") ||
			strings.Contains(err.Error(), "status changed") {
			writeJSONError(w, err.Error(), http.StatusConflict)
			return
		}
		log.Printf("httpapi: heartbeat task %s: %v", taskID, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleGetSessionTasks lists the tasks a session has claimed.
func (s *Server) handleGetSessionTasks(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// We use GetAllTasks and filter by AISessionID since there's no direct port method on Orchestrator
	// for session-scoped task query. The repo method is on TaskRepository, not Orchestrator.
	allTasks, err := s.orch.GetAllTasks()
	if err != nil {
		log.Printf("httpapi: get session tasks %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	var sessionTasks []domain.Task
	for _, t := range allTasks {
		if t.AISessionID == id {
			sessionTasks = append(sessionTasks, t)
		}
	}
	if sessionTasks == nil {
		sessionTasks = []domain.Task{}
	}
	writeJSON(w, http.StatusOK, sessionTasks)
}
