package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/go-chi/chi/v5"
)

// handleCreateTask queues a task for the workers.
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	key, hasKey, keyErr := requestIdempotencyKey(r)
	if keyErr != nil {
		writeJSONError(w, domain.ErrInvalidIdempotencyKey.Error(), http.StatusBadRequest)
		return
	}
	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.validateTaskWorkspace(&req.Task, req.WorkspaceID); err != nil {
		writeJSONError(w, "workspace path not allowed", http.StatusForbidden)
		return
	}
	var (
		taskID   string
		replayed bool
		err      error
	)
	if hasKey {
		ops, ok := s.orch.(ports.IdempotentTaskOperations)
		if !ok {
			writeJSONError(w, "task idempotency is unavailable", http.StatusServiceUnavailable)
			return
		}
		taskID, replayed, err = ops.SubmitTaskWithIdempotency(req.Task, key)
	} else {
		taskID, err = s.orch.SubmitTask(req.Task)
	}
	if err != nil {
		writeSubmitError(w, err)
		return
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]string{
		"task_id": taskID,
		"status":  string(domain.StatusQueued),
	})
}

// submitErrors maps what a task submission can return to the status and message the caller gets.
var submitErrors = []struct {
	err    error
	status int
	msg    string
}{
	{domain.ErrPathNotAllowed, http.StatusForbidden, "workspace path not allowed"},
	{domain.ErrInvalidIdempotencyKey, http.StatusBadRequest, domain.ErrInvalidIdempotencyKey.Error()},
	{domain.ErrIdempotencyConflict, http.StatusConflict, domain.ErrIdempotencyConflict.Error()},
	{domain.ErrIdempotencyUnsupported, http.StatusServiceUnavailable, "task idempotency is unavailable"},
	{domain.ErrTaskOutputUnsupported, http.StatusBadRequest, domain.ErrTaskOutputUnsupported.Error()},
	{domain.ErrTaskOutputStorage, http.StatusServiceUnavailable, "durable task output storage is unavailable"},
	{domain.ErrNoPlan, http.StatusUnprocessableEntity, "planning required before execution; submit a 'plan' task first"},
}

// writeSubmitError answers a failed task submission: a known failure with its own status, a full queue, or 500.
func writeSubmitError(w http.ResponseWriter, err error) {
	for _, e := range submitErrors {
		if errors.Is(err, e.err) {
			writeJSONError(w, e.msg, e.status)
			return
		}
	}
	if errors.Is(err, domain.ErrQueueFull) {
		writeQueueFull(w)
		return
	}
	log.Printf("httpapi: create task: %v", err)
	writeJSONError(w, "internal server error", http.StatusInternalServerError)
}

// computeTaskDurations sets the DurationMs field on each task in the slice.
func computeTaskDurations(tasks []domain.Task) {
	for i := range tasks {
		tasks[i].ComputeDuration()
	}
}

// handleListTasks lists the tasks that are waiting or running, for one project or all.
func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	var (
		tasks []domain.Task
		err   error
	)
	// When a caller supplies projectPath we return only that project's queue,
	// preventing agents on different projects from seeing each other's work.
	if projectPath := r.URL.Query().Get("projectPath"); projectPath != "" {
		tasks, err = s.orch.GetQueueForProject(projectPath)
	} else {
		tasks, err = s.orch.GetQueue()
	}
	if err != nil {
		log.Printf("httpapi: list tasks: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}
	computeTaskDurations(tasks)
	writeJSON(w, http.StatusOK, tasks)
}

// DefaultTaskPage is how many tasks GET /api/tasks/all returns when no limit is given, and MaxTaskPage the
// most a caller may ask for: the history grows without end and one response must not.
const (
	DefaultTaskPage = 1000
	MaxTaskPage     = 5000
)

// pageParams reads limit and offset from the query. A limit above MaxTaskPage is lowered to it; a limit
// below 1, an offset below 0 or a value that is not a number is an error.
func pageParams(r *http.Request) (limit, offset int, err error) {
	limit = DefaultTaskPage
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 {
			return 0, 0, errors.New("limit must be a whole number of at least 1")
		}
		limit = min(limit, MaxTaskPage)
	}
	if v := q.Get("offset"); v != "" {
		if offset, err = strconv.Atoi(v); err != nil || offset < 0 {
			return 0, 0, errors.New("offset must be a whole number of at least 0")
		}
	}
	return limit, offset, nil
}

// handleGetAllTasks lists tasks, finished ones included, newest first, for one project or all. The list
// is paged (limit, offset; see pageParams) and the total is in the X-Total-Count header.
func (s *Server) handleGetAllTasks(w http.ResponseWriter, r *http.Request) {
	limit, offset, perr := pageParams(r)
	if perr != nil {
		writeJSONError(w, perr.Error(), http.StatusBadRequest)
		return
	}
	var (
		tasks []domain.Task
		err   error
	)
	// Filter at the database level when projectPath is provided.
	if projectPath := r.URL.Query().Get("projectPath"); projectPath != "" {
		tasks, err = s.orch.GetTasksForProject(projectPath)
	} else {
		tasks, err = s.orch.GetAllTasks()
	}
	if err != nil {
		log.Printf("httpapi: get all tasks: %v", err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(len(tasks)))
	tasks = tasks[min(offset, len(tasks)):]
	tasks = tasks[:min(limit, len(tasks))]
	if tasks == nil {
		tasks = []domain.Task{}
	}
	computeTaskDurations(tasks)
	writeJSON(w, http.StatusOK, tasks)
}

// handleGetTask returns one task; 404 when it does not exist.
func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	task, err := s.orch.GetTask(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found", http.StatusNotFound)
			return
		}
		log.Printf("httpapi: get task %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	task.ComputeDuration()
	writeJSON(w, http.StatusOK, task)
}

// handleCancelTask cancels a task that has not finished.
func (s *Server) handleCancelTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.orch.CancelTask(id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeJSONError(w, "task not found", http.StatusNotFound)
			return
		}
		if strings.Contains(err.Error(), "cannot cancel task with status") {
			writeJSONError(w, err.Error(), http.StatusConflict)
			return
		}
		log.Printf("httpapi: cancel task %s: %v", id, err)
		writeJSONError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
