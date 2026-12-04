package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"

	"github.com/google/uuid"
)

// SubmitTask enqueues a new Task and returns its generated ID.
func (o *OrchestratorService) SubmitTask(task domain.Task) (string, error) {
	// Command validation
	if !task.Command.IsValid() {
		return "", fmt.Errorf("orchestrator: submit task: invalid command type %q", task.Command)
	}
	if err := o.validateOutputCapture(task); err != nil {
		return "", fmt.Errorf("orchestrator: submit task: %w", err)
	}
	if task.Command == "" {
		task.Command = domain.CommandAuto
	}

	// Normalize ProjectPath to an absolute, cleaned path before any repo queries.
	if task.ProjectPath != "" {
		if abs, absErr := filepath.Abs(task.ProjectPath); absErr == nil {
			task.ProjectPath = filepath.Clean(abs)
		}
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return "", fmt.Errorf("orchestrator: submit task: %w", err)
	}

	task.ID = uuid.NewString()
	task.Status = domain.StatusQueued
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()

	if err := o.repo.Save(o.dbCtx(), task); err != nil {
		return "", fmt.Errorf("orchestrator: save task: %w", err)
	}
	o.emit(task.ID, domain.StatusQueued)
	o.signalWorker()

	return task.ID, nil
}

// canonicalSubmitRequest is the caller-controlled portion of Task persisted on
// submit. Server-assigned identity, status, and timestamps, plus derived duration
// and provider data, are deliberately excluded.
type canonicalSubmitRequest struct {
	ProjectPath         string             `json:"projectPath"`
	TargetFile          string             `json:"targetFile"`
	Instruction         string             `json:"instruction"`
	ContextFiles        []string           `json:"contextFiles"`
	ModelID             string             `json:"modelId"`
	ProviderHint        string             `json:"providerHint"`
	ProviderName        string             `json:"providerName"`
	Role                string             `json:"role"`
	Agentic             bool               `json:"agentic"`
	CaptureOutput       bool               `json:"captureOutput"`
	MaxAgentTurns       int                `json:"maxAgentTurns"`
	Priority            int                `json:"priority"`
	Tags                []string           `json:"tags"`
	DependsOn           []string           `json:"dependsOn"`
	Command             domain.CommandType `json:"command"`
	VerificationCommand string             `json:"verificationCommand"`
	MaxCorrectionTurns  int                `json:"maxCorrectionTurns"`
	Logs                string             `json:"logs"`
	RetryCount          int                `json:"retryCount"`
	AISessionID         string             `json:"aiSessionId"`
	VerificationOutput  string             `json:"verificationOutput"`
	WaitUntil           time.Time          `json:"waitUntil"`
}

// SubmitTaskWithIdempotency atomically persists the new task and its client key.
// The key is daemon-wide and operation-scoped through the request fingerprint:
// reusing a live key for another operation or payload is a conflict.
func (o *OrchestratorService) SubmitTaskWithIdempotency(task domain.Task, key string) (string, bool, error) {
	if err := domain.ValidateIdempotencyKey(key); err != nil {
		return "", false, fmt.Errorf("orchestrator: submit task: %w", err)
	}
	if !task.Command.IsValid() {
		return "", false, fmt.Errorf("orchestrator: submit task: invalid command type %q", task.Command)
	}
	if task.Command == "" {
		task.Command = domain.CommandAuto
	}
	if task.ProjectPath != "" {
		if abs, absErr := filepath.Abs(task.ProjectPath); absErr == nil {
			task.ProjectPath = filepath.Clean(abs)
		}
	}
	requestHash, err := canonicalRequestHash("submit", canonicalSubmitRequest{
		ProjectPath: task.ProjectPath, TargetFile: task.TargetFile, Instruction: task.Instruction,
		ContextFiles: nonNilStrings(task.ContextFiles), ModelID: task.ModelID, ProviderHint: task.ProviderHint,
		ProviderName: task.ProviderName, Role: task.Role, Agentic: task.Agentic, CaptureOutput: task.CaptureOutput,
		MaxAgentTurns: task.MaxAgentTurns, Priority: task.Priority, Tags: nonNilStrings(task.Tags),
		DependsOn: nonNilStrings(task.DependsOn), Command: task.Command,
		VerificationCommand: task.VerificationCommand, MaxCorrectionTurns: task.MaxCorrectionTurns,
		Logs: task.Logs, RetryCount: task.RetryCount, AISessionID: task.AISessionID,
		VerificationOutput: task.VerificationOutput, WaitUntil: canonicalSubmitTime(task.WaitUntil),
	})
	if err != nil {
		return "", false, fmt.Errorf("orchestrator: submit task: canonicalize request: %w", err)
	}
	idemRepo, err := o.idempotencyRepository()
	if err != nil {
		return "", false, err
	}
	if record, replayed, lookupErr := o.findIdempotency(idemRepo, key, "submit", requestHash); lookupErr != nil {
		return "", false, lookupErr
	} else if replayed {
		return record.TaskID, true, nil
	}
	if err := o.validateOutputCapture(task); err != nil {
		return "", false, fmt.Errorf("orchestrator: submit task: %w", err)
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return "", false, fmt.Errorf("orchestrator: submit task: %w", err)
	}

	task.ID = uuid.NewString()
	task.Status = domain.StatusQueued
	task.CreatedAt = time.Now()
	task.UpdatedAt = task.CreatedAt
	record, replayed, err := idemRepo.SaveTaskWithIdempotency(
		o.dbCtx(), task, "submit", key, requestHash, time.Now().Add(o.idemRetention),
	)
	if err != nil {
		return "", false, fmt.Errorf("orchestrator: save idempotent task: %w", err)
	}
	if replayed {
		return record.TaskID, true, nil
	}
	o.emit(task.ID, domain.StatusQueued)
	o.signalWorker()
	return task.ID, false, nil
}

// canonicalSubmitTime matches the precision and representation persisted by SQLite.
// Equivalent instants and sub-millisecond differences therefore share a fingerprint.
func canonicalSubmitTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}
	return time.UnixMilli(value.UnixMilli()).UTC()
}

type canonicalPromoteRequest struct {
	TaskID string `json:"taskId"`
}

// PromoteTaskWithIdempotency atomically changes task state and stores the
// original result, so retries replay even if the task has since advanced.
func (o *OrchestratorService) PromoteTaskWithIdempotency(id, key string) (ports.PromoteResult, bool, error) {
	if err := domain.ValidateIdempotencyKey(key); err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	requestHash, err := canonicalRequestHash("promote", canonicalPromoteRequest{TaskID: id})
	if err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: canonicalize request: %w", err)
	}
	idemRepo, err := o.idempotencyRepository()
	if err != nil {
		return ports.PromoteResult{}, false, err
	}
	if record, replayed, lookupErr := o.findIdempotency(idemRepo, key, "promote", requestHash); lookupErr != nil {
		return ports.PromoteResult{}, false, lookupErr
	} else if replayed {
		result, decodeErr := decodePromoteResult(record.ResultJSON)
		return result, true, decodeErr
	}
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if !promotableStatus(task.Status) {
		if record, replayed, lookupErr := o.findIdempotency(idemRepo, key, "promote", requestHash); lookupErr != nil {
			return ports.PromoteResult{}, false, lookupErr
		} else if replayed {
			result, decodeErr := decodePromoteResult(record.ResultJSON)
			return result, true, decodeErr
		}
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: cannot promote task with status %s", task.Status)
	}
	if err := o.validateOutputCapture(task); err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateQueueAdmission(task); err != nil {
		if record, replayed, lookupErr := o.findIdempotency(idemRepo, key, "promote", requestHash); lookupErr != nil {
			return ports.PromoteResult{}, false, lookupErr
		} else if replayed {
			result, decodeErr := decodePromoteResult(record.ResultJSON)
			return result, true, decodeErr
		}
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	var warning string
	if _, provErr := o.selectProviderForTaskDryRun(task); provErr != nil {
		warning = fmt.Sprintf("no active provider available (%s); task will execute when a provider comes online", provErr.Error())
	}
	result := ports.PromoteResult{Promoted: true, Warning: warning}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: encode result: %w", err)
	}
	record, replayed, err := idemRepo.PromoteWithIdempotency(
		o.dbCtx(), id, string(task.Status), key, requestHash, string(resultJSON), time.Now().Add(o.idemRetention),
	)
	if err != nil {
		if record, replayed, lookupErr := o.findIdempotency(idemRepo, key, "promote", requestHash); lookupErr != nil {
			return ports.PromoteResult{}, false, lookupErr
		} else if replayed {
			result, decodeErr := decodePromoteResult(record.ResultJSON)
			return result, true, decodeErr
		}
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if replayed {
		result, err = decodePromoteResult(record.ResultJSON)
		if err != nil {
			return ports.PromoteResult{}, false, err
		}
		return result, true, nil
	}
	o.signalWorker()
	o.emit(task.ID, domain.StatusQueued)
	return result, false, nil
}

// GetTaskByIdempotencyKey resolves any still-live submit or promotion key.
func (o *OrchestratorService) GetTaskByIdempotencyKey(key string) (domain.Task, error) {
	if err := domain.ValidateIdempotencyKey(key); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: get task by idempotency key: %w", err)
	}
	idemRepo, err := o.idempotencyRepository()
	if err != nil {
		return domain.Task{}, err
	}
	if err := idemRepo.CleanupExpiredIdempotency(o.dbCtx(), time.Now()); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: clean up idempotency keys: %w", err)
	}
	task, err := idemRepo.GetTaskByIdempotencyKey(o.dbCtx(), key)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: get task by idempotency key: %w", err)
	}
	return task, nil
}

// idempotencyRepository returns the task store's optional durable-key capability.
func (o *OrchestratorService) idempotencyRepository() (ports.IdempotencyRepository, error) {
	repo, ok := o.repo.(ports.IdempotencyRepository)
	if !ok {
		return nil, fmt.Errorf("orchestrator: %w", domain.ErrIdempotencyUnsupported)
	}
	return repo, nil
}

// findIdempotency checks a key record and verifies its operation and fingerprint.
func (o *OrchestratorService) findIdempotency(
	repo ports.IdempotencyRepository,
	key, operation, requestHash string,
) (ports.IdempotencyRecord, bool, error) {
	if err := repo.CleanupExpiredIdempotency(o.dbCtx(), time.Now()); err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("orchestrator: clean up idempotency keys: %w", err)
	}
	record, err := repo.FindIdempotency(o.dbCtx(), key)
	if errors.Is(err, domain.ErrNotFound) {
		return ports.IdempotencyRecord{}, false, nil
	}
	if err != nil {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("orchestrator: find idempotency key: %w", err)
	}
	if record.Operation != operation || record.RequestSHA256 != requestHash {
		return ports.IdempotencyRecord{}, false, fmt.Errorf("orchestrator: %w", domain.ErrIdempotencyConflict)
	}
	return record, true, nil
}

// canonicalRequestHash hashes the operation together with its stable request data.
func canonicalRequestHash(operation string, request any) (string, error) {
	body, err := json.Marshal(struct {
		Operation string `json:"operation"`
		Request   any    `json:"request"`
	}{Operation: operation, Request: request})
	if err != nil {
		return "", fmt.Errorf("marshal canonical request: %w", err)
	}
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:]), nil
}

// nonNilStrings makes omitted and empty arrays identical during canonicalization.
func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// promotableStatus reports states from which a task may be moved back to QUEUED.
func promotableStatus(status domain.TaskStatus) bool {
	switch status {
	case domain.StatusDraft, domain.StatusBacklog, domain.StatusFailed, domain.StatusCancelled:
		return true
	default:
		return false
	}
}

// decodePromoteResult restores the persisted response for a repeated promotion.
func decodePromoteResult(encoded string) (ports.PromoteResult, error) {
	var result ports.PromoteResult
	if err := json.Unmarshal([]byte(encoded), &result); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: decode idempotent promotion result: %w", err)
	}
	return result, nil
}

// GetTask retrieves a single task by ID from the repository.
// Returns domain.ErrNotFound when no task matches.
func (o *OrchestratorService) GetTask(id string) (domain.Task, error) {
	t, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: get task: %w", err)
	}
	return t, nil
}

// GetQueue returns all pending (QUEUED, PROCESSING or WAITING) tasks across every project.
// Use GetQueueForProject for external-agent or per-project views.
func (o *OrchestratorService) GetQueue() ([]domain.Task, error) {
	return o.repo.GetPending(o.dbCtx())
}

// GetQueueForProject returns QUEUED, PROCESSING and WAITING tasks for a single project.
// projectPath is normalised with filepath.Clean before the query.
func (o *OrchestratorService) GetQueueForProject(projectPath string) ([]domain.Task, error) {
	return o.repo.GetByProjectPathAndStatus(o.dbCtx(),
		filepath.Clean(projectPath),
		domain.StatusQueued, domain.StatusProcessing, domain.StatusWaiting,
	)
}

// GetAllTasks returns every task regardless of status.
func (o *OrchestratorService) GetAllTasks() ([]domain.Task, error) {
	return o.repo.GetAll(o.dbCtx())
}

// GetTasksForProject returns all tasks (any status) for a single project.
// projectPath is normalised with filepath.Clean before the query.
func (o *OrchestratorService) GetTasksForProject(projectPath string) ([]domain.Task, error) {
	return o.repo.GetByProjectPath(o.dbCtx(), filepath.Clean(projectPath))
}

// CancelTask removes a QUEUED or NO_PROVIDER task before it is processed.
func (o *OrchestratorService) CancelTask(id string) error {
	// First try QUEUED → CANCELLED
	ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusQueued, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	// A task waiting for a quota reset can be cancelled like a queued one.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusWaiting, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	// Also allow NO_PROVIDER → CANCELLED (task was stuck waiting for provider)
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusNoProvider, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	// Allow dismissing non-executing backlog items.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusDraft, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusBacklog, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	// A task this engine is executing: abort its in-flight generation. The worker
	// settles it as CANCELLED (see finishInterrupted), so there is nothing to write here.
	if o.abortRun(id) {
		return nil
	}
	// PROCESSING but not executed by this engine, e.g. claimed by an external agent
	// session: it cannot be interrupted, so the task is just taken off the board.
	ok, err = o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, domain.StatusProcessing, domain.StatusCancelled)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	if ok {
		o.emit(id, domain.StatusCancelled)
		return nil
	}
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return fmt.Errorf("orchestrator: cancel task: %w", err)
	}
	return fmt.Errorf("orchestrator: cancel task: cannot cancel task with status %s", task.Status)
}

// CreateDraft creates a task with StatusDraft without entering the execution queue.
func (o *OrchestratorService) CreateDraft(task domain.Task) (string, error) {
	if task.Instruction == "" {
		return "", fmt.Errorf("orchestrator: create draft: instruction is required")
	}
	if task.ProjectPath == "" {
		return "", fmt.Errorf("orchestrator: create draft: project path is required")
	}
	if err := o.validateOutputCapture(task); err != nil {
		return "", fmt.Errorf("orchestrator: create draft: %w", err)
	}
	// Normalize ProjectPath to an absolute, cleaned path.
	if abs, absErr := filepath.Abs(task.ProjectPath); absErr == nil {
		task.ProjectPath = filepath.Clean(abs)
	}
	task.ID = uuid.NewString()
	task.Status = domain.StatusDraft
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	if task.Priority == 0 {
		task.Priority = 2
	}
	if err := o.repo.Save(o.dbCtx(), task); err != nil {
		return "", fmt.Errorf("orchestrator: create draft: %w", err)
	}
	o.emit(task.ID, domain.StatusDraft)
	return task.ID, nil
}

// GetBacklog returns DRAFT and BACKLOG tasks for the given project.
// If projectPath is empty, returns all DRAFT and BACKLOG tasks across all projects.
func (o *OrchestratorService) GetBacklog(projectPath string) ([]domain.Task, error) {
	if projectPath == "" {
		all, err := o.repo.GetAll(o.dbCtx())
		if err != nil {
			return nil, fmt.Errorf("orchestrator: get backlog: %w", err)
		}
		backlog := []domain.Task{}
		for _, t := range all {
			if t.Status == domain.StatusDraft || t.Status == domain.StatusBacklog {
				backlog = append(backlog, t)
			}
		}
		return backlog, nil
	}
	tasks, err := o.repo.GetByProjectPathAndStatus(o.dbCtx(), projectPath, domain.StatusDraft, domain.StatusBacklog)
	if err != nil {
		return nil, fmt.Errorf("orchestrator: get backlog: %w", err)
	}
	return tasks, nil
}

// PromoteTask transitions a DRAFT, BACKLOG, FAILED or CANCELLED task to QUEUED and enqueues it; a failed
// task is promoted again to retry it, possibly on another provider.
func (o *OrchestratorService) PromoteTask(id string) (ports.PromoteResult, error) {
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	switch task.Status {
	case domain.StatusDraft, domain.StatusBacklog, domain.StatusFailed, domain.StatusCancelled:
	default:
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: cannot promote task with status %s", task.Status)
	}
	if err := o.validateOutputCapture(task); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	// Soft pre-flight: check provider availability (no DB side effects)
	var warning string
	if _, provErr := o.selectProviderForTaskDryRun(task); provErr != nil {
		warning = fmt.Sprintf("no active provider available (%s); task will execute when a provider comes online", provErr.Error())
	}
	ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), id, task.Status, domain.StatusQueued)
	if err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if !ok {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: promote task: task state changed during promotion")
	}
	o.signalWorker()
	o.emit(task.ID, domain.StatusQueued)
	return ports.PromoteResult{Promoted: true, Warning: warning}, nil
}

// selectProviderForTaskDryRun checks provider availability without mutating task state.
func (o *OrchestratorService) selectProviderForTaskDryRun(task domain.Task) (ports.LLMClient, error) {
	if task.ProviderName != "" {
		if client, ok := o.discovery.GetClientByName(task.ProviderName); ok {
			return client, nil
		}
		return nil, fmt.Errorf("provider %q not found or not active", task.ProviderName)
	}
	return o.discovery.FindForModel(task.ModelID, task.ProviderHint)
}

// UpdateTask merges non-zero fields from updates into the stored task and persists.
// Status transitions are only allowed for non-executing states (DRAFT, BACKLOG, QUEUED).
func (o *OrchestratorService) UpdateTask(id string, updates domain.Task) (domain.Task, error) {
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: %w", err)
	}
	if updates.Instruction != "" {
		task.Instruction = updates.Instruction
	}
	if updates.TargetFile != "" {
		task.TargetFile = updates.TargetFile
	}
	if updates.ProviderName != "" {
		task.ProviderName = updates.ProviderName
	}
	if updates.ModelID != "" {
		task.ModelID = updates.ModelID
	}
	if updates.ProviderHint != "" {
		task.ProviderHint = updates.ProviderHint
	}
	if updates.Priority != 0 {
		task.Priority = updates.Priority
	}
	if updates.Tags != nil {
		task.Tags = updates.Tags
	}
	if updates.Status == domain.StatusQueued {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: use promote task to transition into %s", domain.StatusQueued)
	}
	if updates.Status != "" &&
		(updates.Status == domain.StatusDraft ||
			updates.Status == domain.StatusBacklog) {
		task.Status = updates.Status
	}
	task.UpdatedAt = time.Now()
	if writer, ok := o.repo.(ports.TaskUpdateEventWriter); ok {
		err = writer.UpdateWithStatusEvent(o.dbCtx(), task)
	} else {
		err = o.repo.Update(o.dbCtx(), task)
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task: %w", err)
	}
	o.emit(task.ID, task.Status)
	return task, nil
}

// ClaimTask assigns a QUEUED task to the given AI session, transitioning it to PROCESSING.
// Returns domain.ErrNotFound if the task or session does not exist.
func (o *OrchestratorService) ClaimTask(ctx context.Context, taskID string, sessionID string) (domain.Task, error) {
	o.mu.Lock()
	repo := o.repo
	sessionRepo := o.aiSessionRepo
	o.mu.Unlock()

	if sessionRepo == nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: no session repo configured")
	}

	// Verify session exists and is active.
	sess, err := sessionRepo.GetAISessionByID(ctx, sessionID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session lookup: %w", err)
	}
	if sess.Status.IsTerminal() {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session %s is %s", sessionID, sess.Status)
	}

	// Fetch the task first so we can verify project ownership before mutating state.
	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: get task: %w", err)
	}

	// Enforce project isolation: a session registered for project A must not claim
	// tasks that belong to project B.  Both sides are filepath.Clean'd on entry so
	// the comparison is stable.
	if sess.ProjectPath != "" && filepath.Clean(task.ProjectPath) != filepath.Clean(sess.ProjectPath) {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: session project %q does not match task project %q",
			sess.ProjectPath, task.ProjectPath)
	}
	if task.CaptureOutput {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: %w", domain.ErrTaskOutputUnsupported)
	}

	// Atomically transition QUEUED → PROCESSING. A task the engine could not place on any provider
	// (NO_PROVIDER), as well as DRAFT or BACKLOG tasks may also be taken by an agent: with no model
	// to run it, the agent is the way to do it.
	ok, err := repo.UpdateStatusIfCurrent(ctx, taskID, domain.StatusQueued, domain.StatusProcessing)
	if err == nil && !ok {
		ok, err = repo.UpdateStatusIfCurrent(ctx, taskID, domain.StatusNoProvider, domain.StatusProcessing)
	}
	if err == nil && !ok {
		ok, err = repo.UpdateStatusIfCurrent(ctx, taskID, domain.StatusDraft, domain.StatusProcessing)
	}
	if err == nil && !ok {
		ok, err = repo.UpdateStatusIfCurrent(ctx, taskID, domain.StatusBacklog, domain.StatusProcessing)
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: %w", err)
	}
	if !ok {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: task %s is not QUEUED", taskID)
	}

	// Re-fetch the task now that status has been updated (don't bind stale state).
	task, err = repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: get task: %w", err)
	}
	task.AISessionID = sessionID
	if err := repo.Update(ctx, task); err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: claim task: update session binding: %w", err)
	}

	// Record the task on the session's routed list.
	if err := sessionRepo.AppendRoutedTaskID(ctx, sessionID, taskID); err != nil {
		log.Printf("orchestrator: claim task: append routed task id: %v", err)
	}

	o.dispatch(ports.TaskEvent{
		Type:   ports.EventTaskProcessing,
		TaskID: taskID,
		Status: domain.StatusProcessing,
	})
	return task, nil
}

// UpdateTaskStatus allows an external AI session to report task completion or failure.
// Only the session that claimed the task (matching AISessionID) may update its status.
func (o *OrchestratorService) UpdateTaskStatus(ctx context.Context, taskID string, sessionID string, status domain.TaskStatus, logs string) (domain.Task, error) {
	o.mu.Lock()
	repo := o.repo
	o.mu.Unlock()

	// Only allow COMPLETED or FAILED from external agents.
	if status != domain.StatusCompleted && status != domain.StatusFailed {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: invalid target status %s (must be COMPLETED or FAILED)", status)
	}

	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: %w", err)
	}

	// Ownership check.
	if task.AISessionID != sessionID {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: session %s does not own task %s", sessionID, taskID)
	}

	// Only PROCESSING tasks can be completed/failed.
	if task.Status != domain.StatusProcessing {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: task %s is %s, not PROCESSING", taskID, task.Status)
	}

	changed := true
	if writer, ok := repo.(ports.TaskStatusTransitionWriter); ok {
		changed, err = writer.UpdateStatusIfDifferent(ctx, taskID, status)
	} else {
		err = repo.UpdateStatus(ctx, taskID, status)
	}
	if err != nil {
		return domain.Task{}, fmt.Errorf("orchestrator: update task status: %w", err)
	}
	if logs != "" {
		if err := repo.UpdateLogs(ctx, taskID, logs); err != nil {
			log.Printf("orchestrator: update task status: update logs: %v", err)
		}
	}

	task.Status = status
	task.Logs = logs

	if changed {
		o.emit(taskID, status)
	}
	return task, nil
}

// HeartbeatTask keeps a PROCESSING task alive, preventing the watchdog from failing it.
func (o *OrchestratorService) HeartbeatTask(ctx context.Context, taskID string, sessionID string) error {
	o.mu.Lock()
	repo := o.repo
	o.mu.Unlock()

	task, err := repo.GetByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("heartbeat task: %w", err)
	}
	if task.Status != domain.StatusProcessing {
		return fmt.Errorf("heartbeat task: task not processing")
	}
	if task.AISessionID != sessionID {
		return fmt.Errorf("heartbeat task: not claimed by session %s", sessionID)
	}
	// UpdateStatusIfCurrent touches UpdatedAt
	ok, err := repo.UpdateStatusIfCurrent(ctx, task.ID, domain.StatusProcessing, domain.StatusProcessing)
	if err != nil {
		return fmt.Errorf("heartbeat task: update status: %w", err)
	}
	if !ok {
		return fmt.Errorf("heartbeat task: status changed")
	}
	return nil
}
