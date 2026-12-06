package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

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
	if err := o.validateWorkspaceTask(task); err != nil {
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
	requestHash := promoteRequestHash(id)
	idemRepo, err := o.idempotencyRepository()
	if err != nil {
		return ports.PromoteResult{}, false, err
	}
	if result, replayed, replayErr := o.replayPromotion(idemRepo, key, requestHash); replayErr != nil || replayed {
		return result, replayed, replayErr
	}
	task, err := o.repo.GetByID(o.dbCtx(), id)
	if err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateWorkspaceTask(task); err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if !promotableStatus(task.Status) {
		return o.promotionRefused(idemRepo, key, requestHash,
			fmt.Errorf("orchestrator: promote task: cannot promote task with status %s", task.Status))
	}
	if err := o.validateOutputCapture(task); err != nil {
		return ports.PromoteResult{}, false, fmt.Errorf("orchestrator: promote task: %w", err)
	}
	if err := o.validateQueueAdmission(task); err != nil {
		return o.promotionRefused(idemRepo, key, requestHash, fmt.Errorf("orchestrator: promote task: %w", err))
	}
	var warning string
	if provErr := o.selectProviderForTaskDryRun(task); provErr != nil {
		warning = fmt.Sprintf("no active provider available (%s); task will execute when a provider comes online", provErr.Error())
	}
	result := ports.PromoteResult{Promoted: true, Warning: warning}
	record, replayed, err := idemRepo.PromoteWithIdempotency(
		o.dbCtx(), id, string(task.Status), key, requestHash, encodePromoteResult(result), time.Now().Add(o.idemRetention),
	)
	if err != nil {
		return o.promotionRefused(idemRepo, key, requestHash, fmt.Errorf("orchestrator: promote task: %w", err))
	}
	if replayed {
		return decodeReplayedPromotion(record)
	}
	o.signalWorker()
	o.emit(task.ID, domain.StatusQueued)
	return result, false, nil
}

// replayPromotion returns the stored result when this key already completed the same promotion.
func (o *OrchestratorService) replayPromotion(repo ports.IdempotencyRepository, key, requestHash string) (ports.PromoteResult, bool, error) {
	record, found, err := o.findIdempotency(repo, key, "promote", requestHash)
	if err != nil || !found {
		return ports.PromoteResult{}, false, err
	}
	return decodeReplayedPromotion(record)
}

// promotionRefused prefers the stored result of a concurrent identical promotion over cause.
func (o *OrchestratorService) promotionRefused(repo ports.IdempotencyRepository, key, requestHash string, cause error) (ports.PromoteResult, bool, error) {
	result, replayed, err := o.replayPromotion(repo, key, requestHash)
	if err != nil || replayed {
		return result, replayed, err
	}
	return ports.PromoteResult{}, false, cause
}

// decodeReplayedPromotion turns a stored record into the replayed response.
func decodeReplayedPromotion(record ports.IdempotencyRecord) (ports.PromoteResult, bool, error) {
	result, err := decodePromoteResult(record.ResultJSON)
	if err != nil {
		return ports.PromoteResult{}, false, err
	}
	return result, true, nil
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

// canonicalEnvelope is the stable shape that is hashed for every operation.
type canonicalEnvelope struct {
	Operation string `json:"operation"`
	Request   any    `json:"request"`
}

// canonicalRequestHash hashes the operation together with its stable request data.
func canonicalRequestHash(operation string, request any) (string, error) {
	body, err := json.Marshal(canonicalEnvelope{Operation: operation, Request: request})
	if err != nil {
		return "", fmt.Errorf("marshal canonical request: %w", err)
	}
	return hashBody(body), nil
}

// promoteRequestHash fingerprints a promotion. The request holds only a string,
// which always marshals, so unlike canonicalRequestHash it cannot fail.
func promoteRequestHash(taskID string) string {
	body, _ := json.Marshal(canonicalEnvelope{Operation: "promote", Request: canonicalPromoteRequest{TaskID: taskID}})
	return hashBody(body)
}

// hashBody returns the hex SHA-256 of body.
func hashBody(body []byte) string {
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:])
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

// encodePromoteResult serializes the response stored for replays. The result
// holds only a bool and a string, so marshalling cannot fail.
func encodePromoteResult(result ports.PromoteResult) string {
	data, _ := json.Marshal(result)
	return string(data)
}

// decodePromoteResult restores the persisted response for a repeated promotion.
func decodePromoteResult(encoded string) (ports.PromoteResult, error) {
	var result ports.PromoteResult
	if err := json.Unmarshal([]byte(encoded), &result); err != nil {
		return ports.PromoteResult{}, fmt.Errorf("orchestrator: decode idempotent promotion result: %w", err)
	}
	return result, nil
}
