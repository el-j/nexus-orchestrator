package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

var errContextTooLarge = errors.New("context too large")

// errEmptyResponse is returned when a provider answers successfully but with no
// usable text. Treating it as a failed attempt lets the fallback chain and retry
// logic engage instead of "completing" a task with an empty file.
var errEmptyResponse = errors.New("provider returned an empty response")

// nonEmpty turns a blank successful reply into errEmptyResponse.
func nonEmpty(code string, err error) (string, error) {
	if err == nil && strings.TrimSpace(code) == "" {
		return "", errEmptyResponse
	}
	return code, err
}

// statusEventType maps a TaskStatus to its corresponding EventType.
var statusEventMap = map[domain.TaskStatus]ports.EventType{
	domain.StatusQueued:     ports.EventTaskQueued,
	domain.StatusProcessing: ports.EventTaskProcessing,
	domain.StatusCompleted:  ports.EventTaskCompleted,
	domain.StatusFailed:     ports.EventTaskFailed,
	domain.StatusCancelled:  ports.EventTaskCancelled,
	domain.StatusTooLarge:   ports.EventTaskTooLarge,
	domain.StatusNoProvider: ports.EventTaskNoProvider,
	domain.StatusWaiting:    ports.EventTaskWaiting,
	domain.StatusDraft:      ports.EventTaskDraft,
	domain.StatusBacklog:    ports.EventTaskBacklog,
}

// statusEventType returns the event that announces a task status.
func statusEventType(s domain.TaskStatus) ports.EventType {
	return statusEventMap[s]
}

// emit publishes a TaskEvent if a broadcaster is configured.
// It acquires the mutex only to read the broadcaster pointer, then releases it
// before calling Broadcast so the hub's own lock is never nested under o.mu.
func (o *OrchestratorService) emit(taskID string, status domain.TaskStatus) {
	o.recordOutcome(taskID, status)
	o.dispatch(ports.TaskEvent{
		Type:   statusEventType(status),
		TaskID: taskID,
		Status: status,
	})
	switch status {
	case domain.StatusCompleted:
		o.signalWorker()
	case domain.StatusFailed, domain.StatusCancelled:
		o.failBlockedDependents(taskID, status)
	}
}

// ReplayTaskEvents exposes the repository's durable status-event window to
// inbound adapters without coupling the core service to SQLite.
func (o *OrchestratorService) ReplayTaskEvents(ctx context.Context, since int64) (ports.TaskEventReplay, error) {
	source, ok := o.repo.(ports.TaskEventReplaySource)
	if !ok {
		return ports.TaskEventReplay{}, fmt.Errorf("orchestrator: replay task events: durable event replay unavailable")
	}
	return source.ReplayTaskEvents(ctx, since)
}

// LatestTaskEventID returns the durable task status-event sequence high-water mark.
func (o *OrchestratorService) LatestTaskEventID(ctx context.Context) (int64, error) {
	source, ok := o.repo.(ports.TaskEventReplaySource)
	if !ok {
		return 0, fmt.Errorf("orchestrator: latest task event ID: durable event replay unavailable")
	}
	return source.LatestTaskEventID(ctx)
}

// failBlockedDependents marks any QUEUED task that depends on failedID as FAILED so dependency
// chains never deadlock when an upstream task fails or is cancelled.
func (o *OrchestratorService) failBlockedDependents(failedID string, depStatus domain.TaskStatus) {
	pending, err := o.repo.GetPending(o.dbCtx())
	if err != nil {
		return
	}
	for _, t := range pending {
		if t.Status != domain.StatusQueued || !containsString(t.DependsOn, failedID) {
			continue
		}
		ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), t.ID, domain.StatusQueued, domain.StatusFailed)
		if err != nil || !ok {
			continue
		}
		o.appendTaskLog(t.ID, fmt.Sprintf("not started: dependency %s ended with status %s", failedID, depStatus))
		o.emit(t.ID, domain.StatusFailed)
	}
}

// containsString reports whether slice contains target.
func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// activeTaskProvider returns the provider and model currently executing taskID in memory, if any.
func (o *OrchestratorService) activeTaskProvider(taskID string) (string, string) {
	o.runMu.Lock()
	h := o.running[taskID]
	o.runMu.Unlock()
	if h == nil {
		return "", ""
	}
	return h.primary()
}

// recordSelectedProvider persists the routed provider and model onto task so
// Mission Control, Auto-Mode, and CLI show which backend is running it.
func (o *OrchestratorService) recordSelectedProvider(task domain.Task, llm ports.LLMClient) domain.Task {
	prov, model := llm.ProviderName(), llm.ActiveModel()
	if task.ProviderName == prov && task.ModelID == model {
		return task
	}
	task.ProviderName = prov
	task.ModelID = model
	_ = o.repo.Update(o.dbCtx(), task)
	return task
}

// processNext takes the oldest queued task and runs it; it reports false when nothing was queued.
func (o *OrchestratorService) processNext() bool {
	task, err := o.repo.ClaimNextQueued(o.dbCtx())
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return false
		}
		log.Printf("orchestrator: claim next queued: %v", err)
		return false
	}

	run := o.beginRun(task.ID)
	defer o.endRun(task.ID)
	// A cancel can land between the claim and the registration above, when there is
	// no run to abort yet; honour it here instead of overwriting CANCELLED later.
	if cur, err := o.repo.GetByID(o.dbCtx(), task.ID); err == nil && cur.Status == domain.StatusCancelled {
		return true
	}

	chain, err := o.resolveProviderWithFallback(run.ctx, task)
	if err != nil || len(chain) == 0 {
		logMsg := "no provider available"
		if err != nil {
			logMsg = err.Error()
		}
		log.Printf("orchestrator: no provider for task %s (role=%q, model=%q): %s", task.ID, task.Role, task.ModelID, logMsg)
		if err2 := o.repo.UpdateLogs(o.dbCtx(), task.ID, logMsg); err2 != nil {
			log.Printf("orchestrator: update logs for task %s: %v", task.ID, err2)
		}
		if err2 := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusNoProvider); err2 != nil {
			log.Printf("orchestrator: update status for task %s: %v", task.ID, err2)
		}
		o.emit(task.ID, domain.StatusNoProvider)
		return true
	}
	var ladder []string
	chain, ladder = o.routeChain(chain, task)
	run.setRoute(chain, ladder)
	o.emit(task.ID, domain.StatusProcessing)

	prompt, sessionHistory, err := o.prepareChatPrompt(task)
	if err != nil {
		// prepareChatPrompt sets the task status internally before returning an error.
		return true
	}

	task, policy, prompt, err := o.applyProjectRules(run.ctx, task, chain, prompt)
	if err != nil {
		o.appendTaskLog(task.ID, "not started: "+err.Error())
		if err2 := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusFailed); err2 != nil {
			log.Printf("orchestrator: update status for task %s: %v", task.ID, err2)
		}
		o.emit(task.ID, domain.StatusFailed)
		return true
	}

	if !task.Agentic && o.commandRunner != nil && strings.TrimSpace(task.TargetFile) == "" && strings.TrimSpace(task.VerificationCommand) != "" {
		// Text cannot satisfy a check, and with no target file there is nowhere to write it: the model
		// works in the project itself.
		task.Agentic = true
		o.appendTaskLog(task.ID, "no target file and a check to pass: running as an agent that edits the project")
	}
	if task.Agentic {
		return o.runAgentLoop(run, task, chain, prompt, policy)
	}
	return o.executeWithFallbackChain(run, task, chain, prompt, sessionHistory)
}

// beginRun registers a task as running so CancelTask can abort it. Its context is
// a child of the service's base context, so Stop aborts it as well.
func (o *OrchestratorService) beginRun(taskID string) *runHandle {
	ctx, cancel := context.WithCancel(o.baseCtx)
	h := &runHandle{ctx: ctx, cancel: cancel}
	o.runMu.Lock()
	o.running[taskID] = h
	o.runMu.Unlock()
	return h
}

// endRun releases the resources of a finished run.
func (o *OrchestratorService) endRun(taskID string) {
	o.runMu.Lock()
	h := o.running[taskID]
	delete(o.running, taskID)
	o.runMu.Unlock()
	if h != nil {
		h.cancel()
	}
}

// abortRun asks the engine to stop generating for taskID on behalf of a user.
// It reports whether this engine was running the task.
func (o *OrchestratorService) abortRun(taskID string) bool {
	o.runMu.Lock()
	h := o.running[taskID]
	o.runMu.Unlock()
	if h == nil {
		return false
	}
	h.userCancelled.Store(true)
	h.cancel()
	return true
}

// finishInterrupted settles a task whose run was aborted. A task the user
// cancelled becomes CANCELLED; one interrupted by shutdown goes back to the queue
// so the next start picks it up (it was not the task's fault).
func (o *OrchestratorService) finishInterrupted(task domain.Task, run *runHandle) {
	if run.userCancelled.Load() {
		log.Printf("orchestrator: task %s cancelled while running", task.ID)
		o.appendTaskLog(task.ID, "cancelled by user while running")
		if err := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusCancelled); err != nil {
			log.Printf("orchestrator: update status for task %s: %v", task.ID, err)
		}
		o.emit(task.ID, domain.StatusCancelled)
		return
	}
	log.Printf("orchestrator: task %s interrupted by shutdown; re-queued", task.ID)
	if ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), task.ID, domain.StatusProcessing, domain.StatusQueued); err != nil {
		log.Printf("orchestrator: re-queue task %s: %v", task.ID, err)
	} else if ok {
		o.emit(task.ID, domain.StatusQueued)
	}
}

// tryGenerate dispatches to Chat (when sessionRepo is set) or GenerateCode for a single attempt.
func (o *OrchestratorService) tryGenerate(ctx context.Context, taskID string, llm ports.LLMClient, prompt string, sessionHistory []domain.Message) (string, error) {
	if o.sessionRepo != nil {
		userMsg := domain.Message{Role: domain.RoleUser, Content: prompt, CreatedAt: time.Now()}
		history := append(append([]domain.Message(nil), sessionHistory...), userMsg)
		return nonEmpty(o.liveChat(ctx, taskID, llm, history))
	}
	return nonEmpty(o.liveGenerate(ctx, taskID, llm, prompt))
}

// appendTaskLog appends a new log line to existing task logs without overwriting history.
func (o *OrchestratorService) appendTaskLog(taskID string, newEntry string) {
	entry := newEntry
	if existing, err := o.repo.GetByID(o.dbCtx(), taskID); err == nil && existing.Logs != "" {
		entry = existing.Logs + "\n" + newEntry
	}
	if err := o.repo.UpdateLogs(o.dbCtx(), taskID, entry); err != nil {
		log.Printf("orchestrator: update logs for task %s: %v", taskID, err)
	}
}

// executeWithFallbackChain attempts generation across an ordered chain of providers.
// On transient error or rate limit, it falls back to the next provider in the chain.
func (o *OrchestratorService) executeWithFallbackChain(run *runHandle, task domain.Task, chain []ports.LLMClient, prompt string, sessionHistory []domain.Message) bool {
	var lastErr error
	var tried []string
	allTooLarge := true

	for i, llm := range chain {
		if run.ctx.Err() != nil {
			o.finishInterrupted(task, run)
			return true
		}
		if cd, cooling := o.discovery.Cooldown(llm, time.Now()); cooling {
			logEntry := fmt.Sprintf("%s is cooling down until %s (%s); skipped", llm.ProviderName(), cd.until.Local().Format("15:04:05"), cd.reason)
			log.Printf("orchestrator: task %s: %s", task.ID, logEntry)
			o.appendTaskLog(task.ID, logEntry)
			allTooLarge = false
			lastErr = errors.New(logEntry)
			continue
		}
		if logEntry, tooLarge := o.contextTooLarge(run.ctx, llm, prompt, sessionHistory); tooLarge {
			log.Printf("orchestrator: task %s: %s", task.ID, logEntry)
			lastErr = errContextTooLarge
			continue
		}
		allTooLarge = false

		code, err := o.tryGenerate(run.ctx, task.ID, llm, prompt, sessionHistory)
		if run.ctx.Err() != nil {
			// Cancelled mid-generation: whatever came back (error or not) is discarded.
			o.finishInterrupted(task, run)
			return true
		}
		if err != nil {
			lastErr = err
			tried = append(tried, llm.ProviderName())
			o.noteProviderError(llm, err)
			logEntry := fmt.Sprintf("provider %s failed: %v", llm.ProviderName(), err)
			log.Printf("orchestrator: task %s: %s", task.ID, logEntry)
			o.appendTaskLog(task.ID, logEntry)
			continue
		}

		// Success!
		task = o.recordSelectedProvider(task, llm)
		o.discovery.ClearCooldown(llm)
		if i > 0 {
			failoverNote := fmt.Sprintf("[failover: primary provider failed, executed via %s]", llm.ProviderName())
			log.Printf("orchestrator: task %s: %s", task.ID, failoverNote)
			o.appendTaskLog(task.ID, failoverNote)
		}

		finalCode := o.writeAndVerifyTaskOutput(run, task, code, llm, sessionHistory)
		if finalCode != "" {
			o.recordExchange(task, prompt, finalCode)
		}
		return true
	}

	// All providers failed
	if allTooLarge && errors.Is(lastErr, errContextTooLarge) {
		logEntry := "context too large: all candidate providers exceeded context limits"
		_ = o.repo.UpdateLogs(o.dbCtx(), task.ID, logEntry)
		_ = o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusTooLarge)
		o.emit(task.ID, domain.StatusTooLarge)
		return true
	}
	if o.holdUntilReset(task, chain) || o.requeueForRetry(task) {
		return true
	}
	o.failAllProviders(task, tried, lastErr)
	return true
}

// contextTooLarge reports whether the history plus the prompt would not fit the provider's model with
// room left for the answer, and says so in a log line. A provider that does not state a limit fits all.
func (o *OrchestratorService) contextTooLarge(ctx context.Context, llm ports.LLMClient, prompt string, history []domain.Message) (string, bool) {
	limit := llm.ContextLimit(ctx)
	if limit <= 0 {
		return "", false
	}
	est := make([]domain.Message, len(history)+1)
	copy(est, history)
	est[len(history)] = domain.Message{Role: domain.RoleUser, Content: prompt}
	estimated := estimateTokens(est)
	if estimated <= limit-o.maxResponseTokens {
		return "", false
	}
	return fmt.Sprintf("context too large for %s: ~%d tokens estimated, model limit is %d (headroom %d)",
		llm.ProviderName(), estimated, limit, o.maxResponseTokens), true
}

// recordExchange appends the prompt and the answer to the project's chat session, when there is one.
func (o *OrchestratorService) recordExchange(task domain.Task, prompt, answer string) {
	if o.sessionRepo == nil {
		return
	}
	userMsg := domain.Message{Role: domain.RoleUser, Content: prompt, CreatedAt: time.Now()}
	assistantMsg := domain.Message{Role: domain.RoleAssistant, Content: answer, CreatedAt: time.Now()}
	if err := o.sessionRepo.AppendMessage(o.dbCtx(), task.ProjectPath, userMsg); err != nil {
		log.Printf("orchestrator: append user message for task %s: %v", task.ID, err)
	}
	if err := o.sessionRepo.AppendMessage(o.dbCtx(), task.ProjectPath, assistantMsg); err != nil {
		log.Printf("orchestrator: append assistant message for task %s: %v", task.ID, err)
	}
}

// failAllProviders fails the task after every provider of its chain failed, naming the ones that were
// tried and the last error.
func (o *OrchestratorService) failAllProviders(task domain.Task, tried []string, lastErr error) {
	failLog := fmt.Sprintf("all candidate providers failed: %s (last error: %v)", strings.Join(tried, ", "), lastErr)
	_ = o.repo.UpdateLogs(o.dbCtx(), task.ID, failLog)
	if err := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusFailed); err != nil {
		log.Printf("orchestrator: update status for task %s: %v", task.ID, err)
	}
	o.emit(task.ID, domain.StatusFailed)
}

// executeGeneration dispatches to Chat (when sessionRepo is set) or GenerateCode,
// with retry on transient failures. On fatal failure it persists StatusFailed.
// On success with a sessionRepo it appends the user and assistant messages to the session.
func (o *OrchestratorService) executeGeneration(run *runHandle, task domain.Task, llm ports.LLMClient, prompt string, sessionHistory []domain.Message) (string, error) {
	if o.sessionRepo != nil {
		// Build the chat history using the already-loaded session (no second DB call).
		userMsg := domain.Message{Role: domain.RoleUser, Content: prompt, CreatedAt: time.Now()}
		history := append(append([]domain.Message(nil), sessionHistory...), userMsg)
		code, err := nonEmpty(o.liveChat(run.ctx, task.ID, llm, history))
		if run.ctx.Err() != nil {
			o.finishInterrupted(task, run)
			return "", run.ctx.Err()
		}
		if err != nil {
			logEntry := fmt.Sprintf("failed via %s: %v", llm.ProviderName(), err)
			log.Printf("orchestrator: chat for task %s: %v", task.ID, err)
			if o.requeueForRetry(task) {
				return "", err
			}
			if err2 := o.repo.UpdateLogs(o.dbCtx(), task.ID, logEntry); err2 != nil {
				log.Printf("orchestrator: update logs for task %s: %v", task.ID, err2)
			}
			if err2 := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusFailed); err2 != nil {
				log.Printf("orchestrator: update status for task %s: %v", task.ID, err2)
			}
			o.emit(task.ID, domain.StatusFailed)
			return "", err
		}
		return code, nil
	}

	code, err := nonEmpty(o.liveGenerate(run.ctx, task.ID, llm, prompt))
	if run.ctx.Err() != nil {
		o.finishInterrupted(task, run)
		return "", run.ctx.Err()
	}
	if err != nil {
		logEntry := fmt.Sprintf("failed via %s: %v", llm.ProviderName(), err)
		log.Printf("orchestrator: generate code for task %s: %v", task.ID, err)
		if o.requeueForRetry(task) {
			return "", err
		}
		if err2 := o.repo.UpdateLogs(o.dbCtx(), task.ID, logEntry); err2 != nil {
			log.Printf("orchestrator: update logs for task %s: %v", task.ID, err2)
		}
		if err2 := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusFailed); err2 != nil {
			log.Printf("orchestrator: update status for task %s: %v", task.ID, err2)
		}
		o.emit(task.ID, domain.StatusFailed)
		return "", err
	}
	return code, nil
}

// noteProviderError puts a provider that reported a rate limit, an exhausted quota or an overload on
// cooldown until the time it gave (or a default), so the next tasks do not try it again first.
func (o *OrchestratorService) noteProviderError(llm ports.LLMClient, err error) {
	pe, ok := domain.AsProviderError(err)
	if !ok {
		return
	}
	if until := pe.CooldownUntil(time.Now()); !until.IsZero() {
		o.discovery.MarkCooldown(llm, until, pe.Kind, pe.Error())
	}
}
