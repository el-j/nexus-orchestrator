# Using nexusOrchestrator across all your projects

One daemon serves every project and every agent. You set it up once, introduce each project once,
and from then on agents ask the orchestrator for the project's context instead of you explaining it
again in every session.

## 1. Start it once

```sh
make start      # builds, then runs the daemon with ONE shared database: ~/.nexus/nexus.db
make status     # in another terminal: is it up, and which LLM providers does it see?
```

- The full UI (Mission Control, agents, providers, plans, history, brain, settings) is at
  <http://localhost:63987/app/>; the root redirects there. `make start` builds it when Node >= 22 is
  active (`nvm use`); without Node it serves only the light dashboard at <http://localhost:63987/ui>
  (queue and providers, nothing about agents or history). `make web` rebuilds the embedded UI by hand.
  MCP endpoint: <http://localhost:63988/mcp>.
- **Mission Control** answers "what is going on right now". The strip on top counts what runs, what is
  queued, what waits for a provider to recover (with the time) and what needs you. Below it, one card per
  task that is being worked on: its project, a running timer, the provider and why it was chosen, the agent
  turn, the latest step, the verification state and the last lines of the model's output (it holds still
  while the pointer is over it). A card turns amber after three minutes without activity. Switch to compact
  rows with **Rows** (remembered). **Next up** says why each queued task is not running, **Needs you**
  lists failures of the last day with Retry, and **All history** opens the full list. Press **n** (or
  **New task**) to submit a task. The same data is `GET /api/missions`, the MCP tool `get_missions` and
  `nexus-cli missions`.
- The same UI is the desktop app (`make build-gui`); the desktop app starts its own daemon, so do not run
  it next to `make start`.
- Every way of starting Nexus (`make start`, a bare `nexus-daemon`, the desktop app) now uses the
  same database, `~/.nexus/nexus.db`, unless `NEXUS_DB_PATH` says otherwise. (An older setup with a
  `nexus.db` in the current directory keeps using it until `~/.nexus/nexus.db` exists.)
- Prefer the desktop app or the VS Code extension? They run the same daemon; skip this step.

## 2. Connect your agents once

```sh
make connect                    # shows which agents on this machine can call Nexus (changes nothing)
nexus-cli connect --write       # adds the nexus MCP server to Antigravity, Cursor and Claude Code
```

An agent that is not connected cannot use Nexus: it can only edit files and the database around it,
which Nexus then shows as state it never ran. [how-work-reaches-nexus.md](how-work-reaches-nexus.md)
explains what each way in does. The VS Code extension connects the editor's own agent (below); Claude Desktop
uses `{"mcpServers": {"nexusOrchestrator": {"url": "http://localhost:63988/mcp"}}}`.

**With the VS Code extension installed** the editor's own agent is connected for you: in VS Code (1.101+)
the extension registers the Nexus server with VS Code's MCP support (Chat → Configure Tools); in
Antigravity it offers once to add the server to `~/.gemini/.../mcp_config.json` (setting
`nexus.mcp.autoConnect`: `ask`, `always`, `never`; command _Nexus: Connect This Editor's Agent_).
Reload the window afterwards.

## 3. Introduce each project once

```sh
make init-project PROJECT=/absolute/path/to/your/repo
```

This reads the project's `CLAUDE.md` (or `.claude/CLAUDE.md`), `AGENTS.md`, `GEMINI.md`, Copilot instructions, `README.md` and documentation files under `docs/**/*.md` (skipping `archive/`, `testdata/` and hidden folders), and stores each `## Section` as
knowledge, classified as architecture, file map, convention, learning or glossary. Notes:

- Sections with fewer than 20 characters of body are skipped, so a very short `CLAUDE.md` can
  produce `entryCount: 0`. Check with `nexus-cli brain status --project <path>`.
- Search within a project or across all registered projects using `nexus-cli brain search --all <query>` or the Web UI "All projects" toggle. Natural-language questions use tokenized FTS5 BM25 search, seamlessly enhanced with vector embeddings and Reciprocal Rank Fusion (RRF) when `NEXUS_EMBEDDING_URL` is configured.
- Add what the agents keep forgetting to instruction or documentation files, then re-run `make init-project`. Further knowledge can
  be added by an agent through the `ingest_knowledge` tool.

`make init-project` also writes `.nexus/policy.json` (default verification command, file-size limit,
tests-first, your rules); commit it and edit it. See [rulebased-workflow.md](rulebased-workflow.md).

## 4. Work

Agents pull context instead of you pasting it:

| Need                                    | MCP tool                                  |
| --------------------------------------- | ----------------------------------------- |
| Start-of-session summary for a project  | `get_onboarding_context`                  |
| Relevant knowledge for the task at hand | `get_focused_context`, `search_knowledge` |
| Project knowledge within a token budget | `get_project_context`                     |
| Where things live                       | `get_file_map`                            |
| Instructions for the agent itself       | `howto`, `howto_brief`                    |

Two ways to run tasks:

- **Agents coordinate through the queue.** An agent calls `register_session`, then `claim_task`,
  reports with `update_task_status` and keeps alive with `heartbeat_task`. Several agents can share
  one queue without taking the same task. `delegate_to_nexus` hands work to the orchestrator.
- **The orchestrator runs the task with a model.** Submit with `submit_task` (or
  `nexus-submit --project . --target path/file.go --task-file task.md --verify "go test ./..."`),
  watch it with `nexus-cli queue list` or the dashboard. Use `create_draft` and `promote_task` to
  park ideas in the backlog first.

Running tasks itself needs at least one LLM provider. LM Studio and Ollama on localhost are found
automatically; for hosted models set `NEXUS_ANTHROPIC_API_KEY`, `NEXUS_OPENAI_API_KEY`,
`NEXUS_GEMINI_API_KEY` or `NEXUS_GITHUBCOPILOT_TOKEN` before `make start`. `make status` lists what the
daemon found. Without a provider the queue and the agent-coordination flow still work.

## Optional: run a model directly

`nexus-model` is a separate, opt-in Go inference service. It does not replace LM Studio or
Ollama. Build it with `make build-model`, then start it in a terminal:

```sh
# Local GGUF file or a compatible safetensors checkpoint directory:
build/native/nexus-model --model /absolute/path/to/model.gguf

# Or explicitly download a compatible model on first start:
build/native/nexus-model --model hf:Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF:q4_k_m
```

The service listens only on loopback, by default at `127.0.0.1:63989`, and exposes an
OpenAI-compatible API. `--addr` can select another loopback address and port. While
the model downloads and loads, requests return HTTP 503; stop the process and start it
with another `--model` to switch. A shutdown during loading exits the service, but the
runtime does not support canceling an in-progress download in-process. Model downloads
are managed and verified by the
[goinfer runtime](https://github.com/townsendmerino/goinfer); check model licenses
and disk and memory requirements first. On Apple Silicon the build includes its Metal
backend; unsupported architectures, quantizations or hardware may fail or use CPU.
Some quantized MLX formats are not supported. The runtime can create model-sized
sidecar files next to local weights. This service is unauthenticated and is intended
only for a trusted local machine.

Register it using the existing provider configuration UI, MCP tool or REST API.
For example, after starting it:

```sh
curl -X POST http://127.0.0.1:63987/api/providers/config \
  -H 'Content-Type: application/json' \
  -d '{"name":"Nexus Local","kind":"openaicompat","baseUrl":"http://127.0.0.1:63989/v1","model":"nexus-local","enabled":true}'
```

If the daemon uses `NEXUS_API_TOKEN`, include its bearer token in the request. This
first version selects one model at service startup; the existing provider configuration
surfaces connect to it, but do not yet manage its download or lifecycle.

## Troubleshooting

| Symptom                                        | Cause                                                                                                        |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `no such module: fts5` at start-up             | Binary built without `CGO_CFLAGS=-DSQLITE_ENABLE_FTS5`. The Makefile now sets it; rebuild with `make build`. |
| Queue or knowledge looks empty after a restart | The daemon was started from another folder without `NEXUS_DB_PATH`. Use `make start`.                        |
| `connection refused` from `nexus-cli`          | Daemon not running: `make start`.                                                                            |

To delegate to the models your editor subscriptions provide (Copilot and others), see [vscode-model-bridge.md](vscode-model-bridge.md).
