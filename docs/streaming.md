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
