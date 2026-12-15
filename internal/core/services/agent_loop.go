package services

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// The agentic loop turns a task into a bounded conversation in which the model
// may read and write files and run the task's verification command.
//
// Protocol (provider-agnostic, plain text so every LLMClient can speak it): the
// model answers each turn with one or more fenced blocks
//
//	```nexus-tool
//	{"tool":"write_file","path":"internal/x.go","content":"..."}
//	```
//
// and the engine replies with the results of those calls. Tools:
//
//	read_file   {path}            read a file inside the project
//	write_file  {path, content}   create or replace a file inside the project
//	edit_file   {path, old, new}  replace the one occurrence of old with new
//	verify      {}                run the task's verification command
//	finish      {summary}         declare the task done (re-verified if configured)
//
// Sandbox: file access goes through ports.FileWriter, whose path rules reject
// absolute paths, ".." escapes and symlinks leading out of the project. There is
// deliberately no tool that runs arbitrary commands; only the verification
// command the task was submitted with can be executed.
//
// Limits: at most MaxAgentTurns model calls (default defaultAgentTurns, never more
// than hardMaxAgentTurns), at most maxCallsPerTurn tool calls per reply, each
// observation is truncated to maxObservationBytes, and the transcript must stay
// inside the provider's context window. Cancelling the task (or stopping the
// daemon) aborts the loop between and during model calls. A task re-queued after
// a daemon restart starts over from the first turn; files already written stay.
const (
	defaultAgentTurns   = 8
	hardMaxAgentTurns   = 25
	maxCallsPerTurn     = 8
	maxObservationBytes = 16 << 10
)

var toolBlock = regexp.MustCompile("(?s)```nexus-tool\\s*\n(.*?)```")

// agentCall is one tool invocation decoded from a model reply.
type agentCall struct {
	Tool    string `json:"tool"`
	Path    string `json:"path"`
	Query   string `json:"query"`
	Content string `json:"content"`
	Old     string `json:"old"`
	New     string `json:"new"`
	Summary string `json:"summary"`
}

// agentSystemPrompt tells the model how to act: which tools exist, how to call them and when it is done.
// It is strictly static and byte-identical across tasks to maximize prompt caching on frontier models.
func agentSystemPrompt(canVerify, canExplore bool) string {
	var sb strings.Builder
	sb.WriteString("You are a software engineering agent working inside the project directory. ")
	sb.WriteString("Act by replying with fenced blocks, each holding one JSON tool call:\n\n")
	sb.WriteString("```nexus-tool\n{\"tool\":\"read_file\",\"path\":\"relative/path\"}\n```\n\n")
	sb.WriteString("Tools: read_file {path}; write_file {path, content} (whole file); ")
	sb.WriteString("edit_file {path, old, new} (replaces the single exact occurrence of old; prefer it for small changes); ")
	if canExplore {
		sb.WriteString("list_dir {path} (lists directory entries, empty path for project root); ")
		sb.WriteString("search_files {query} (searches filenames and file contents); ")
	}
	if canVerify {
		sb.WriteString("verify {} runs the project's verification command; ")
	}
	sb.WriteString("finish {summary} when the work is complete. ")
	sb.WriteString("Paths are relative to the project root. You receive the results of your calls in the next message. ")
	sb.WriteString("Read before you edit, write complete files, and call finish only when done.")
	return sb.String()
}

// parseToolCalls extracts the tool calls from a reply. Malformed blocks are
// reported back to the model as errors instead of being silently skipped.
func parseToolCalls(reply string) (calls []agentCall, problems []string) {
	for _, m := range toolBlock.FindAllStringSubmatch(reply, -1) {
		var c agentCall
		if err := json.Unmarshal([]byte(strings.TrimSpace(m[1])), &c); err != nil {
			problems = append(problems, fmt.Sprintf("invalid tool call JSON: %v", err))
			continue
		}
		calls = append(calls, c)
	}
	return calls, problems
}

// truncateObservation cuts a tool's output to the size the model is shown.
func truncateObservation(s string) string {
	if len(s) <= maxObservationBytes {
		return s
	}
	return s[:maxObservationBytes] + fmt.Sprintf("\n[... truncated, %d more bytes]", len(s)-maxObservationBytes)
}

// agentTurnLimit is how many turns a task's agent loop may take: the task's own limit within the hard
// maximum, else the default.
func agentTurnLimit(task domain.Task) int {
	switch {
	case task.MaxAgentTurns <= 0:
		return defaultAgentTurns
	case task.MaxAgentTurns > hardMaxAgentTurns:
		return hardMaxAgentTurns
	}
	return task.MaxAgentTurns
}

// agentRun is the mutable state of one loop.
type agentRun struct {
	o              *OrchestratorService
	task           domain.Task
	policy         domain.ProjectPolicy
	written        []string
	wroteTest      bool // a test file has been written in this run (tests-first rule)
	verifyFailed   bool
	lastVerifyErr  string
	failedAttempts []string
	forks          errorTracker

	run      *runHandle
	chain    []ports.LLMClient // the candidates, best first
	provider int               // the index in chain of the provider that is asked
	msgs     []domain.Message  // the transcript so far
}

// runAgentLoop drives the loop to a terminal task status. It returns true like
// the other execution paths (the task was consumed).
func (o *OrchestratorService) runAgentLoop(run *runHandle, task domain.Task, chain []ports.LLMClient, prompt string, policy domain.ProjectPolicy) bool {
	a := &agentRun{o: o, task: task, policy: policy, run: run, chain: chain}
	o.appendTaskLog(task.ID, fmt.Sprintf("routed to %s/%s first: %s", chain[0].ProviderName(), chain[0].ActiveModel(), routeReason(run, task)))
	_, canExplore := o.fileWriter.(ports.ProjectExplorer)
	userPrompt := prompt
	if task.TargetFile != "" {
		userPrompt = userPrompt + "\n\nPrimary target file: " + task.TargetFile
	} else if scoutBrief := o.runRepoScout(run.ctx, task); scoutBrief != "" {
		userPrompt = userPrompt + "\n\nRepository scout brief:\n" + scoutBrief
	}
	a.msgs = []domain.Message{
		{Role: domain.RoleSystem, Content: agentSystemPrompt(a.canVerify(), canExplore)},
		{Role: domain.RoleUser, Content: userPrompt},
	}
	limit := agentTurnLimit(task)
	for turn := 1; turn <= limit; turn++ {
		o.missionChanged(task.ID, func(m *domain.Mission) { m.Turn, m.MaxTurns = turn, limit })
		// No check of run.ctx here: every tool call is followed by one, and a cancel that lands later
		// makes the next model call fail at once, which is checked right after it.
		o.enforceBudgets(chain, policy)
		reply, settled := a.ask(turn)
		if settled {
			return true
		}
		a.msgs = append(a.msgs, domain.Message{Role: domain.RoleAssistant, Content: reply})

		results, settled := a.runReply(turn, reply)
		if settled {
			return true
		}
		if a.verifyFailed {
			a.verifyFailed = false
			a.failedAttempts = append(a.failedAttempts, truncateObservation(strings.TrimSpace(reply)))
			switch a.forks.Record(a.lastVerifyErr) {
			case forkRetry:
				a.stepUpProvider(turn)
			case forkEscalateAdvisor:
				if advice := o.consultAdvisor(run.ctx, task, a.lastVerifyErr, a.written, a.failedAttempts); advice != "" {
					results = append(results, "Advisor guidance (same error repeated twice — Attack the Premise):\n"+advice)
				}
				a.stepUpProvider(turn)
			case forkStop:
				return a.fail("agent stopped: same verification error repeated after advisor intervention")
			}
		}
		a.msgs = append(a.msgs, domain.Message{Role: domain.RoleUser, Content: strings.Join(results, "\n\n")})
	}
	return a.fail(fmt.Sprintf("agent stopped after %d turns without finishing", limit))
}

// routeReason says why the first candidate of a run's chain was chosen, for the task log.
func routeReason(run *runHandle, task domain.Task) string {
	switch {
	case task.ProviderName != "":
		return fmt.Sprintf("pinned by providerName %q", task.ProviderName)
	case len(run.ladder) > 0:
		return fmt.Sprintf("first rung of the project ladder for role %q", task.Role)
	default:
		return fmt.Sprintf("best order for role %q", task.Role)
	}
}

// fail records the reason and the files written so far, and fails the task.
func (a *agentRun) fail(reason string) bool {
	o := a.o
	a.persist()
	o.appendTaskLog(a.task.ID, reason)
	o.updateStatusAndEmit(a.task.ID, domain.StatusFailed)
	return true
}

// ask gets the model's reply for one turn from the current provider, moving on to the next one when it is
// cooling down, too small for the transcript or failing. settled is true when the task reached a
// terminal or waiting state instead (interrupted, held until a reset, too large, failed).
func (a *agentRun) ask(turn int) (reply string, settled bool) {
	o, task, run, chain := a.o, a.task, a.run, a.chain
	for {
		llm := chain[a.provider]
		if _, cooling := o.discovery.Cooldown(llm, time.Now()); cooling {
			if a.provider+1 < len(chain) {
				o.appendTaskLog(task.ID, fmt.Sprintf("agent turn %d: %s is cooling down; skipped", turn, llm.ProviderName()))
				a.provider++
				continue
			}
			if o.holdUntilReset(task, chain) {
				return "", true
			}
		}
		if l := llm.ContextLimit(run.ctx); l > 0 && estimateTokens(a.msgs) > l-o.maxResponseTokens {
			if a.provider+1 < len(chain) {
				o.appendTaskLog(task.ID, fmt.Sprintf("agent turn %d: transcript too large for %s; skipped", turn, llm.ProviderName()))
				a.provider++
				continue
			}
			o.appendTaskLog(task.ID, fmt.Sprintf("agent turn %d: transcript exceeds the context window of %s", turn, llm.ProviderName()))
			o.updateStatusAndEmit(task.ID, domain.StatusTooLarge)
			return "", true
		}
		out, err := nonEmpty(o.liveChat(run.ctx, task.ID, llm, a.msgs))
		if run.ctx.Err() != nil {
			o.finishInterrupted(task, run)
			return "", true
		}
		if err == nil {
			_ = o.recordSelectedProvider(task, llm) // recorded for the log; the turn needs no updated copy
			return out, false
		}
		o.appendTaskLog(task.ID, fmt.Sprintf("agent turn %d: provider %s failed: %v", turn, llm.ProviderName(), err))
		o.noteProviderError(llm, err)
		if a.provider+1 < len(chain) {
			a.provider++
			continue
		}
		if o.holdUntilReset(task, chain) {
			return "", true
		}
		return "", a.fail(fmt.Sprintf("agent turn %d: all providers failed (last: %v)", turn, err))
	}
}

// runReply runs the tool calls of one reply and returns the observations to show the model next. settled
// is true when the run ended: the task finished or was interrupted.
func (a *agentRun) runReply(turn int, reply string) (results []string, settled bool) {
	o, task, run := a.o, a.task, a.run
	calls, problems := parseToolCalls(reply)
	results = append(results, problems...)
	if len(calls) == 0 && len(problems) == 0 {
		results = append(results, "No tool call found. Reply with ```nexus-tool blocks, and call finish when done.")
	}
	if len(calls) > maxCallsPerTurn {
		results = append(results, fmt.Sprintf("only the first %d tool calls of a reply are run", maxCallsPerTurn))
		calls = calls[:maxCallsPerTurn]
	}
	for _, c := range calls {
		obs, done := a.execute(run, c)
		if run.ctx.Err() != nil {
			o.finishInterrupted(task, run)
			return nil, true
		}
		o.appendTaskLog(task.ID, fmt.Sprintf("agent turn %d: %s", turn, c.Tool+" "+c.Path))
		o.missionChanged(task.ID, func(m *domain.Mission) { m.Step = strings.TrimSpace(c.Tool + " " + c.Path) })
		if done {
			a.persist()
			o.appendTaskLog(task.ID, fmt.Sprintf("%s — completed via %s after %d turn(s), %d file(s) written at %s",
				obs, a.chain[a.provider].ProviderName(), turn, len(a.written), time.Now().UTC().Format(time.RFC3339)))
			o.updateStatusAndEmit(task.ID, domain.StatusCompleted)
			return nil, true
		}
		results = append(results, fmt.Sprintf("[%s %s]\n%s", c.Tool, c.Path, obs))
	}
	return results, false
}

// stepUpProvider moves to the next rung of the model ladder after a failed verification, when the ladder
// has one and it is in the chain.
func (a *agentRun) stepUpProvider(turn int) {
	cur := a.chain[a.provider]
	next := a.o.stepUp(a.run, cur)
	if next == cur {
		return
	}
	for idx, cand := range a.chain {
		if cand == next {
			a.o.appendTaskLog(a.task.ID, fmt.Sprintf("agent turn %d: verification failed on %s/%s: asking %s/%s (next rung up)",
				turn, cur.ProviderName(), cur.ActiveModel(), next.ProviderName(), next.ActiveModel()))
			a.provider = idx
			a.o.missionChanged(a.task.ID, func(m *domain.Mission) {
				m.Provider, m.Model, m.Reason = next.ProviderName(), next.ActiveModel(), "stepped up after a failed verification"
			})
			return
		}
	}
}
