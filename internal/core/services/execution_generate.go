package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"regexp"
	"strings"
	"time"
)

// errEmptyResponse is returned when a provider answers successfully but with no
// usable text. Treating it as a failed attempt lets the fallback chain and retry
// logic engage instead of "completing" a task with an empty file.
var errEmptyResponse = errors.New("provider returned an empty response")

// errToolCallOnly is returned when a provider answers with nothing but tool-call markup. The daemon offers
// the model no tools, so nothing would run that call and no text was produced.
var errToolCallOnly = errors.New("provider answered only with tool-call markup and no text")

// toolCallMarkup matches the tool-call envelopes models emit as plain text: <tool_call>, <function_calls>,
// <tool_use>, <|tool_call|> and Mistral's [TOOL_CALLS] followed by a JSON list.
var toolCallMarkup = regexp.MustCompile(`(?s)<(tool_call|function_calls|tool_use)>.*?</(tool_call|function_calls|tool_use)>|<\|tool_call\|>.*?<\|/tool_call\|>|\[TOOL_CALLS\]\s*\[.*\]`)

// nonEmpty turns a blank successful reply into errEmptyResponse, and a reply of only tool-call markup into
// errToolCallOnly. Both count as a failed attempt, so retry and the fallback chain engage.
func nonEmpty(code string, err error) (string, error) {
	if err != nil {
		return code, err
	}
	if strings.TrimSpace(code) == "" {
		return "", errEmptyResponse
	}
	if strings.TrimSpace(toolCallMarkup.ReplaceAllString(code, "")) == "" {
		return "", errToolCallOnly
	}
	return code, nil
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

// executeGeneration dispatches to Chat (when sessionRepo is set) or GenerateCode,
// with retry on transient failures. On fatal failure it persists StatusFailed.
// On success with a sessionRepo it appends the user and assistant messages to the session.
func (o *OrchestratorService) executeGeneration(run *runHandle, task domain.Task, llm ports.LLMClient, prompt string, sessionHistory []domain.Message) (string, error) {
	var (
		code string
		err  error
		op   = "generate code"
	)
	if o.sessionRepo != nil {
		// Build the chat history using the already-loaded session (no second DB call).
		userMsg := domain.Message{Role: domain.RoleUser, Content: prompt, CreatedAt: time.Now()}
		history := append(append([]domain.Message(nil), sessionHistory...), userMsg)
		op = "chat"
		code, err = nonEmpty(o.liveChat(run.ctx, task.ID, llm, history))
	} else {
		code, err = nonEmpty(o.liveGenerate(run.ctx, task.ID, llm, prompt))
	}
	if run.ctx.Err() != nil {
		o.finishInterrupted(task, run)
		return "", run.ctx.Err()
	}
	if err != nil {
		return "", o.failGeneration(task, llm, op, err)
	}
	return code, nil
}

// failGeneration handles a failed model call: the task is queued for another try when it has any
// left, otherwise it fails with the provider and error in its log. It returns err.
func (o *OrchestratorService) failGeneration(task domain.Task, llm ports.LLMClient, op string, err error) error {
	log.Printf("orchestrator: %s for task %s: %v", op, task.ID, err)
	if o.requeueForRetry(task) {
		return err
	}
	o.logAndSetStatus(task.ID, domain.StatusFailed, fmt.Sprintf("failed via %s: %v", llm.ProviderName(), err))
	return err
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
