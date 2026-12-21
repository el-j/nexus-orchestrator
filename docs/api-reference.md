# API Reference

> **Machine-readable contract:** `docs/contract/openapi.json` (REST), `docs/contract/mcp-tools.json` (MCP) and `docs/contract/surfaces.json` (CLIs, desktop, editor) are generated from the code and checked by a test. Use them to generate a client; this page explains them. See `docs/contract/README.md`.

## HTTP REST API

Base URL: `http://localhost:63987`

### Authentication and local-access protection

By default the daemon trusts local callers. Three layers protect it:

- **Bearer token (optional).** Set `NEXUS_API_TOKEN` (or rotate one via `PUT /api/config`) and every `/api/*`
  request except `/api/health`, `/api/howto`, `/api/capabilities` and `/.well-known/nexus.json` must send
  `Authorization: Bearer <token>`. The MCP server uses `NEXUS_MCP_TOKEN` the same way. `NEXUS_SERVICE_TOKENS` adds consumer tokens with `read`, `submit` or `admin` scopes ([scoped access](scoped-access.md)).
- **Browser origin check (always on).** A request carrying an `Origin` header that is not a local origin
  (`localhost`, `127.0.0.1`, `[::1]`, `wails://wails.localhost`) is rejected with `403`. This stops a web page
  you happen to visit from driving the daemon with a cross-site request. CLI tools, the MCP stdio proxy and
  `curl` send no `Origin` and are unaffected. Add trusted origins with `NEXUS_ALLOWED_ORIGINS`
  (comma-separated, e.g. `https://dash.example.com`).
- **Host check (loopback binds).** When `NEXUS_LISTEN_ADDR` is a loopback address, the `Host` header must be
  `localhost` or an IP literal, which defeats DNS-rebinding. `*.localhost` names (for example `nexus.localhost`) are also accepted. Add host names with `NEXUS_ALLOWED_HOSTS`; an entry such as `*.orb.local` matches real subdomains only. A
  daemon deliberately bound to all interfaces (containers, LAN) skips the Host check - set `NEXUS_API_TOKEN` there.

### Discovery

```
GET /.well-known/nexus.json
```

A public beacon (no token needed) that tells a tool or agent where everything is: `api.base_url`, `api.howto`,
`api.health`, `api.events`, and `mcp.endpoint`, the full URL of the MCP server on its separate port. The MCP
endpoint is built from `NEXUS_MCP_ADDR`; when that address has no host (`:63988`, `0.0.0.0:63988`) the host
you used to reach the REST API is reused. `mcp.endpoint` is omitted when the daemon does not know the address.

Error bodies use `{"error": "<message>"}`. The captured task-output endpoint also includes a stable
`code` field to distinguish its lifecycle and storage errors. Server faults (`5xx`) never include internal details.

### Submit Task

```
POST /api/tasks
```

Submit a new code-generation task to the queue.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "targetFile": "output.go",
  "instruction": "Write a function that sorts strings",
  "contextFiles": ["main.go", "utils.go"],
  "modelId": "codellama",
  "providerHint": "LM Studio",
  "command": "execute"
}
```

| Field           | Required | Description                                                                                                 |
| --------------- | -------- | ----------------------------------------------------------------------------------------------------------- |
| `projectPath`   | Yes      | Absolute path to the project directory                                                                      |
| `targetFile`    | No       | Relative path for the generated output file; single-shot capture also works without a target file           |
| `instruction`   | Yes      | Natural language prompt for the LLM                                                                         |
| `contextFiles`  | No       | List of files to include as context                                                                         |
| `modelId`       | No       | Constrain to a specific model                                                                               |
| `providerHint`  | No       | Prefer a specific provider by name                                                                          |
| `command`       | No       | Task type: `plan`, `execute`, or `auto` (default: `auto`)                                                   |
| `providerName`  | No       | Lock routing to this exact provider                                                                         |
| `role`          | No       | Routing tier: `architect`/`techlead` prefer frontier providers, `coder`/`tester`/`linter` prefer local ones |
| `priority`      | No       | 1 = high, 2 = medium (default), 3 = low                                                                     |
| `tags`          | No       | Free-form labels                                                                                            |
| `dependsOn`     | No       | List of task IDs that must reach `COMPLETED` before this task can be claimed                                |
| `agentic`       | No       | Run as a multi-turn tool loop (see below)                                                                   |
| `maxAgentTurns` | No       | Upper bound on model turns when `agentic` (default 8, max 25)                                               |
| `captureOutput` | No       | Opt in to durable retrieval of a single-shot result (default `false`; max 1,048,576 UTF-8 bytes)            |

**Optional header:** `Idempotency-Key` (1-128 characters; see the idempotency contract below).

**Response:** `201 Created`

```json
{ "task_id": "a1b2c3d4-e5f6-...", "status": "QUEUED" }
```

| Status | Meaning                                                                                    |
| ------ | ------------------------------------------------------------------------------------------ |
| `400`  | Body is not valid JSON                                                                     |
| `400`  | `Idempotency-Key` is not 1-128 URL-safe ASCII characters                                   |
| `409`  | A live `Idempotency-Key` was reused for a different operation or canonical request         |
| `422`  | `command` is `execute` but the project has no completed `plan` task                        |
| `429`  | The queue is full (`queueCap`). Transient: honour the `Retry-After` header and retry later |

#### Idempotent submission and promotion

`Idempotency-Key` is optional on `POST /api/tasks` and `POST /api/tasks/{id}/promote`. Keys must be 1-128
ASCII characters from `A-Z`, `a-z`, `0-9`, `.`, `_`, `~`, and `-`. Keys are scoped daemon-wide across both
operations; reusing a live key for a different operation or request returns `409 Conflict`.

The request fingerprint is SHA-256 over stable JSON for the operation and its canonical request. Submit
canonicalization uses the task input fields that affect the submitted task, resolves `projectPath` to its
clean absolute path, treats an omitted `command` as `auto`, and treats omitted and empty arrays alike.
Generated task IDs and timestamps are excluded.

- A first keyed submit returns `201 Created`; a same-key, same-request replay returns `200 OK` with the
  original `task_id` and `QUEUED` response. A key with different content returns `409`.
- A keyed promotion returns `200 OK`; repeating it with the same key returns the original promotion result,
  even after the task has left its original status. A conflicting use of the key returns `409`.
- Requests without a key retain the existing response and behavior.
- `GET /api/tasks/by-key/{key}` returns the corresponding task (`200`) or `404` when the key is unknown,
  expired, or its task no longer exists. Invalid keys return `400`.

Keys are retained for 7 days by default. Set `NEXUS_IDEMPOTENCY_RETENTION` to a positive Go duration
(for example `168h`) to change the window. Expired keys are deleted at startup and lazily during keyed
operations/lookups; after expiry the key is treated as unused and lookup returns `404`.

#### Agentic tasks

With `"agentic": true` the model no longer answers once and has the answer written to
`targetFile`. Instead it works over several turns, replying each time with fenced
` ```nexus-tool ` blocks holding one JSON call each, and the daemon answers with the results:

| Tool           | Arguments            | Effect                                                                                                |
| -------------- | -------------------- | ----------------------------------------------------------------------------------------------------- |
| `read_file`    | `path`               | Returns the file (truncated to 16 KiB)                                                                |
| `write_file`   | `path`, `content`    | Creates or replaces a whole file                                                                      |
| `edit_file`    | `path`, `old`, `new` | Replaces the single exact occurrence of `old`; refused when `old` is missing or occurs more than once |
| `list_dir`     | `path`               | Lists entries in a directory under `projectPath` (empty path for project root)                        |
| `search_files` | `query`              | Case-insensitive search across filenames and file contents inside `projectPath`                       |
| `verify`       | none                 | Runs the task's `verificationCommand`                                                                 |
| `finish`       | `summary`            | Ends the task; refused while the verification command still fails                                     |

Safety: all file access is confined to `projectPath` (absolute paths, `..` and symlinks
that leave the project are rejected, and the model is told so). There is no tool that runs
an arbitrary command; only the `verificationCommand` the task was submitted with can run.
At most 8 calls of one reply are executed, the loop stops after `maxAgentTurns` turns
(status `FAILED`), the transcript must fit the provider's context window (otherwise
`TOO_LARGE`, or the next provider in the chain is used), and `DELETE /api/tasks/{id}`
aborts a turn that is in flight. A task re-queued by a daemon restart starts again from
the first turn; files already written remain.

---

### List Tasks

```
GET /api/tasks
```

Returns all pending (QUEUED or PROCESSING) tasks.

**Response:** `200 OK`

```json
[
  {
    "id": "...",
    "status": "QUEUED",
    ...
  }
]
```

---

### Get Task

```
GET /api/tasks/{id}
```

Retrieve a single task by ID.

**Response:** `200 OK` or `404 Not Found`

```json
{
  "id": "a1b2c3d4-...",
  "status": "COMPLETED",
  "logs": "completed via Ollama at ..."
}
```

### Get Task by Idempotency Key

```
GET /api/tasks/by-key/{key}
```

Resolve a keyed submit or promotion after a caller loses the original response. Returns the current task
with `200 OK`; returns `404 Not Found` for an unknown or expired key. MCP clients use the equivalent
`get_task_by_key` tool with an `idempotencyKey` argument.

### Promote Task

```
POST /api/tasks/{id}/promote
```

Optionally send `Idempotency-Key` to make retries safe. Both the initial promotion and an exact replay
return `200 OK`; reusing the key for another operation, task ID, or request returns `409 Conflict`. A task that
cannot be queued (not a draft, backlog, failed or cancelled task) returns `409 Conflict`. Without a key a repeated
promotion is therefore refused: read the task. See [task lifecycle and retry safety](task-lifecycle.md).

---

Task reads and lists contain task fields and operational logs, not captured result content.

---

### Get Captured Task Output

```
GET /api/tasks/{id}/output
```

Returns the immutable, versioned output snapshot only when the task was submitted with
`"captureOutput": true` and reached `COMPLETED`. The endpoint accepts no body and never reads a
client-supplied path.

```json
{
  "taskId": "a1b2c3d4-...",
  "version": 1,
  "byteLength": 34,
  "sha256": "<lowercase SHA-256 hex>",
  "capturedAt": "2026-12-04T14:30:00Z",
  "content": "package main\nfunc Answer() {}\n"
}
```

`content` is the exact UTF-8 string produced by Nexus's code-fence extraction for the final successful
single-shot generation, including a successful verification correction when one was needed. It is the
same value written to `targetFile`; without a target file the same extraction is used as the result.
Retrieval makes no model call. Agentic tasks (including no-target tasks automatically routed to agentic
execution for verification) cannot request capture. Captured tasks are executed by Nexus's single-shot
worker and cannot be claimed by an external AI session, because external status reports do not supply a
result payload.

The maximum is **1,048,576 UTF-8 bytes**, not characters. Content at the limit succeeds; content above
the limit or invalid UTF-8 fails the task without truncation or a successful output snapshot. Snapshot
insertion and the task's `COMPLETED` status are committed in one SQLite transaction. If a daemon stops
before that transaction, no output is exposed; a task left `PROCESSING` is re-queued by startup recovery
and may execute again. Once committed, the snapshot survives restart and later workspace edits or file
deletion. Legacy tasks and tasks submitted without capture return no output; the endpoint never falls
back to logs, SSE chunks or workspace files.

| HTTP  | `code`                   | Meaning                                                              |
| ----- | ------------------------ | -------------------------------------------------------------------- |
| `404` | `task_not_found`         | No task has this ID                                                  |
| `404` | `output_unavailable`     | Capture was not requested or no durable snapshot exists              |
| `409` | `task_not_terminal`      | The task has not reached a terminal state                            |
| `409` | `task_failed`            | The task failed (including output-size or write/persistence failure) |
| `409` | `task_cancelled`         | The task was cancelled                                               |
| `500` | `output_storage_failure` | The snapshot could not be read or verified                           |

Captured content may contain secrets or other sensitive generated material. Treat it as protected data:
the configured `NEXUS_API_TOKEN` is a daemon-wide credential, not project-level authorization or tenant
isolation. Keep the daemon network-restricted, use the existing Origin/Host guards, and secure database
files and backups. Snapshots have no automatic TTL or task-output delete endpoint; they remain until the
task/database is administratively deleted (task deletion cascades to its snapshot).

---

### Cancel Task

```
DELETE /api/tasks/{id}
```

Cancel a task. Which states can be cancelled:

| Task status                                            | What happens                                                                                                                                                                                 |
| ------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `QUEUED`, `WAITING`, `DRAFT`, `BACKLOG`, `NO_PROVIDER` | Moved to `CANCELLED` immediately.                                                                                                                                                            |
| `PROCESSING` (running in this daemon)                  | The in-flight provider request is **aborted**; the task becomes `CANCELLED` a moment later (watch the `task.cancelled` event). It is not retried and does not fall back to another provider. |
| `PROCESSING` (claimed by an external agent)            | Taken off the board as `CANCELLED`; the external agent cannot be interrupted.                                                                                                                |
| `COMPLETED`, `FAILED`, `CANCELLED`, `TOO_LARGE`        | Not cancellable.                                                                                                                                                                             |

When the daemon shuts down, a task that was running goes back to `QUEUED` (it is not marked failed).

**Response:** `204 No Content` on success, `404 Not Found` if the task doesn't exist, `409 Conflict` if its status cannot be cancelled.
Cancelling a task that is already `CANCELLED` answers `204` again, so a repeat after a lost response is safe. For a
running task `204` means the cancel was **accepted**; read the task for the outcome (see
[task lifecycle](task-lifecycle.md)).

---

### List Providers

```
GET /api/providers
```

Returns all registered LLM providers with their liveness status.

**Response:** `200 OK`

```json
[
  {
    "name": "LM Studio",
    "active": true,
    "activeModel": "codellama",
    "models": ["codellama", "deepseek-coder"]
  },
  {
    "name": "Anthropic",
    "active": true,
    "rateLimited": true,
    "rateLimitedUntil": "2026-10-16T14:00:00Z",
    "cooldownReason": "Anthropic: rate limited (429)"
  },
  {
    "name": "Ollama",
    "active": false
  }
]
```

`quota` is the plan's own reading of its allowance where the provider's client reports it (today the
Claude command-line tool): `window` (`five_hour`, `seven_day`), `utilization` (share used, 0 to 1),
`resetsAt`, `status`. It disappears once its window has reset. Routing tries a provider at or above the
project policy's `quotaThreshold` (default 0.9) after the others.

`rateLimited` is true while a provider cools down after a rate limit (HTTP 429), an exhausted quota (402,
or a 429 that says so) or an overload (503, 529). The engine skips it until `rateLimitedUntil`: the time the
provider gave in `Retry-After`, or a default (60 s rate limit, 30 s overload, 1 h quota). The cooldown is
per provider and model and is cleared by the next successful call.

---

### Usage ledger

```
GET /api/usage?since=24h
GET /api/usage?since=24h&projectPath=/path/to/project
```

Tokens and cost the models consumed, added up per provider, model and role. Every successful model call
whose provider reports its usage (Anthropic, Gemini, OpenAI-compatible, Ollama, and `claude` in
`stream-json` mode) is one record. `since` is a duration back from now (`90m`, `24h`, `7d`), an RFC 3339
time, or `all`; the default is 24 hours. `projectPath` optionally filters usage to a specific project repository. Largest consumers come first. `503` when the daemon has no ledger,
`400` for a bad `since`. The same data is the MCP tool `get_usage` and `nexus-cli usage --since 7d`.

**Response:** `200 OK`

```json
{
  "since": "2026-10-15T12:00:00Z",
  "totals": {
    "provider": "",
    "calls": 3,
    "inputTokens": 350,
    "outputTokens": 125,
    "cachedTokens": 30,
    "costUSD": 0.75
  },
  "usage": [
    {
      "provider": "Anthropic",
      "model": "claude-opus-5-5",
      "role": "architect",
      "calls": 2,
      "inputTokens": 300,
      "outputTokens": 120,
      "cachedTokens": 30,
      "costUSD": 0.75
    }
  ]
}
```

---

### Routing preview

```
GET /api/routing?projectPath=/abs/project&role=coder
```

How the daemon would order the candidate providers for a task of `role` in the project right now, without
running anything (a provider over its daily `budgets` entry is put on cooldown, as the next task would do): the project's model ladder for the role (`ladder` in `.nexus/policy.json`, cheapest
first), the order after the ladder, the cooldowns after limits and the plan quota readings
(`quotaThreshold`), each provider with its `rung` (`-1` when the ladder does not list it), `coolingUntil`
and `utilization`. `400` without `projectPath`, `503` when no provider is available. The same data is the
MCP tool `get_routing` and `nexus-cli routing --project P --role coder`.

---

### Project policy

```
GET /api/policy?projectPath=/abs/project
PUT /api/policy?projectPath=/abs/project
```

Reads and writes the project's `.nexus/policy.json`: the model `ladder` per role, the daily token `budgets`
per provider, `quotaThreshold`, `contextBudget`, `historyBudget`, and the rest of the file (`verify`, `rules`,
`maxFileLines`, `testsFirst`, `remember`, `planFiles`; see [rulebased-workflow.md](rulebased-workflow.md)).
`GET` answers `{"found": bool, "policy": {...}}` (`found` is false when the project has no file yet).
`PUT` takes the whole policy as the body, validates it and replaces the file (written atomically; a symbolic
link at that place is replaced, not followed); unknown fields and invalid values give `400` and leave the
file as it was. The daemon reads the file on every task, so a change applies to the next one, and a task
waiting for a budget that was raised starts again. `400` without `projectPath` or when it is not an absolute
path of a directory, `503` when the backend has no policy management. The policy is not an MCP tool:
agents read its effect through `get_routing` and `get_usage`. The same data is `nexus-cli policy show --project P`
and `nexus-cli policy set --project P --budget "Claude=300000" --ladder coder=Ollama/*,Anthropic/claude-sonnet*`,
and the **Project policy** card of the Providers view.

---

### Register Provider

```
POST /api/providers
```

Dynamically register a new cloud LLM provider.

**Request Body:**

```json
{
  "name": "My OpenAI",
  "kind": "openaicompat",
  "baseURL": "https://api.openai.com/v1",
  "apiKey": "sk-...",
  "model": "gpt-4o-mini"
}
```

| Field     | Required | Description                                                                                                       |
| --------- | -------- | ----------------------------------------------------------------------------------------------------------------- |
| `name`    | Yes      | Display name for the provider                                                                                     |
| `kind`    | Yes      | Provider type: `lmstudio`, `ollama`, `openaicompat`, `anthropic`, `gemini`, `localai`, `vllm`, `textgenui`, `cli` |
| `baseURL` | Yes      | API endpoint URL                                                                                                  |
| `apiKey`  | Depends  | Required for cloud providers                                                                                      |
| `model`   | No       | Default model to use                                                                                              |

**Response:** `201 Created` with the name and kind that were registered:

```json
{ "name": "My OpenAI", "kind": "openaicompat" }
```

This is not the status record that `GET /api/providers` returns (no `active`, no `models`): decode it as `{name, kind}`. An unknown kind answers `422`.

---

### Remove Provider

```
DELETE /api/providers/{name}
```

Deregister a provider by name.

**Response:** `204 No Content` or `404 Not Found`

---

### Get Provider Models

```
GET /api/providers/{name}/models
```

List available models from a specific provider.

**Response:** `200 OK`

```json
["codellama", "deepseek-coder", "llama3"]
```

---

### SSE Event Stream

```
GET /api/events
GET /api/events/latest
```

Server-Sent Events stream for real-time updates. Frames carry a JSON object whose `type` field says what
happened. Status frames also carry a numeric SSE `id:` and JSON `id`; `log` and `replay-gap` use named
SSE events.
The first frame is `{"type":"connected"}`.

`GET /api/events/latest` returns `{"id": N}` (zero before the first status event).
Use `?since=N` or `Last-Event-ID: N` to replay retained status notifications after N, in order,
before following live events; the header takes precedence. Invalid cursors return 400.
Successful metadata edits retain the existing status-type notification and receive a replay ID.
An `event: replay-gap` means history was discarded; reconcile via `GET /api/tasks/{id}`.
The bounded retention, delivery guarantees and configuration are described in
[streaming.md](streaming.md#replaying-task-statuses).

**Task events** (`{"type": "...", "taskId": "...", "status": "..."}`):

| `type`             | Description                                                            |
| ------------------ | ---------------------------------------------------------------------- |
| `task.queued`      | Task was added to the queue                                            |
| `task.processing`  | Task is being processed by an LLM                                      |
| `task.completed`   | Task completed successfully                                            |
| `task.failed`      | Task processing failed                                                 |
| `task.cancelled`   | Task was cancelled (also after aborting a running one)                 |
| `task.too_large`   | Task exceeded the context window                                       |
| `task.no_provider` | No provider available for the task                                     |
| `task.waiting`     | Every provider is cooling down: the task waits (`waitUntil`)           |
| `task.chunk`       | A piece of the reply (`text`) while the model writes it                |
| `task.restart`     | The attempt starts over (a fallback or a correction): clear the buffer |
| `task.draft`       | A draft was created                                                    |
| `task.backlog`     | A task was moved to the backlog                                        |
| `task.updated`     | Non-status update notification (when used; not replayed)               |
| `task.status`      | A foreign database writer stored an unrecognized status value          |

**Other events:**

| `type`                  | Payload                              | Description                                    |
| ----------------------- | ------------------------------------ | ---------------------------------------------- |
| `ai_session_changed`    | `aiSessionId`, `status`, `timestamp` | A session registered, heartbeated or went idle |
| `ai_session_terminated` | `aiSessionId`, `status`, `timestamp` | A session was terminated                       |
| `ai_activity_new`       | `activity` (an AI activity record)   | A new agent activity was observed              |
| `provider_discovered`   | `count`                              | A provider scan finished (refresh your list)   |

**Log frames** use a named event so they can be told apart:

```
event: log
data: {"timestamp":"2026-01-01T12:00:00Z","level":"info","source":"httpapi","message":"..."}
```

**Frame format:**

```
id: 42
data: {"id":42,"type":"task.completed","taskId":"abc-123","status":"COMPLETED"}
```

Slow clients are skipped rather than blocking the daemon. Cursor subscribers catch up from retained
status history; chunks and restarts remain lossy. After a replay gap, re-read task state.

---

### Health Check

```
GET /api/health
```

**Response:** `200 OK`

```json
{ "status": "ok" }
```

---

### Capabilities

```
GET /api/capabilities[?clientContract=MAJOR.MINOR.PATCH]
```

Public, like the health check: a client can ask before it authenticates. It answers what this daemon is and what it can and cannot do, so a client discovers capabilities instead of assuming them.

**Response:** `200 OK`

```json
{
  "service": "nexusOrchestrator",
  "build": { "version": "0.16.0", "commit": "abc1234", "buildDate": "2026-12-06T10:00:00Z" },
  "apiVersion": "1.0.0",
  "auth": { "active": "bearer", "modes": ["none", "bearer"] },
  "capabilities": [
    {
      "name": "idempotent-submit",
      "supported": true,
      "detail": "Idempotency-Key header on REST submit and promote, ..."
    },
    {
      "name": "per-client-identity",
      "supported": false,
      "detail": "no service tokens are configured, so all callers share one token; ..."
    }
  ],
  "compatibility": { "clientContract": "1.0.0", "compatible": true }
}
```

- `apiVersion` is the version of the published contract (`docs/contract/`). A client built against another **major** version, or against a newer **minor** version than the daemon serves, is reported as `"compatible": false` with a `reason`; the reply is still `200`, because the report is what was asked for. An older client of the same major always works.
- `compatibility` appears only when `clientContract` is sent.
- `auth.active` is `bearer` when an API token is set (environment or settings) and `none` otherwise.
- `per-client-identity` is `supported` only while `NEXUS_SERVICE_TOKENS` is set ([scoped access](scoped-access.md)); `artifact-handoff` is always supported ([artifact handoff](artifact-handoff.md)).
- Capabilities the daemon does not offer are listed with `"supported": false` and the reason. Names today: `idempotent-submit`, `event-replay`, `captured-output`, `task-claims`, `project-brain`, `workspaces`, `per-client-identity`, `artifact-handoff`.
- The same report is the MCP tool `get_capabilities`, `nexus capabilities` on the CLI, and `GetCapabilities` in the desktop app.

### Operations

`GET /api/ops[?projectPath=…]` (scope `read`) is the operator's view of the daemon. It always answers `200`: read `ready` and `services` in the body, because "the store is down" is a result, not a failure of the request. `nexus ops` exits non-zero when `ready` is false.

| Field                 | Meaning                                                                                                                                 |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `ready`, `services[]` | `store`, `providers` (at least one can take work), `ledger`, and with `projectPath` `brain`; each `{name, ready, detail}`               |
| `backlog`             | Task count per status                                                                                                                   |
| `errors`              | `failed` count and the last five failures: task ID, project, time, and the last log line with secrets removed and cut to 160 characters |
| `routing`             | Providers, how many can take work, how many are rate limited, and the names that cannot                                                 |
| `cost`                | Calls, tokens and cost of the last 24 hours from the usage ledger                                                                       |
| `ingestion`           | With `projectPath`: the project's brain status                                                                                          |

It carries no prompts, file contents or secrets. The same report is the MCP tool `get_operations` and `nexus ops`.

**Correlation IDs.** Every response has an `X-Request-ID` header. Send your own (letters, digits, `.`, `_`, `-`, up to 64 characters) to tie the daemon's log line to yours; anything else is replaced by a generated ID. The access log writes the method, **path only** (never the query string), status and that ID.

### Ingest Project Knowledge

```
POST /api/brain/ingest
```

Parses and ingests a markdown file into the project context brain.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "filePath": "CLAUDE.md"
}
```

`filePath` is resolved relative to `projectPath` when it is not absolute. Because the daemon reads the file
on the caller's behalf, the request is confined (the same rules apply to the MCP `ingest` tool, the CLI, and
the desktop app):

- the file, **after resolving symlinks**, must be inside `projectPath` (a symlink that points out is refused);
- it must be a regular file of at most **1 MiB**;
- anything below `.ssh`, `.gnupg`, `.aws`, `.kube`, `.azure`, `.docker` or `.git`, and files named `.env*`,
  `.netrc`, `.npmrc`, `id_rsa` or `id_ed25519` are refused even inside the project;
- `projectPath` must be an existing directory other than the filesystem root;
- to ingest shared templates that live elsewhere, list their directories in `NEXUS_INGEST_ALLOWED_DIRS`
  (separated like `PATH`).

**Response:** `200 OK`

```json
{
  "ingestedSections": 5
}
```

**Errors:** `403` when the path is refused (`{"error": "path not allowed: … is outside the project"}`), `404`
when the file does not exist, `400` when `projectPath` or `filePath` is missing.

---

### Store One Knowledge Entry

```
POST /api/brain/knowledge
```

Stores a single knowledge entry sent as JSON, without a file: a lesson learned, a convention, a glossary term.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "kind": "learning",
  "topic": "Quota",
  "content": "A 429 puts the provider on cooldown until its reset.",
  "source": "agent"
}
```

`kind` is one of `architecture`, `convention`, `file_map`, `learning`, `glossary`, `task_summary`. `projectPath`,
`kind`, `topic` and `content` are required. The entry gets an id, a token count and timestamps.

**Response:** `201 Created` with the stored entry. **Errors:** `400` for a missing field or an unknown kind, `413`
when `content` is larger than 1 MiB.

---

### Ingest Uploaded Content

```
POST /api/brain/ingest-content
```

Ingests markdown sent in the request instead of read from disk. This is what the dashboard and the desktop
app use for "Ingest File…": a browser file has no path the daemon could read, so its content is uploaded.
Nothing is read from the daemon's filesystem, so no path rules apply; the size limit does.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "name": "notes.md",
  "content": "# Notes\n\n## Architecture\n..."
}
```

`name` is only a label (stored as the source `upload:notes.md`; any directory part is dropped). `content`
is parsed like a `CLAUDE.md`: each `## ` section becomes a knowledge entry.

**Response:** `200 OK` with `{"ingestedSections": 3}`.

**Errors:** `400` when `projectPath` or `content` is missing, `413` when `content` is larger than 1 MiB, `501`
when the running brain service cannot ingest uploads.

---

### Get Brain Status

```
GET /api/brain/status?projectPath=/path/to/project
```

Returns the context token size, entry count, and initialization state.

**Response:** `200 OK`

```json
{
  "projectPath": "/path/to/project",
  "initialized": true,
  "entryCount": 12,
  "kindCounts": { "feature": 8, "architecture": 4 },
  "totalTokens": 850
}
```

---

### Get Project Context

```
POST /api/brain/context
```

Aggregates the top-level macro context for LLM system prompts.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "maxTokens": 400
}
```

**Response:** `200 OK`

```json
{
  "projectPath": "/path/to/project",
  "sections": [{ "kind": "architecture", "topic": "Layers", "content": "...", "tokens": 120 }],
  "suggestedFiles": ["internal/core/services/orchestrator.go"],
  "tokensUsed": 380,
  "tokenBudget": 400,
  "truncated": false
}
```

---

### Search Knowledge

```
GET /api/brain/search?projectPath=/path/to/project&q=auth&limit=5
```

Performs natural-language tokenized BM25 search against the SQLite FTS5 index, combined with optional vector cosine similarity via Reciprocal Rank Fusion (RRF) when embeddings are enabled (`NEXUS_EMBEDDING_URL`). Set `projectPath="*"` to search across all registered projects in the brain.

**Response:** `200 OK`

```json
{
  "results": [
    {
      "kind": "architecture",
      "topic": "Authentication Provider",
      "content": "...",
      "tokens": 85,
      "projectPath": "/path/to/project"
    }
  ]
}
```

`limit` is the maximum number of results (default 5). If `projectPath` is `*`, results span all indexed projects and each section includes its originating `projectPath`.

---

### Get Focused Context

```
POST /api/brain/focused-context
```

Get focused context for a project (or across all projects when `projectPath` is `"*"`) based on a specific question. Returns context sections most relevant to the question, bounded by a token budget.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "question": "How does authentication work?",
  "maxTokens": 400
}
```

| Field         | Required | Description                                     |
| ------------- | -------- | ----------------------------------------------- |
| `projectPath` | Yes      | Absolute path to the project directory          |
| `question`    | Yes      | Question to focus the context retrieval around  |
| `maxTokens`   | No       | Token budget for returned context (default 400) |

**Response:** `200 OK`

```json
{
  "projectPath": "/path/to/project",
  "sections": [...],
  "tokensUsed": 390,
  "tokenBudget": 400,
  "truncated": false
}
```

---

### Initialize Knowledge Base

```
POST /api/brain/init
```

Auto-ingest CLAUDE.md and initialize a project's knowledge base. Discovers and ingests the project's CLAUDE.md automatically.

**Request Body:**

```json
{
  "projectPath": "/path/to/project",
  "claudeMDPath": "/path/to/project/CLAUDE.md"
}
```

| Field          | Required | Description                                             |
| -------------- | -------- | ------------------------------------------------------- |
| `projectPath`  | Yes      | Absolute path to the project directory                  |
| `claudeMDPath` | No       | Explicit path to CLAUDE.md (auto-discovered if omitted) |

**Response:** `200 OK`

```json
{
  "ingestedSections": 8
}
```

---

### List Knowledge Entries

```
GET /api/brain/knowledge?projectPath=/path/to/project&kind=architecture
```

List all knowledge entries for a project, with optional filtering by kind.

**Query Parameters:**

| Parameter     | Required | Description                                               |
| ------------- | -------- | --------------------------------------------------------- |
| `projectPath` | Yes      | Absolute path to the project directory                    |
| `kind`        | No       | Filter by knowledge kind (e.g. `feature`, `architecture`) |

**Response:** `200 OK`

```json
[
  {
    "id": "1",
    "title": "Hexagonal Architecture",
    "kind": "architecture",
    "source": "CLAUDE.md",
    "tokens": 120
  }
]
```

---

### Delete Knowledge Entry

```
DELETE /api/brain/knowledge/{id}
```

Delete a single knowledge entry by its ID.

**Response:** `204 No Content` on success, `404 Not Found` if the entry does not exist.

---

### Get File Map

```
GET /api/brain/file-map?projectPath=/path/to/project&focusArea=authentication
```

Get file path map for a project, optionally filtered to a focus area.

**Query Parameters:**

| Parameter     | Required | Description                                      |
| ------------- | -------- | ------------------------------------------------ |
| `projectPath` | Yes      | Absolute path to the project directory           |
| `focusArea`   | No       | Narrow the map to files relevant to a focus area |

**Response:** `200 OK`

```json
{
  "projectPath": "/path/to/project",
  "files": ["internal/auth/handler.go", "internal/auth/service.go"]
}
```

---

### Export, Purge and Refresh Knowledge

How long knowledge lives and where it came from: see [knowledge lifecycle](knowledge-lifecycle.md).

```
GET /api/brain/export?projectPath=/path/to/project
```

Every entry of the project with its `source` (`file:<path in the project>`, `upload:<name>`, or none for a hand-written entry) and the sha256 `contentHash` of its content. Embeddings are not exported. **Response:** `200 OK` with `{version, projectPath, exportedAt, count, entries[]}`.

```
POST /api/brain/knowledge/purge
{"projectPath": "/path/to/project", "kind": "learning", "source": "file:*", "olderThanDays": 90}
```

Deletes the entries the filters select; every filter that is set must match. `source` matches exactly, or as a prefix when it ends in `*`. `{"projectPath": "...", "all": true}` deletes the whole project's knowledge; `all` cannot be combined with a filter, and a purge with no filter and no `all` is refused with `400`. **Response:** `200 OK` with `{"deleted": N}`.

```
POST /api/brain/refresh
{"projectPath": "/path/to/project", "dryRun": true}
```

Re-reads the files the project's knowledge came from. Each source is reported as `unchanged`, `changed`, `missing`, `failed` (with `error`) or `not-refreshable` (uploads and hand-written entries). Unless `dryRun`, changed files are applied: new sections are added, edited ones replaced, sections that left the file removed; a missing file keeps its entries. The report also says `hybridSearch` (an embedding provider is configured; without one search is BM25 only), `totalEntries`, `embeddedEntries` and `problems` (sources missing or failed). **Response:** `200 OK`; `400` for a request without a project.

---

### Backlog and planning

| Route                                 | Purpose                                                                                                                                                                        |
| ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET /api/tasks/all`                  | Tasks newest first, drafts and cancelled ones included. Optional `projectPath`, `limit` (default 1000, at most 5000) and `offset`; the total is in the `X-Total-Count` header. |
| `POST /api/tasks/draft`               | Create a backlog draft that does not enter the execution queue.                                                                                                                |
| `GET /api/tasks/backlog?projectPath=` | Drafts and backlog items for a project, by priority.                                                                                                                           |
| `POST /api/tasks/{id}/promote`        | Move a draft, backlog, failed or cancelled task into the active queue.                                                                                                         |
| `PUT /api/tasks/{id}`                 | Update a task's instruction, priority, provider, tags or status.                                                                                                               |

### Provider discovery and configuration

| Route                                 | Purpose                                                                                                                                                                                      |
| ------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/providers/discovered`       | Local and cloud backends found by the last scan.                                                                                                                                             |
| `POST /api/providers/discovered/scan` | Run a fresh scan.                                                                                                                                                                            |
| `POST /api/providers/promote/{id}`    | Turn a discovered provider into an active backend.                                                                                                                                           |
| `GET /api/providers/config`           | Stored provider configurations.                                                                                                                                                              |
| `POST /api/providers/config`          | Add a provider configuration (kind `lmstudio`, `ollama`, `openaicompat`, `anthropic`, `gemini`, `localai`, `vllm` or `cli`, see [delegating-subscriptions.md](delegating-subscriptions.md)). |
| `PUT /api/providers/config/{id}`      | Update a configuration.                                                                                                                                                                      |
| `DELETE /api/providers/config/{id}`   | Remove a configuration.                                                                                                                                                                      |

### Task coordination (for AI agents)

Agents that pull work from the queue instead of submitting it use these routes.
Each takes the agent's `sessionId` (see _AI sessions_ below).

| Route                            | Purpose                                                                                             |
| -------------------------------- | --------------------------------------------------------------------------------------------------- |
| `POST /api/tasks/{id}/claim`     | Claim a queued task. Body `{"sessionId"}`. `404` when the task or session is unknown.               |
| `PUT /api/tasks/{id}/status`     | Report the outcome. Body `{"sessionId","status","logs"}` where `status` is `COMPLETED` or `FAILED`. |
| `POST /api/tasks/{id}/heartbeat` | Keep a claimed task alive. Body `{"sessionId"}` (`session_id` is accepted for older clients).       |

### AI sessions

| Route                                  | Purpose                                                                                                                                                                                                                                                                                                                                                     |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /api/ai-sessions`                | Register an agent session (name, role, model, project). With `NEXUS_WORKSPACE_ROOTS` set, `projectPath` must be inside a root (`403` otherwise).                                                                                                                                                                                                            |
| `GET /api/ai-sessions`                 | List registered sessions.                                                                                                                                                                                                                                                                                                                                   |
| `DELETE /api/ai-sessions`              | Purge sessions that are disconnected; returns `{"deleted": n}`.                                                                                                                                                                                                                                                                                             |
| `GET /api/ai-sessions/discovered`      | Agents found on this machine (Claude, Cursor, Copilot, ...) that are not registered yet.                                                                                                                                                                                                                                                                    |
| `PATCH /api/ai-sessions/{id}`          | Choose the provider and model that do a session's work. Body `{"preferredProvider": "...", "preferredModel": "..."}`; both empty clears it. A task that carries the session's `aiSessionId` and names no provider runs on the choice; an explicit `providerName` on the task wins. `400` when the provider is not registered, `404` for an unknown session. |
| `DELETE /api/ai-sessions/{id}`         | Deregister a session.                                                                                                                                                                                                                                                                                                                                       |
| `POST /api/ai-sessions/{id}/heartbeat` | Keep a session alive; sessions silent for five minutes are marked disconnected.                                                                                                                                                                                                                                                                             |
| `POST /api/ai-sessions/{id}/terminate` | Disconnect a session and stop its agent process when Nexus discovered it. Body `{"force": true}` sends SIGKILL instead of SIGTERM.                                                                                                                                                                                                                          |
| `GET /api/ai-sessions/{id}/tasks`      | Tasks assigned to a session.                                                                                                                                                                                                                                                                                                                                |
| `POST /api/ai-sessions/{id}/delegate`  | Hand a session's work over to Nexus.                                                                                                                                                                                                                                                                                                                        |

### Missions

| Route               | Purpose                                                                                                                                                                                                                                                                                                                                                       |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/missions` | The tasks being worked on now, the oldest first: `taskId`, `title`, `projectPath`, `provider`, `model`, `reason` (why that provider), `phase`, `turn`, `maxTurns`, `verify`, `verifyAttempt`, `step`, `lastActivityAt`, `tail` (last 20 output lines). Derived while a task runs, never stored. The SSE event `mission.progress` (`taskId`) says one changed. |

### Logs, activity and plans

| Route                                          | Purpose                                                                              |
| ---------------------------------------------- | ------------------------------------------------------------------------------------ |
| `GET /api/logs`                                | Recent daemon log lines (the same stream the SSE endpoint carries).                  |
| `GET /api/activities`                          | Agent activity records. Query `agent`, `since` (RFC 3339) and `limit`.               |
| `GET /api/activities/timeline`                 | Activity grouped over time; `since` defaults to the last 24 hours.                   |
| `GET /api/plans/discovered?projectPath=`       | Plan files (`PLAN-*.md`, `TASKS.md`, ...) discovered in a project.                   |
| `POST /api/plans/discovered/scan?projectPath=` | Rescan and return the discovered plan files.                                         |
| `GET /api/brain/onboarding?projectPath=`       | A compact orientation for an agent joining the project; `maxTokens` limits its size. |

### Project Auto-Mode

Autonomous project loop (`syncing → planning → executing → verifying → repairing → learning → completed | failed | stopped`).

| Route                      | Purpose                                                                                                                                    |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST /api/auto/start`     | Start an Auto-Mode run for `projectPath`. Optional `goal`, `maxTasks`, `maxRepairLoops`, `verificationCommand`, `providerName`, `modelId`. |
| `GET /api/auto`            | List Auto-Mode runs (newest first). Optional `projectPath` query filter.                                                                   |
| `GET /api/auto/{id}`       | Fetch live status and progress for a single Auto-Mode run by ID.                                                                           |
| `POST /api/auto/{id}/stop` | Request cooperative cancellation of an active Auto-Mode run.                                                                               |

### Dashboard

```
GET /ui
```

Serves the embedded web dashboard with real-time task monitoring, task submission form, and provider management.

---

### OpenAI-compatible endpoint (`/v1`)

The daemon answers the OpenAI API on its REST port, so any tool that lets you set a base URL (Cursor, Cline,
Continue, Aider, scripts using an OpenAI SDK) can use Nexus as its model endpoint and, through it, your
subscriptions and local models.

```
GET  /v1/models
POST /v1/chat/completions      (stream: true for server-sent events)
```

- `model` is a role (`coder`, `architect`, `reviewer`, `planner`, `linter`), a provider name or a model id; the
  daemon routes it through the project's model ladder, cooldowns and quota readings, with failover.
- **Project memory.** Send `X-Nexus-Project: /path/to/project` and the model is shown that project's onboarding
  summary (stack, active plan, rules) and the knowledge entries that answer your last message, as a system
  message in front of the conversation. Without the header nothing is added.
- **Token.** When `NEXUS_API_TOKEN` is set it guards `/v1` like `/api`: use it as the API key
  (`Authorization: Bearer <token>`).
- Each answered call that reports tokens lands in the usage ledger (`GET /api/usage`) under its project.

```sh
export OPENAI_BASE_URL=http://localhost:63987/v1 OPENAI_API_KEY=$NEXUS_API_TOKEN
curl -s $OPENAI_BASE_URL/chat/completions -H "X-Nexus-Project: $PWD" -H 'Content-Type: application/json' \
  -d '{"model":"coder","messages":[{"role":"user","content":"where are the routes registered?"}]}'
```

## Workspaces

`NEXUS_WORKSPACE_ROOTS` is an optional OS path-list of absolute daemon-side roots.
Without it, existing project-path behavior is unchanged.

- `GET /api/workspaces` returns an array of `{workspaceId, path, exists, writable}`.
  The opaque ID is stable for the configured path; it is not an authorization token.
- `POST /api/workspaces/probe` accepts `{"workspaceId":"…","nonceFile":"…","nonce":"…"}`.
  The caller creates a file at `nonceFile`, relative to its own corresponding mount,
  containing an unpredictable 32–256 byte nonce, then sends the file name and exact
  contents. The daemon checks the file and independently writes, reads and deletes
  its own probe file. A mismatch or read-only daemon mount fails. The caller must
  delete its own nonce file in a finally/cleanup step.
- Wherever a call takes a project, supply `workspaceId` with a relative `projectPath`
  (use `.` for the root), or omit it and use an absolute daemon-side project path. This holds for task
  submit and draft, every other JSON body with a `projectPath`, the `projectPath` and `project` query
  of every read, and every MCP tool. A `workspaceId` without configured roots is `400`. See
  [project identity](project-identity.md).

The probe proves that this nonce was visible to both sides at that instant; it is
not a continuous mount guarantee. Workspace roots are not process or tenant isolation:
verification commands and tools execute with the daemon user's operating-system
permissions. Use containers and OS-level isolation for untrusted workloads.

## MCP Server

Base URL: `http://localhost:63988`

### Protocol

- **Standard**: JSON-RPC 2.0
- **Version**: `2024-11-05`
- **Endpoint**: `POST /mcp`
- **Health**: `GET /health`
- **Default Port**: 63988 (configurable via `NEXUS_MCP_ADDR`)
- **Tool profiles**: `tools/list` returns the `core` profile (the daily-workflow tools plus `search_tools` and `call_tool`) unless the URL says `?tools=all` or the daemon runs with `NEXUS_MCP_TOOLS=all`. `tools/call` accepts every tool in either profile. This keeps the definitions an agent pays for on every request small; see `docs/mcp-token-budget.md`.

### Available Tools

#### Tasks (17)

| Tool                   | Description                                                                                                                                                                                                                               | Parameters                                                                                                                                                   |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `submit_task`          | Submit a task; optional `idempotencyKey` makes retries safe; `captureOutput` opts in to a durable single-shot result                                                                                                                      | `projectPath`, `targetFile?`, `instruction`, `contextFiles?`, `command?`, `verificationCommand?`, `maxCorrectionTurns?`, `captureOutput?`, `idempotencyKey?` |
| `get_task_by_key`      | Resolve a submit or promotion result while its daemon-wide key is retained                                                                                                                                                                | `idempotencyKey`                                                                                                                                             |
| `get_task`             | Get task status and execution logs by ID; result content is not embedded                                                                                                                                                                  | `id`, `compact?`, `truncateLogs?`                                                                                                                            |
| `get_task_output`      | Return result metadata by default; exact content only with `includeContent=true` and a bounded `maxBytes` (no truncation)                                                                                                                 | `id`, `includeContent?`, `maxBytes?`                                                                                                                         |
| `wait_for_task`        | Block until a task has finished and return it; streams the reply as `notifications/progress` when asked (see below)                                                                                                                       | `id`, `timeoutSeconds`                                                                                                                                       |
| `get_missions`         | Live progress of the tasks being worked on now: provider and why, agent turn, latest step, verification state, output tail                                                                                                                | none                                                                                                                                                         |
| `get_queue`            | List all pending (QUEUED or PROCESSING) tasks (supports `compact` summary and `limit`)                                                                                                                                                    | `projectPath?`, `compact?`, `limit?`                                                                                                                         |
| `get_all_tasks`        | Return every task regardless of status (supports `compact` summary and `limit`)                                                                                                                                                           | `projectPath?`, `compact?`, `limit?`                                                                                                                         |
| `cancel_task`          | Cancel a pending task by ID                                                                                                                                                                                                               | `id`                                                                                                                                                         |
| `update_task`          | Update mutable fields on an existing task                                                                                                                                                                                                 | `id`, `instruction?`, `priority?`, `providerName?`, `modelId?`, `tags?`, `status?`                                                                           |
| `create_draft`         | Create a draft idea without entering the execution queue                                                                                                                                                                                  | `projectPath`, `instruction`, `targetFile?`, `providerName?`, `modelId?`, `priority?`, `tags?`                                                               |
| `get_backlog`          | List draft and backlog items for a project, ordered by priority (supports `compact` summary and `limit`)                                                                                                                                  | `projectPath`, `compact?`, `limit?`                                                                                                                          |
| `promote_task`         | Promote a task; optional `idempotencyKey` makes retries safe                                                                                                                                                                              | `id`, `idempotencyKey?`                                                                                                                                      |
| `claim_task`           | Claim a QUEUED task for execution by the specified AI session                                                                                                                                                                             | `task_id`, `session_id`                                                                                                                                      |
| `update_task_status`   | Report task completion or failure from executing AI session                                                                                                                                                                               | `task_id`, `session_id`, `status`, `logs?`                                                                                                                   |
| `heartbeat_task`       | Keep a PROCESSING task alive (prevents watchdog failure)                                                                                                                                                                                  | `task_id`, `session_id`                                                                                                                                      |
| `terminate_ai_session` | Disconnect a session and stop its agent process (SIGTERM or SIGKILL) — the process is only signalled when Nexus itself discovered it running (never PID ≤ 1, the daemon or its parent); otherwise the session is just marked disconnected | `session_id`, `force?`                                                                                                                                       |

#### Workspaces (1)

| Tool              | Description                                           | Parameters |
| ----------------- | ----------------------------------------------------- | ---------- |
| `list_workspaces` | List configured daemon roots and stable workspace IDs | none       |

**MCP result retrieval.** `get_task_output` defaults to metadata only. To explicitly fetch content,
pass `includeContent: true` and `maxBytes` from 1 through 1,048,576; a bound smaller than the stored
byte length returns an error and never truncates. `get_task` and `wait_for_task` never include captured
content. Live `wait_for_task` progress is lossy and is not the durable output.

**Live progress from `wait_for_task`.** Send `_meta.progressToken` in the `tools/call` request and
`Accept: text/event-stream`: the response then is an event stream. Each piece of the model's reply
is a `notifications/progress` event (`progress` counts up, `message` holds the text; a retry or the
next provider sends `↻ new attempt`), and the last event is the normal JSON-RPC result. Without the
token or the header the reply is plain JSON after the task ended. The stdio proxy and the legacy
`/sse` transport return the final result only. `timeoutSeconds` defaults to 300 (max 3600); on a
timeout the task comes back as it is with `"timedOut": true`.

#### AI Sessions (6)

| Tool                          | Description                                                                            | Parameters                                    |
| ----------------------------- | -------------------------------------------------------------------------------------- | --------------------------------------------- |
| `register_session`            | Announce external AI agent session for visualization & orchestration                   | `agent_name`, `project_path?`, `external_id?` |
| `get_ai_sessions`             | Return all external AI agent sessions registered with this daemon (supports `compact`) | `compact?`                                    |
| `deregister_ai_session`       | Soft-disconnect an AI agent session without killing process                            | `session_id`                                  |
| `heartbeat_ai_session`        | Refresh last-activity timestamp of an AI session to keep it alive                      | `session_id`                                  |
| `set_ai_session_preference`   | Choose the provider and model that do an AI session's work (empty provider clears it)  | `session_id`, `provider?`, `model?`           |
| `purge_disconnected_sessions` | Delete all disconnected AI sessions inactive for > 2 hours                             | —                                             |

#### Providers (7)

| Tool                     | Description                                                      | Parameters                                                  |
| ------------------------ | ---------------------------------------------------------------- | ----------------------------------------------------------- |
| `get_providers`          | List available LLM providers and models (supports `compact`)     | `compact?`                                                  |
| `discover_providers`     | Scan local system for installed AI providers/agents              | —                                                           |
| `promote_provider`       | Promote a discovered provider to an active LLM backend           | `id`                                                        |
| `list_provider_configs`  | List all persisted LLM provider configuration records            | —                                                           |
| `add_provider_config`    | Add a new LLM provider configuration and register when enabled   | `kind`, `name`, `base_url?`, `api_key?`, `enabled?`         |
| `update_provider_config` | Update an existing LLM provider configuration by ID              | `id`, `kind?`, `name?`, `base_url?`, `api_key?`, `enabled?` |
| `remove_provider_config` | Delete a persisted provider configuration and deregister adapter | `id`                                                        |

#### Brain / Knowledge (13)

| Tool                     | Description                                                                                                                       | Parameters                                              |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| `get_brain_status`       | Retrieve indexing status and entry count of project knowledge brain                                                               | `projectPath`                                           |
| `ingest_knowledge`       | Parse and ingest a markdown file (e.g. CLAUDE.md) into project knowledge base                                                     | `projectPath`, `filePath`                               |
| `get_project_context`    | Obtain base macro context representation of the project bounded by token budget                                                   | `projectPath`, `maxTokens?`                             |
| `get_focused_context`    | Query bounded context sections specific to a reasoning question                                                                   | `projectPath`, `question`, `maxTokens?`                 |
| `search_knowledge`       | Search project intelligence via BM25 matching                                                                                     | `projectPath`, `query`, `limit?`                        |
| `init_project`           | Auto-ingest CLAUDE.md and initialize a project's knowledge base in one step                                                       | `projectPath`                                           |
| `list_knowledge`         | List all knowledge documents stored for a project, optionally filtered by kind                                                    | `projectPath`, `kind?`                                  |
| `delete_knowledge`       | Delete a knowledge document by ID from the project repository                                                                     | `projectPath`, `id`                                     |
| `get_file_map`           | Retrieve cached file path map knowledge document for a project                                                                    | `projectPath`                                           |
| `export_knowledge`       | Export every knowledge entry of a project with its source and a content hash                                                      | `projectPath`                                           |
| `purge_knowledge`        | Delete the knowledge entries a filter selects (`kind`, `source`, `olderThanDays`) or all of a project                             | `projectPath`, `kind`, `source`, `olderThanDays`, `all` |
| `refresh_knowledge`      | Re-read the files a project's knowledge came from and report unchanged, changed, missing or failed sources; `dryRun` only reports | `projectPath`, `dryRun`                                 |
| `get_onboarding_context` | Token-budgeted (< 800 tokens) onboarding summary for agent bootstrap: stack, invariants, test commands, active plan and tasks     | `projectPath`, `maxTokens?`                             |

#### Discovery & System (12)

| Tool                    | Description                                                                              | Parameters             |
| ----------------------- | ---------------------------------------------------------------------------------------- | ---------------------- |
| `get_discovered_agents` | Return AI agent tools detected on the local system (Claude CLI, Copilot, etc.)           | —                      |
| `delegate_to_nexus`     | Delegate an AI agent session to the nexus task queue                                     | `session_id`           |
| `get_discovered_plans`  | Scan for plan/task/orchestration files in a project directory                            | `projectPath?`         |
| `howto`                 | Return a complete integration guide — all tools, workflow patterns, and endpoints        | —                      |
| `howto_brief`           | Ultra-compact integration guide (~200 tokens) for small-context models                   | —                      |
| `health`                | Check daemon reachable and operational                                                   | —                      |
| `get_capabilities`      | Daemon build, API version, auth mode and supported capabilities; checks a client version | `clientContract?`      |
| `get_operations`        | Readiness, backlog, failures, routing, 24h cost; ingestion with `projectPath`            | `projectPath?`         |
| `get_routing`           | How providers would be ordered for a role in a project: ladder, cooldowns, quota         | `projectPath`, `role?` |
| `get_usage`             | Tokens and cost per provider, model and role from the usage ledger                       | `since?`               |
| `search_tools`          | Find tools by keyword; up to 5 matches with their input schemas (the core profile lists few tools, this reaches the rest) |
| `call_tool`             | Run any tool by name, listed or not, as `tools/call` would                                 |

### Example: Submit Task via MCP

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "submit_task",
    "arguments": {
      "projectPath": "/path/to/project",
      "targetFile": "handler.go",
      "instruction": "Add error handling to the HTTP handler",
      "command": "execute"
    }
  }
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"id\":\"abc-123\",\"status\":\"QUEUED\"}"
      }
    ]
  }
}
```

### Example: Get Task Status via MCP

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_task",
    "arguments": {
      "id": "abc-123"
    }
  }
}
```

---

## Task Lifecycle

```
QUEUED → PROCESSING → COMPLETED
                    → FAILED
                    → TOO_LARGE (pre-flight)
                    → NO_PROVIDER (no backend)
                    → WAITING (every provider is cooling down) → QUEUED (at the reset time)
QUEUED, WAITING → CANCELLED (user cancellation)
```

A task moves through these states:

1. **QUEUED**: Submitted and waiting in the queue
2. **PROCESSING**: Picked up by the worker, LLM call in progress
3. **WAITING**: Every candidate provider reported a rate limit or an exhausted quota. The task is held until
   the earliest reset (`waitUntil`, a second after the time the provider gave) and then queued again by the
   daemon, also after a restart. It is not a failure and uses up no retry. A `task.waiting` event is published.
4. **Terminal state**: One of COMPLETED, FAILED, TOO_LARGE, NO_PROVIDER, or CANCELLED

---

## Environment Variables

| Variable                    | Default                      | Description                                                                                                                                     |
| --------------------------- | ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `NEXUS_DB_PATH`             | `~/.nexus/nexus.db`          | SQLite database file path                                                                                                                       |
| `NEXUS_LISTEN_ADDR`         | `127.0.0.1:63987`            | HTTP API listen address                                                                                                                         |
| `NEXUS_MCP_ADDR`            | `127.0.0.1:63988`            | MCP server listen address                                                                                                                       |
| `NEXUS_API_TOKEN`           | —                            | Require `Authorization: Bearer` on `/api/*`                                                                                                     |
| `NEXUS_VERIFY_ALLOW`        | — (no restriction)           | Programs a verification command may start with, comma-separated; see [execution policy](execution-policy.md)                                    |
| `NEXUS_MCP_TOKEN`           | —                            | Require `Authorization: Bearer` on the MCP API                                                                                                  |
| `NEXUS_ALLOWED_ORIGINS`     | —                            | Extra browser origins allowed (comma-separated)                                                                                                 |
| `NEXUS_ALLOWED_HOSTS`       | —                            | Extra `Host` names allowed on loopback binds; `*.suffix` matches subdomains                                                                     |
| `NEXUS_PROXY`               | —                            | Optional reverse proxy: `auto` (port 80, then 8080 to 8099, then any free port) or one port number; see [Reach Nexus by name](reach-by-name.md) |
| `NEXUS_INGEST_ALLOWED_DIRS` | —                            | Extra directories brain ingestion may read from                                                                                                 |
| `NEXUS_SCAN_INTERVAL`       | `30s`                        | Provider re-scan interval (must be > 0)                                                                                                         |
| `NEXUS_ADDR`                | `http://127.0.0.1:63987`     | Daemon URL used by `nexus` and `nexus-submit`                                                                                                   |
| `NEXUS_MCP_URL`             | `http://127.0.0.1:63988/mcp` | MCP endpoint used by `nexus-mcp-stdio`                                                                                                          |
| `NEXUS_OPENAI_API_KEY`      | —                            | OpenAI API key (enables OpenAI provider)                                                                                                        |
| `NEXUS_OPENAI_MODEL`        | `gpt-4o-mini`                | Default OpenAI model                                                                                                                            |
| `NEXUS_ANTHROPIC_API_KEY`   | —                            | Anthropic API key (enables Anthropic provider)                                                                                                  |
| `NEXUS_ANTHROPIC_MODEL`     | `claude-3-5-sonnet-20241022` | Default Anthropic model                                                                                                                         |
| `NEXUS_GITHUBCOPILOT_TOKEN` | —                            | GitHub Copilot token                                                                                                                            |
| `NEXUS_GITHUBCOPILOT_MODEL` | `gpt-4o`                     | Default GitHub Copilot model                                                                                                                    |
