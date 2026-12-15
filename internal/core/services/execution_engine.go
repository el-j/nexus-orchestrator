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

// claimNext takes the oldest queued task, or reports false when there is none or the queue cannot be read.
func (o *OrchestratorService) claimNext() (domain.Task, bool) {
	task, err := o.repo.ClaimNextQueued(o.dbCtx())
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) {
			log.Printf("orchestrator: claim next queued: %v", err)
		}
		return domain.Task{}, false
	}
	return task, true
}

// cancelledBeforeStart reports whether the task was cancelled after it was claimed.
func (o *OrchestratorService) cancelledBeforeStart(id string) bool {
	cur, err := o.repo.GetByID(o.dbCtx(), id)
	return err == nil && cur.Status == domain.StatusCancelled
}

// promoteToAgent turns a task that has a check to pass but no file to write into a task for an agent.
// Text cannot satisfy a check, and with no target file there is nowhere to write it: the model works
// in the project itself.
func (o *OrchestratorService) promoteToAgent(task domain.Task) domain.Task {
	if !task.Agentic && o.commandRunner != nil && strings.TrimSpace(task.TargetFile) == "" && strings.TrimSpace(task.VerificationCommand) != "" {
		task.Agentic = true
		o.appendTaskLog(task.ID, "no target file and a check to pass: running as an agent that edits the project")
	}
	return task
}

// processNext takes the oldest queued task and runs it; it reports false when nothing was queued.
func (o *OrchestratorService) processNext() bool {
	task, ok := o.claimNext()
	if !ok {
		return false
	}

	run := o.beginRun(task.ID)
	o.missions.begin(task, time.Now())
	defer o.endRun(task.ID)
	// A cancel can land between the claim and the registration above, when there is
	// no run to abort yet; honour it here instead of overwriting CANCELLED later.
	if o.cancelledBeforeStart(task.ID) {
		return true
	}
	if err := o.validateWorkspaceTask(task); err != nil {
		o.appendTaskLog(task.ID, "not started: "+err.Error())
		if err := o.repo.UpdateStatus(o.dbCtx(), task.ID, domain.StatusFailed); err != nil {
			log.Printf("orchestrator: update status for task %s: %v", task.ID, err)
		}
		o.emit(task.ID, domain.StatusFailed)
		return true
	}

	chain, err := o.resolveProviderWithFallback(run.ctx, task)
	if run.ctx.Err() != nil {
		// Aborted (user cancel or shutdown) while resolving: settle it instead of reporting NO_PROVIDER.
		o.finishInterrupted(task, run)
		return true
	}
	if err != nil || len(chain) == 0 {
		logMsg := "no provider available"
		if err != nil {
			logMsg = err.Error()
		}
		log.Printf("orchestrator: no provider for task %s (role=%q, model=%q): %s", task.ID, task.Role, task.ModelID, logMsg)
		o.logAndSetStatus(task.ID, domain.StatusNoProvider, logMsg)
		return true
	}
	var ladder []string
	chain, ladder = o.routeChain(chain, task)
	run.setRoute(chain, ladder)
	run.pinned = task.ProviderName != ""
	o.missionRouted(task, run)
	o.emit(task.ID, domain.StatusProcessing)

	prompt, sessionHistory, err := o.prepareChatPrompt(task)
	if err != nil {
		// prepareChatPrompt sets the task status internally before returning an error.
		return true
	}

	task, policy, prompt, err := o.applyProjectRules(run.ctx, task, chain, prompt)
	if err != nil {
		o.appendTaskLog(task.ID, "not started: "+err.Error())
		o.updateStatusAndEmit(task.ID, domain.StatusFailed)
		return true
	}

	task = o.promoteToAgent(task)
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
	o.missions.end(taskID)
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
		o.updateStatusAndEmit(task.ID, domain.StatusCancelled)
		return
	}
	log.Printf("orchestrator: task %s interrupted by shutdown; re-queued", task.ID)
	if ok, err := o.repo.UpdateStatusIfCurrent(o.dbCtx(), task.ID, domain.StatusProcessing, domain.StatusQueued); err != nil {
		log.Printf("orchestrator: re-queue task %s: %v", task.ID, err)
	} else if ok {
		o.emit(task.ID, domain.StatusQueued)
	}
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
		o.updateStatusAndEmit(task.ID, domain.StatusTooLarge)
		return true
	}
	if o.holdUntilReset(task, chain) || o.requeueForRetry(task) {
		return true
	}
	o.failAllProviders(task, tried, lastErr)
	return true
}

// failAllProviders fails the task after every provider of its chain failed, naming the ones that were
// tried and the last error.
func (o *OrchestratorService) failAllProviders(task domain.Task, tried []string, lastErr error) {
	failLog := fmt.Sprintf("all candidate providers failed: %s (last error: %v)", strings.Join(tried, ", "), lastErr)
	_ = o.repo.UpdateLogs(o.dbCtx(), task.ID, failLog)
	o.updateStatusAndEmit(task.ID, domain.StatusFailed)
}
