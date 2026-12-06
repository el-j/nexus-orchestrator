package httpapi_client

import (
	"context"
	"net/http"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

type submitTaskResponse struct {
	TaskID string `json:"task_id"`
}

type createDraftResponse struct {
	ID string `json:"id"`
}

type updateTaskStatusRequest struct {
	SessionID string `json:"sessionId"`
	Status    string `json:"status"`
	Logs      string `json:"logs,omitempty"`
}

// SubmitTask queues task and returns its new ID.
func (r *Client) SubmitTask(task domain.Task) (string, error) {
	var out submitTaskResponse
	err := r.send(context.Background(), call{op: "submit task", method: http.MethodPost, path: "/api/tasks", body: task, ok: statusCreated}, &out)
	return out.TaskID, err
}

// GetTask returns the task with the given ID, or domain.ErrNotFound.
func (r *Client) GetTask(id string) (domain.Task, error) {
	var out domain.Task
	err := r.send(context.Background(), call{op: "get task", method: http.MethodGet, path: "/api/tasks/" + esc(id), notFound: true}, &out)
	return out, err
}

// GetQueue returns every QUEUED or PROCESSING task.
func (r *Client) GetQueue() ([]domain.Task, error) {
	var out []domain.Task
	err := r.send(context.Background(), call{op: "get queue", method: http.MethodGet, path: "/api/tasks"}, &out)
	return out, err
}

// GetAllTasks returns every task regardless of status.
func (r *Client) GetAllTasks() ([]domain.Task, error) {
	var out []domain.Task
	err := r.send(context.Background(), call{op: "get all tasks", method: http.MethodGet, path: "/api/tasks/all"}, &out)
	return out, err
}

// GetQueueForProject returns QUEUED and PROCESSING tasks of one project.
func (r *Client) GetQueueForProject(projectPath string) ([]domain.Task, error) {
	var out []domain.Task
	err := r.send(context.Background(), call{op: "get queue for project", method: http.MethodGet, path: "/api/tasks" + query("projectPath", projectPath)}, &out)
	return out, err
}

// GetTasksForProject returns every task of one project.
func (r *Client) GetTasksForProject(projectPath string) ([]domain.Task, error) {
	var out []domain.Task
	err := r.send(context.Background(), call{op: "get tasks for project", method: http.MethodGet, path: "/api/tasks/all" + query("projectPath", projectPath)}, &out)
	return out, err
}

// CancelTask cancels a task that has not started executing.
func (r *Client) CancelTask(id string) error {
	return r.send(context.Background(), call{op: "cancel task", method: http.MethodDelete, path: "/api/tasks/" + esc(id), ok: statusNoBody, notFound: true}, nil)
}

// CreateDraft stores task as a DRAFT and returns its ID.
func (r *Client) CreateDraft(task domain.Task) (string, error) {
	var out createDraftResponse
	err := r.send(context.Background(), call{op: "create draft", method: http.MethodPost, path: "/api/tasks/draft", body: task, ok: statusCreated}, &out)
	return out.ID, err
}

// GetBacklog returns DRAFT and BACKLOG tasks of a project.
func (r *Client) GetBacklog(projectPath string) ([]domain.Task, error) {
	var out []domain.Task
	err := r.send(context.Background(), call{op: "get backlog", method: http.MethodGet, path: "/api/tasks/backlog" + query("project", projectPath)}, &out)
	return out, err
}

// PromoteTask moves a DRAFT or BACKLOG task into the execution queue.
func (r *Client) PromoteTask(id string) (ports.PromoteResult, error) {
	var out ports.PromoteResult
	err := r.send(context.Background(), call{op: "promote task", method: http.MethodPost, path: "/api/tasks/" + esc(id) + "/promote", notFound: true}, &out)
	return out, err
}

// UpdateTask patches the mutable fields of a task.
func (r *Client) UpdateTask(id string, updates domain.Task) (domain.Task, error) {
	var out domain.Task
	err := r.send(context.Background(), call{op: "update task", method: http.MethodPut, path: "/api/tasks/" + esc(id), body: updates, notFound: true}, &out)
	return out, err
}

// ClaimTask binds a QUEUED task to an AI session and marks it PROCESSING.
// Any non-200 answer (for example 409 when the task is no longer QUEUED) is an
// error; a rejected claim is never reported as a successful empty task.
func (r *Client) ClaimTask(ctx context.Context, taskID string, sessionID string) (domain.Task, error) {
	var out domain.Task
	err := r.send(ctx, call{op: "claim task", method: http.MethodPost, path: "/api/tasks/" + esc(taskID) + "/claim", body: sessionIDRequest{SessionID: sessionID}, notFound: true}, &out)
	return out, err
}

// UpdateTaskStatus reports completion or failure of a task claimed by sessionID.
func (r *Client) UpdateTaskStatus(ctx context.Context, taskID string, sessionID string, status domain.TaskStatus, logs string) (domain.Task, error) {
	var out domain.Task
	body := updateTaskStatusRequest{SessionID: sessionID, Status: string(status), Logs: logs}
	err := r.send(ctx, call{op: "update task status", method: http.MethodPut, path: "/api/tasks/" + esc(taskID) + "/status", body: body, notFound: true}, &out)
	return out, err
}

// HeartbeatTask keeps a PROCESSING task alive.
func (r *Client) HeartbeatTask(ctx context.Context, taskID, sessionID string) error {
	return r.send(ctx, call{op: "heartbeat task", method: http.MethodPost, path: "/api/tasks/" + esc(taskID) + "/heartbeat", body: sessionIDRequest{SessionID: sessionID}, ok: statusOKOrNil, notFound: true}, nil)
}
