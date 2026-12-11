# Live output while a task runs

While a model writes its reply, the daemon publishes it on the event stream (`GET /api/events`,
server-sent events) next to the usual task status events. Subscribe once and you see the text as
it is generated instead of waiting for the task to finish.

## Events

| `type`         | Fields                  | Meaning                                                                       |
| -------------- | ----------------------- | ----------------------------------------------------------------------------- |
| `task.restart` | `taskId`                | A new attempt starts: throw away the text you collected for this task so far. |
| `task.chunk`   | `taskId`, `text`, `seq` | The next piece of the reply. `seq` counts from 1 within an attempt.           |

A restart is sent before **every** attempt: the first try, a retry, the next provider in the
fallback chain after a failure, and each turn of an agentic task. So a client needs only one rule:
on `task.restart` clear the buffer, on `task.chunk` append `text`.

## Replaying task statuses

Task status notifications have an increasing numeric SSE `id:` and JSON `id`. This includes
the existing status-type notification emitted by a successful task metadata edit, even when
the status is unchanged; it is recorded atomically with the edit. To start at the
current position, get `{"id": N}` from `GET /api/events/latest`, then subscribe with
`GET /api/events?since=N`. On reconnect, send the last processed ID as `Last-Event-ID`;
the header takes precedence over `since`. Cursors must be non-negative integers. Both
endpoints use the existing API authentication and origin policy.

Replay returns retained status notifications after the cursor in ID order, then follows live
events. Delivery is at least once: save the last processed ID and deduplicate by ID. If the
cursor is older than retained history, a named `replay-gap` event reports `since`, `oldestId`
and `latestId`; reconcile affected tasks using `GET /api/tasks/{id}` rather than assuming
the replay is complete. A gap can also occur within the retained range after a clock adjustment.
`oldestId` is zero when no events remain. The high-water mark
survives a restart, including when all retained events have expired.

A quiet stream sends the comment line `: keep-alive` every 15 seconds, so a proxy or client with an idle limit does not close it; clients ignore comment lines (EventSource does).

Retention defaults to 10,000 status events or 24 hours, whichever limit is reached first.
Set `NEXUS_EVENT_REPLAY_MAX_EVENTS` to a positive integer and
`NEXUS_EVENT_REPLAY_MAX_AGE` to a Go duration of at least `1ms`, such as `24h`, to configure it.
Without a cursor the stream begins at the current high-water mark and remains a live feed.
Status wakeups and periodic catch-up are resolved through the journal in commit order; duplicate, stale or uncommitted
wakeups are logged and do not produce status frames. A store read failure closes the stream (or
returns 503 before it starts); it never falls back to unnumbered status frames. `task.chunk`,
`task.restart` and non-status `task.updated` events remain live-only and unnumbered.

## Where you see it

- **VS Code**: the `Nexus Live Output` channel (command `Nexus: Show Live Task Output`) prints each
  running task's text under a `[task-id]` header and marks a restart with a line. Turn it off with
  `nexus.liveOutput.enabled`.
- **Desktop / web UI**: the task detail drawer shows a "Live output" block while the task is
  processing.
- **REST**: subscribe to `GET /api/events` yourself.
- **MCP**: the `wait_for_task` tool blocks until the task has finished. Send `_meta.progressToken`
  in the `tools/call` request and `Accept: text/event-stream`, and the response becomes an event
  stream: one `notifications/progress` per piece of the reply (`message` is the text, `progress`
  counts up, a restart sends `↻ new attempt`), then the normal result as the last event. Without
  the token or the header you get plain JSON when the task ends. A timeout (`timeoutSeconds`,
  default 300, max 3600) returns the task as it is with `"timedOut": true`; call it again to keep
  waiting. The legacy `/sse` transport and `nexus-mcp-stdio` return the final result only.

## Guarantees and limits

- The default task result and target-file behavior are unchanged. When `captureOutput: true` was
  explicitly requested for a single-shot task, Nexus separately persists the exact final extracted
  output after successful verification/correction; see the [durable output contract](api-reference.md#get-captured-task-output).
- Live `task.chunk` text is lossy progress, may include an attempt later replaced by a retry or
  correction, and is never the durable result. Subscribers can miss chunks; do not reconstruct or
  treat an SSE buffer as final output. Only a connected subscriber sees those live events.
- A subscriber that reads too slowly may miss events (the hub drops instead of blocking). A gap in
  `seq` tells you so; the finished task still holds the full result.
- Pieces that arrive within 50 ms of each other are joined into one chunk.
- A provider that cannot stream sends its whole reply as one chunk after it finishes.
- Providers that stream: OpenAI-compatible endpoints (OpenAI, the VS Code model bridge and other
  servers speaking `stream: true`), Ollama, Anthropic (Messages API `stream`), Gemini
  (`streamGenerateContent?alt=sse`) and LM Studio.
- A server that ignores the stream request and answers with a normal JSON reply still works: its
  reply arrives as one chunk.
- A stream that ends without its terminator (`[DONE]` / `done` / `message_stop` / a Gemini
  `finishReason`) counts as a failure, so the next provider takes over and a `task.restart`
  precedes its text.
- The same holds when no session store is configured (the single-prompt path): a provider that
  can stream receives the prompt as one user message and streams its reply.

## Real-service contract checks

Unit tests drive deterministic local SSE servers. Before a release, run the opt-in real-service
contract checks by supplying credentials or a local endpoint:

```sh
NEXUS_TEST_ANTHROPIC_KEY=sk-ant-... go test -v -run TestAnthropic_ChatStream_RealContract ./internal/adapters/outbound/llm_anthropic/
NEXUS_TEST_GEMINI_KEY=AIza...       go test -v -run TestGemini_ChatStream_RealContract ./internal/adapters/outbound/llm_gemini/
NEXUS_TEST_LMSTUDIO_URL=http://127.0.0.1:1234 go test -v -run TestLMStudio_ChatStream_RealContract ./internal/adapters/outbound/llm_lmstudio/
```
