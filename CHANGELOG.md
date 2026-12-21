# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.17.0] — 2026-12-21

### Added

- The MCP guide explains the tool profiles, `docs/mcp-token-budget.md` records the measured result of PLAN-092 (the default `tools/list` went from 24 765 to 8 478 characters, about 6 190 to 2 120 tokens, 8 539 bytes on the wire) and CLAUDE.md tells agents how to reach a hidden tool (TASK-738).
- Shorter MCP tool descriptions (TASK-737, PLAN-092): the long parameter texts of `submit_task`, `create_draft`, `update_task`, `ingest_knowledge` and the shared task options are trimmed with every parameter, type and required flag unchanged. The core profile is now 8 478 characters (about 2 120 tokens), 66 % under the 24 765 of before PLAN-092, and a test holds it to 8 500.
- MCP tool profiles (TASK-736, PLAN-092): `tools/list` now returns a lean `core` profile of 15 tools (the daily workflow plus the two new tools `search_tools` and `call_tool`) instead of all 56, cutting the definitions an agent pays for on every request from 24 765 to 9 483 characters (about 6 190 to 2 370 tokens). `?tools=all` on the MCP URL or `NEXUS_MCP_TOOLS=all` lists everything. `tools/call` still accepts every tool by name, `search_tools` finds a tool by keyword with its schema, and `call_tool` runs any tool by name with the same workspace checks. `nexus-mcp-stdio` keeps listing all tools. `nexus-cli mcp-size --profile core|all` measures either.
- `nexus-cli mcp-size` and `scripts/mcp-token-report.sh` measure what the MCP tool definitions cost an agent on every request (54 tools, 24 765 characters, about 6 190 tokens), and a test fails when the full list grows past 25 000 characters. `docs/mcp-token-budget.md` records the baseline (TASK-735, PLAN-092).
- Mission snapshots (TASK-730, PLAN-091): the daemon derives a live snapshot of every task it works on: provider and why, agent turn, latest step, verification state and attempt, last activity and the last 20 lines of output. `GET /api/missions`, the MCP tool `get_missions` (54 tools) and `nexus-cli missions` read it, and the SSE event `mission.progress` says one changed. It is never stored and is dropped when the task ends.
- The frontend can read missions (TASK-731, PLAN-091): `getMissions`, a `useMissions` composable (live list, a ticking clock, stall detection after three minutes without activity) and the lane logic for "Next up" (with the reason each task is not running) and "Needs you". The page itself follows in TASK-732 and TASK-733.
- `MissionCard` and `LiveMissionsBoard` (TASK-732, PLAN-091): a running task as a card (timer, provider and why, turn progress, latest step, verification, a live output tail that holds still under the pointer, a stall warning) or as a compact row, with a remembered Cards/Rows switch, placeholders, an empty state and a "show more" past 30 missions. They are mounted on the page in TASK-733.
- Mission Control is rebuilt as a live overview (TASK-733, PLAN-091): a pulse strip (running, queued, waiting with its resume time, needs you), the live missions board, the connected agents, Next up with the reason each task is not running, Needs you with Retry, drafts, recently finished with the full history one click away, and the providers and usage. The submit form moved into a drawer (New task button or the n key). The Active Work table and its filters are gone.
- The VS Code status bar tooltip starts with the same four counts as the Mission Control pulse (running, queued, waiting, need you) (TASK-734).
- An agent session can carry a preferred provider and model. `PATCH /api/ai-sessions/{id}`, the MCP tool `set_ai_session_preference` and `nexus-cli sessions set <id> --provider P [--model M]` (or `--clear`) set it, `nexus-cli sessions list` shows it, and it survives a restart. A task that carries the session's `aiSessionId` and names no provider of its own runs on the session's choice; a provider named by the task wins. A provider that is not registered is refused with `400`. The Agents page chooses it from the session card and the agent drawer (Auto first, naming the provider Auto would pick now), the task form preselects the choice of the most recently active session of the project, and the VS Code extension has `Choose Provider for this Agent` on each session of the AI Sessions view.

- `NEXUS_PROXY=auto` (or a port number) starts an optional reverse proxy in front of the REST and MCP servers, so `http://nexus.localhost` works without a port. It tries port 80, then 8080 to 8099, then any free port, and reports its address in the log, the banner and `proxy_url` of `/.well-known/nexus.json`. A port counts as free only when its wildcard address can be bound too.
- The Host and Origin guard accepts `localhost` and any `*.localhost` name on a loopback bind, and `NEXUS_ALLOWED_HOSTS` / `NEXUS_ALLOWED_ORIGINS` entries starting with `*.` match real subdomains only (`*.orb.local` matches `vm.orb.local`, not `orb.local`).
- The ready banner lists the names the daemon can be reached by: `http://nexus.localhost:<port>` on a loopback bind, and `http://<name>:<port>` for each exact (not `*.`) name in `NEXUS_ALLOWED_HOSTS` on any other bind. It never lists a name the guard refuses.
- `docs/reach-by-name.md`: reaching Nexus as `nexus.localhost` and in an OrbStack VM as `<vm>.orb.local`, with an end-to-end test that the daemon answers `Host: nexus.localhost:<port>` and refuses a foreign Host.
- End-to-end calls for the 30 MCP tools and 7 REST operations that had none, with guard tests that fail when a tool or operation has no e2e call.
- `scripts/desktop-window-check.sh`, run by the desktop smoke job (verified on a GitHub runner on 2026-12-21, TASK-716): opens the Linux app on a virtual display and checks that the WebView draws the frontend.
- Benchmarks for daemon startup, a REST round trip and draft throughput in `scripts/bench.sh`.
- `docs/audit-2026-12-13.md`: the definition-of-done audit of v0.16.0.
- Windows desktop smoke job in CI: builds the app on `windows-latest`, launches it and probes its API and MCP server.

### Fixed

- The frontend bundle budget in CI went from 120 to 125 KiB gzipped (123.1 KiB measured) because the Mission Control rebuild added a 16.5 KiB lazy page; decided by the owner on 2026-12-21.
- The install path was run on macOS (fresh `HOME`): six binaries installed and answered `--version`; the v0.16.0 daemon predates the fix that makes `--version` exit, the current source is correct. The audit records why Windows is not covered by the installer and why no macOS window check was added (TASK-717, TASK-719).
- Mutation testing now gives a result for the six Go packages that had none (`llm_anthropic` 98.0 %, `llm_gemini` 94.1 %, `llm_cli` 82.5 %, `sse` and `httperr` 100 %, `usagebox` has nothing to mutate): `scripts/mutation.sh` runs them without `--integration`, which had made every mutant time out; `httperr.Detail` gained its in-package tests (TASK-715).
- The real-daemon e2e tests list the tools with `?tools=all`, and a new one covers the core profile, `search_tools` and `call_tool`; the seeded-lint check uses the frontend's oxlint for the packages whose dependencies CI does not install. Both had turned `develop` red.
- Choosing a provider for a task no longer ignores a cancel: while the worker probes the providers, a cancel or shutdown now ends the wait and the task settles as CANCELLED (the health-cache reading of the routing fix had made the probe uninterruptible).
- A task cancelled while the worker was choosing a provider ended as NO_PROVIDER instead of CANCELLED; this also made `TestOrchestrator_CancelTask_RemovesFromQueue` flaky under load.
- The routing preview and the run judge provider liveness from the same health cache, so the provider the preview names first is the one the run starts on, and the task log names the provider chosen first and why.
- A failed verification is no longer corrected by a weaker or a dead model: a task that pins its provider stays on it, and without a model ladder the step goes to the next candidate that answers (it used to move from an Opus model to a Haiku model, and to a provider whose model id the CLI rejected).
- Mission Control hid work that ran under another project path (a git worktree or another checkout) while one project was selected: the status bar said "0 Processing" and Active Work "No active tasks" while the daemon was busy. The Queued and Processing counts are now daemon-wide, and a "Running in other projects" list names each hidden task, its project and its provider, with a button for All Projects.
- `GET /api/capabilities` reported `per-client-identity` and `artifact-handoff` as unsupported although both ship. `artifact-handoff` is supported; `per-client-identity` is supported while `NEXUS_SERVICE_TOKENS` is set, and otherwise says how to enable it.
- The `403 workspace path not allowed` replies for promote, update and claim now name the task's project path and the configured roots, and the MCP tool error carries the reason and the roots.
- The contract described `GET /api/activities/timeline` as an object; it answers an array.
- `nexus-daemon --version` started the daemon instead of printing the version, so the installer's self-check hung on a clean machine. It prints the version and exits.

### Changed

- The Node packages (frontend, docs, vscode-extension, github-action) are linted with oxlint instead of ESLint: one `.oxlintrc.json` per package with the rules the ESLint configs enforced (no `any`, no unused code, `@ts-ignore` banned, the Vue rules), the same ignore lists, and a lint that runs in about a quarter of a second. `make nice` now runs it too, and `scripts/check-oxlint-rules.sh` (also a CI step) proves that each package still reports a seeded `any` and an unused variable. oxlint found two unused class members in the extension, which are removed. Rules without an oxlint equivalent (`eslint-plugin-vue` style checks beyond its correctness set) are no longer enforced; the type-check still covers unused locals and parameters.
- Every REST reply has a named type, used by the handler and described in `docs/contract/openapi.json`; a test fails when a new operation answers an undescribed object.
- Desktop app icons are derived from the project logo instead of the Wails template.
- `.claude` agent and command docs name the Go and Wails versions in use; a test keeps live docs in step with `go.mod`.

## [0.16.0] — 2026-12-11

### Added

- **Task lifecycle and retry-safety specification** (`docs/task-lifecycle.md`): states and transitions, which calls write files or run the check, which are safe to repeat after a lost answer, event numbering, replay and delivery, and the known limits. Every numbered guarantee is asserted by a test, and a docscheck test fails when a guarantee has no test or a test names a guarantee that is not on the page.
- **Agency integration proof** (`docs/va-integration-proof.md`): the reference workflow (exact handoff in and out, optional retrieval, provider migration by an operator token while the agency token is refused) runs against a real daemon with scoped tokens (VA1). The e2e harness can now send a bearer token. VA's own pipeline run and the `NEXUS_REF` bump stay with the VA repository.
- **Rollout safety** (`docs/rollout-safety.md`): the rollback procedure (stop accepting work, restore the pre-upgrade backup, start the old version), what stays available (releases, versioned image tags) and a drill run against real daemons: accepted tasks survive, keyed retries return the original task (RB1).
- **Observability** (`docs/observability.md`): `GET /api/ops`, the MCP tool `get_operations` and `nexus ops` report readiness per service, backlog, recent failures, routing and 24h cost, plus ingestion state per project; `nexus ops` exits non-zero when not ready. Every REST response carries an `X-Request-ID` (a client's is kept when well formed) and the access log now writes the path only, never the query string, with that ID (OB1 to OB4). Behaviour change: log lines no longer include query strings.
- **Backup and restore** (`docs/backup-restore.md`): `nexus db backup | verify | restore` make a consistent, verified, private snapshot of the one SQLite file (task store and brain) from a running daemon and restore it with the daemon stopped, keeping the replaced database as a rollback copy that restores back byte for byte. Migrations only add; the rollback rule, the network file system warning and what is not built are documented (BK1 to BK4).
- **Scoped access** (`docs/scoped-access.md`): `NEXUS_SERVICE_TOKENS` gives each consumer a bearer token with `read`, `submit` or `admin` scopes, enforced on the REST API (SC1); a refusal is `403 insufficient_scope`. Capabilities report authentication as on when only service tokens are set. The multi-tenant claim is explicitly not made: there is no project binding, listings span projects, and MCP has one unscoped token.
- **Deployment security** (`docs/deployment-security.md`): `nexus-router serve` no longer answers `Access-Control-Allow-Origin: *` to every page; it applies the daemon's Host and Origin policy (a browser app on another origin must be listed in `NEXUS_ALLOWED_ORIGINS`), compares its API key in constant time and requires the `Bearer` scheme. The daemon and the router warn at start when listening beyond this machine without a token or key. TLS termination guidance and the exposure table are documented (GW4 to GW6).
- **Headless image** (`docs/headless-image.md`): `make docker-build-headless` (`--build-arg UI=none`) builds the daemon image without the web frontend and without the Node stage; the API, MCP and `/ui` dashboard remain, `/` goes to `/ui` (guarantee HL1). Surface-matrix exemptions must now carry a real reason.
- **Operator page** (`/app/operator`): four tabs for daemon (version, health, queue, recent errors), router (providers, routing order with cooldowns, usage), brain (index state and freshness) and runner (running or last task, log, cancel). It uses only the daemon's own API and sits next to the existing UI; nothing is removed.
- **UI capability inventory** (`docs/ui-inventory.md`): every view, component, dashboard function, desktop method and extension command classified as agency workflow, operator diagnostic or API-only, each with its replacement if the surface is ever retired; a docscheck test keeps the table complete. Nothing is removed (decision D2).
- **Provider credential security** (`docs/provider-security.md`): credentials are scrubbed from upstream error text before it reaches a task log, the daemon log or a cooldown reason, even when the upstream echoes the Authorization header; an update without an `apiKey` no longer erases the stored key; guarantees SEC1 to SEC3 check masking, rotation, rollback and token protection on REST and MCP.
- **Router versus daemon** (`docs/router-vs-daemon.md`): documents and tests (GW1 to GW3) that `nexus-router` with `NEXUS_ADDR` shows the daemon's state in `status`, `providers` and `routing` but routes `prompt` and `serve` over its own providers and shares no configuration, usage, cooldown or credentials with the daemon. The guarantee check now accepts multi-letter IDs and scans `cmd/`.
- **Provider routing semantics** (`docs/provider-routing.md`): the order in which `providerName`, `modelId`, `providerHint`, role and ladder apply is documented and tested (RT1 to RT4). New project policy fields `pinStrict` (a pinned provider never falls back) and `localOnly` (tasks stay on local providers).
- **Artifact and context handoff** (`docs/artifact-handoff.md`): the task log now carries a `context manifest:` line listing each context file in order with its exact size, sha256 and how it was delivered (`full`, `outline`, `shortened`); the project policy field `contextStrict` makes a context that does not fit `contextBudget` fail the task before the model is called instead of being trimmed. The existing captured-result endpoint is documented as the result side of the handoff (guarantees H1 to H7).
- **Knowledge lifecycle** (`docs/knowledge-lifecycle.md`): `GET /api/brain/export`, `POST /api/brain/knowledge/purge` and `POST /api/brain/refresh` (MCP `export_knowledge`, `purge_knowledge`, `refresh_knowledge`; `nexus brain export|purge|refresh`; desktop, frontend and extension clients). Export carries each entry's source and a content hash; purge deletes by kind, source or age (explicit retention) or all of a project; refresh re-reads the files the knowledge came from, reports unchanged, changed, missing, failed and not-refreshable sources, whether hybrid search is on, and applies the changes unless `dryRun`. The MCP server now offers 51 tools. Guarantees K1 to K4.
- **Project identity independent of paths** (`docs/project-identity.md`): `workspaceId` with a relative `projectPath` now works on every REST call that takes a project, in the body and in the query (it already did for task submit, draft and MCP), so clients with different mount paths address one project; unauthorised paths are refused with `403` (guarantees ID1, ID2).
- **Explicit execution policy** (`docs/execution-policy.md`): what a task may touch, run and use, with the defaults, how to tighten them, and what is not enforced. New `NEXUS_VERIFY_ALLOW` limits verification commands to one plain command line whose program is on a list (no operators, substitutions, redirections, paths, assignments or shells); a refused command never reaches the shell. Tests that try to escape the roots, the command scope and the agent turn budget (guarantees P1 to P4).
- **Failure-injection tests against the real daemon** (guarantees F1 to F4 in `docs/task-lifecycle.md`): a daemon killed with SIGKILL while running a task runs it once more and completes it once; a keyed submit whose answer was lost with the process is answered by the key; an event subscriber resumes with `Last-Event-ID` after a disconnect and a kill; a cancelled task stays cancelled across a kill.
- **Compatibility policy** (`docs/compatibility-policy.md`, linked from `docs/releasing.md`): what a patch, minor and major release may change, a deprecation window of at least two minor releases and 60 days, and pinning a consumer to a release tag and commit. **Consumer-driven contract fixtures** in `docs/contract/consumers/` (Virtual Agency, taken from its own client and schemas, and an independent CLI/MCP script) are played against the built daemon binary by the real-daemon E2E job, so a release that breaks a consumer fails with the consumer, scenario and step named.
- **Capability and version discovery**: `GET /api/capabilities` (public), the MCP tool `get_capabilities`, `nexus capabilities`, the desktop binding `GetCapabilities`, the frontend `getCapabilities()` and the extension command "Nexus: Show Daemon Capabilities" report the daemon's build, contract version (`apiVersion`, 1.0.0), authentication mode (`none` or `bearer`) and capabilities, including the ones it does not have (`per-client-identity`, `artifact-handoff`). A client that announces its contract version (`?clientContract=`) is told explicitly whether it is compatible: another major version, or a newer minor than the daemon serves, is reported as incompatible with a reason. The binaries stamp their build into the report.
- **Published service contract** in `docs/contract/`, generated from the code (`make contract`): `openapi.json` (every REST operation with its parameters, request and reply types, auth and streaming), `mcp-tools.json` (the MCP endpoints and all 47 tools) and `surfaces.json` (CLI commands and flags, desktop bindings, editor commands). A test fails when a route, tool, command or payload changes without the contract being regenerated, and when a REST route has no description. Contract version 1.0.0.
- `deadcode` runs in CI: no function may be unreachable from a binary or a test. `scripts/check-ts-unused-exports.mjs` does the same for TypeScript exports
- `scripts/check-ts-duplicates.mjs` fails CI when a run of 10 lines is repeated inside a TypeScript or Vue package
- Every JavaScript and TypeScript test must assert something (`expect.hasAssertions()` in the setup of the frontend, docs site, extension and action); five tests that asserted nothing were fixed
- `GET /api/events` sends the comment line `: keep-alive` every 15 seconds on a quiet stream, so a proxy or client with an idle limit no longer closes it (reported by Virtual Agency, whose stream was cut every 120 seconds); `docs/streaming.md`
- The contract describes the reply of `POST /api/providers` as `{name, kind}` (a named schema), and a test fails when a new operation answers JSON that the contract leaves undescribed; 20 older operations are listed as known gaps and the list can only shrink

### Changed

- **Retry safety for agent calls**: cancelling a task that is already `CANCELLED` answers `204`; the session that holds a claim can repeat `POST /api/tasks/{id}/claim` and gets the claim back; the owner can repeat `PUT /api/tasks/{id}/status` with the same outcome and gets the task back. None of these announces a second event. Before, each repeat was a `409` although the first call had succeeded.
- Cancelling a task the worker moves at that moment (for example `PROCESSING` to `NO_PROVIDER`) no longer answers `409`: the cancel is tried again. This made the consumer contract test flaky.
- `POST /api/tasks/{id}/promote` answers `409 Conflict` (was `400`) for a task that is not a draft, backlog, failed or cancelled task, as cancel already did for its states.
- Decision D1 recorded in `docs/2026-12-04-agency-infrastructure-transition.md`: Nexus is the complete system for agentic work; Virtual Agency is the control instance for the agency, and each works without the other.
- The REST request bodies are named types (`taskRequest`, `claimRequest`, ...) and the bearer-token rule is one function (`requiresToken`); behaviour is unchanged.
- **Weeding (PLAN-086 Phase 0, tasks 686 to 688):** no source file is over 400 lines and no test over 600; no Go function is above cyclomatic complexity 15 (the gocyclo ratchet is now 15). Frontend views were split into composables (`useMissionHistory`, `useWorkTasks`, `useTokenManagement`, `useDiscoveredAgents`, `useProviderConfigs`, `usePlanGroups`, `useUploadIngest`, `useLiveRefresh`), the API client into `wailsCore`, `wailsBrain` and `wails`, and the brain types into `types/brain.ts`. Behaviour is unchanged
- Duplicated code was merged: one task-status icon table in the extension, one live-refresh composable for the backlog and history pages, one example list for the docs site
- The desktop app runs on Wails 3.1.0 (was Wails 2.16.0). The Go shell uses the v3 application API and binds `App` as the service `main.App`; the frontend reaches it through `types/wailsBridge.ts` (`@wailsio/runtime`, loaded only inside the app) instead of `window.go`. The WebView origin is now `wails://localhost` on macOS and Linux: the daemon's CORS and host check accept it (and still `wails://wails`). Linux builds need GTK 4 and WebKitGTK 6 (`libgtk-4-dev libwebkitgtk-6.0-dev`), and so do `go vet`, golangci-lint and `go test` of `./...` on Linux (CI installs them through `.github/actions/desktop-deps`). The web bundle imports only the runtime's `Call` module; the frontend bundle budget is now 120 KiB gzipped (was 115), recorded in `docs/release-0.16.0-verification.md`
- Desktop builds go through `scripts/build-desktop.sh` (no Wails CLI; Windows uses the `wails3` CLI once for the icon and manifest). `wails.json` and the generated `frontend/src/wailsjs` are gone
- The duplicate gate for TypeScript and Vue is now 10 lines (was 12). Shared pieces replace the repeats: `UiSpinner`, `UiErrorNotice`, `TimeframeSelector`, `OperatorRefreshButton`, `usePolledLoad`, and `DocPage` and `DocTable` on the docs site. In Go, `deleteByID`, `fetch[T]`, `optionalStringReport` and `nameHasAny` replace copies
- The `403 workspace path not allowed` reply names the rejected `path` and the configured `roots` (tasks, drafts, AI sessions, policy, brain and query selectors); `docs/execution-policy.md` says `POST /api/ai-sessions` is checked too (#288)

### Fixed

- The daemon now logs the "API listens beyond this machine with no token" warning that `docs/deployment-security.md` promises. Only a start function that the daemon never called had logged it (found by the `deadcode` scan)
- The MCP `howto` text no longer advertises `register_model_capabilities` and `get_model_capabilities`, two tools that never existed
- `docs/api-reference.md`, `docs/architecture.md`, `docs/getting-started.md` and the docs site named the provider kind `openai-compat`, which the daemon rejects; the kind is `openaicompat`. A docs check registers every documented kind (#287)
- A provider reply that is only tool-call markup (`<tool_call>`, `<function_calls>`, `<tool_use>`, `<|tool_call|>`, `[TOOL_CALLS]`) is a failed attempt, so retry and the fallback chain engage; before, the task completed with the markup as its output

### Removed

- Code that no binary reached: `StartServer` and `StartServerFull` (the daemon starts through `StartServerWith`), the unconfined `gateway.ApplyPolicyBudget` (the gateway uses its confined twin), session affinity (`EvaluateSessionAffinity`, `FindBestSessionForTask`; it was documented in `unified-orchestration.md` but never wired), the unused model-capability table and repository, `NewBrainCmd`, `NewContextSynthesizer`, and four unused TypeScript types and one schema
- The `model_capabilities` table is no longer created for new databases; existing databases keep their (empty) table

## [0.15.0] — 2026-12-06

### Changed

- The docs site renders its guides and the API reference to HTML at build time, so the markdown parser no longer ships to the browser (docs bundle 137.3 to 127.0 KiB gz). The frontend drops Vue's unused Options API support and the modulepreload polyfill (110.3 to 108.5 KiB gz). Bundle budgets are unchanged.
- Split the most complex functions of wait_for_task, auto-mode, LM Studio model listing and agent discovery into small units; behaviour is unchanged. Removed the unused `useProviderActivity` composable.
- The Go coverage gate is met again (100 %); see `docs/audit-2026-12-06.md` for the audit behind this.

### Fixed

- LM Studio model discovery uses the native models API, reports loaded instances accurately, and avoids the invalid `/api/v0/model` endpoint.
- A data race between the worker routing a task and Auto-Mode reading its provider (`runHandle.chain`) made `develop` CI fail under `-race`.

### Added

- Added an opt-in `nexus-model` pure-Go local inference service for local models and explicit Hugging Face downloads; existing OpenAI-compatible provider configuration can connect to it.
- Added opt-in workspace-root discovery, workspace IDs and a client-nonce shared mount probe.
- **Replayable task status events**: `/api/events` accepts `Last-Event-ID` or `?since=`, with bounded SQLite retention and explicit replay gaps; `/api/events/latest` provides the current cursor. Live output chunks remain lossy.
- **Idempotent task submission and promotion**: optional REST `Idempotency-Key` header and MCP `idempotencyKey` argument provide durable, daemon-wide replay keys with SHA-256 request fingerprints, conflict detection, task-by-key lookup, atomic promotion replay, and configurable retention (`NEXUS_IDEMPOTENCY_RETENTION`, default 7 days).
- **Opt-in durable single-shot task output**: set `captureOutput: true` to persist the exact final extracted result and SHA-256 atomically with `COMPLETED`; retrieve it explicitly via `GET /api/tasks/{id}/output` or bounded MCP `get_task_output` (maximum 1,048,576 UTF-8 bytes). Default polling and task responses remain unchanged.
- **Project Auto-Mode (`PLAN-081`)**: autonomous end-to-end implementation loop (`POST /api/auto/start`, `GET /api/auto`, `GET /api/auto/{id}`, `POST /api/auto/{id}/stop`, `nexus auto start|status|stop`, and Mission Control Auto-Mode card) that syncs project Brain/RAG, decomposes a goal into dependency-ordered agentic tasks (or executes the backlog), runs final project verification with automatic repair attempts, and digests learnings back into project memory.
- **Task Dependencies (`dependsOn`)**: tasks can declare upstream `dependsOn` task IDs; queued tasks wait until all dependencies complete and cascade-fail cleanly if an upstream dependency fails or is cancelled.
- **Agent Workspace Discovery (`list_dir`, `search_files`)**: sandboxed `ProjectExplorer` tools wired into the agentic loop so autonomous agents can browse and search repositories without pre-specified target files.
- A failed or cancelled task can be promoted again (`POST /api/tasks/{id}/promote`, `promote_task`) and is routed afresh; the task drawer has a Retry button.
- The daemon serves an OpenAI-compatible endpoint (`GET /v1/models`, `POST /v1/chat/completions`, streaming included) on its REST port: any tool with a base-URL setting can use Nexus's providers, subscriptions and local models, routed through the model ladder, cooldowns and quota. `X-Nexus-Project` puts that project's memory (onboarding summary and the knowledge that answers the question) in front of the conversation; calls enter the usage ledger; `NEXUS_API_TOKEN` guards it. TASK-658 of PLAN-080

### Changed

- Subscriptions (Claude subscription, agy, the Copilot bridge) count as flat-rate in Auto routing: no cost penalty, so a plan's strongest model is used for real work.
- A task with no target file and a check to pass runs as an agent that edits the project, because text cannot satisfy a check.
- The project's default verification command is not applied to plan tasks.

### Fixed

- Auto routing no longer starts with the smallest model: current cloud families (fable, gpt-5/6, codex, grok, kimi, gemini 3/4) count as frontier, small and fast models (haiku, flash, mini, nano, lite) lose rank for anything beyond routine work, and a medium task rates a frontier model like a standard one.
- Without a model ladder, a failed verification is now corrected by the next candidate of the chain instead of by the model that just failed.
- A task whose verification keeps failing is no longer shown as "Nexus did not run this task": the log names the provider that ran it and the model.
- Colour codes from the verification command (for example `cargo fmt --check`) are stripped from the task log and from the correction prompt.
- When a correction leaves the verification output unchanged, the log says the failure may come from the project (already unformatted or broken files), not from the task.
- The `/v1` endpoint and `nexus-router` accept a message whose content is a list of typed parts (what current OpenAI clients send), not only a string; before, such a request was refused as invalid JSON.
- `nexus orchestrate` waited only three seconds for its task and then reported it half done; it now waits until the task settles (or Ctrl-C), and exits non-zero when the task did not complete, so scripts and CI see failures. `nexus-brain`, `nexus-router`, `nexus-runner` and `nexus orchestrate` have end-to-end tests. TASK-657 of PLAN-080
- ESLint also lints the VS Code extension and the GitHub Action (`npm run lint`, CI steps for both); the MCP shutdown-grace test waits until the server has accepted its silent connection, so the 100 % coverage gate no longer fails one run in a few. TASK-659 and TASK-660 of PLAN-080

## [0.14.0] — 2026-11-20

### Added

- Unified Autonomous Orchestration & Adaptive Harness (Milestone M16):
  - Dynamic RAG Synthesis & Model-Tier Context Tailoring: contextual pruning and compact constraint headers (`* INVARIANT: `, `* ARCH: `, `* AVOID: `) tailored across `frontier`, `standard`, and `local` model tiers, saving 40-70% prompt tokens without loss of architectural rigor. (#170, #175)
  - Cost-to-Capability Affinity Routing: task complexity estimation (trivial, standard, high), context headroom pre-flight checks, cost-to-capability scoring, and external AI session affinity matching for Claude Code, Cursor, and Antigravity. (#171, #176)
  - Autonomous Continuous Project Memory: closed feedback loop that digests completed and failed task outcomes into SQLite FTS5 project knowledge (`convention`, `file_map`, `pitfall`), preventing repeat failures across multi-turn agent sessions. (#172, #177)
  - Configurable TDD Test Harness & Diagnostics: turn budgets, verification command ladders, strict and permissive quality gates, deterministic agent simulation (`ModelSimulator`, `ScriptedSimulator`), and AST diagnostic filtering for test and linter failures saving up to 80% error payload tokens. (#173, #178)
  - Unified Pipeline CLI: `nexus orchestrate [spec-file | instruction]` with flags for `--project`, `--model`, `--role`, `--target`, `--verify`, `--max-turns`, and `--json`, uniting all 5 orchestration pillars into one seamless command. (#174, #179)
  - Documentation: added comprehensive [unified-orchestration.md](docs/unified-orchestration.md) guide and integrated it into the GitHub Pages docs site.

## [0.13.0] — 2026-11-19

### Added

- Token Economy & Prompt Optimization (Milestone M15):
  - Prefix-stable prompt architecture optimized for Anthropic and OpenAI prompt caching, caching project knowledge and system constraints across multi-turn conversations. (#159, #164)
  - Semantic history consolidation and rolling context window management enforcing history token budgets in multi-turn sessions. (#158, #163)
  - History & context budget policy middleware for `nexus-router` `/v1/chat/completions`. (#160, #165)
  - AST diagnostic extraction and compact unified diffs in self-healing correction loops, reducing compiler/test feedback token footprint by up to 80%. (#161, #166)
  - Compact mode and field filtering for task and provider listing MCP tools. (#157, #162)

## [0.12.0] — 2026-11-19

### Added

- Monorepo Modularization & Standalone CLIs (PLAN-079 / Milestone 15):
  - `nexus-brain`: Dedicated RAG CLI and MCP server (`serve-mcp`, `init`, `ingest`, `search`, `context`, `map`, `status`). Operates in standalone local mode with SQLite FTS5 BM25 search or remote daemon mode (`--addr` / `NEXUS_ADDR`). (TASK-652)
  - `nexus-router`: Standalone LLM Gateway & OpenAI-compatible proxy (`serve --port <port>`, `/v1/chat/completions`) with multi-provider discovery, fallback ladders, rate-limit cooldown management, and prompt execution (`prompt`, `providers`). (TASK-653)
  - `nexus-runner`: Standalone execution gate and verification engine in `pkg/runner` supporting repository invariant inspections (`inspect`), test verification gates (`verify`), and automated self-healing loops with LLM patch extraction and re-runs (`execute`). (TASK-654)
  - Unified Control Plane & CLI: `nexus-daemon` service logic decoupled to delegate directly to `pkg/runner`, and root `nexus` CLI wires `nexus brain ...`, `nexus verify`, `nexus execute`, and `nexus inspect` with zero code duplication. (TASK-655)
  - Build automation & cross-platform packaging: `Makefile` targets (`build-linux-amd64`, `build-linux-arm64`, `build-darwin-amd64`, `build-darwin-arm64`, `build-windows-amd64`) and `.github/workflows/publish.yml` compile all standalone binaries and package them into release archives; `scripts/install.sh` installs all standalone CLIs. (TASK-656)
  - Documentation site: added comprehensive [standalone-clis.md](docs/standalone-clis.md) guide and updated downloads catalog. (TASK-656)

## [0.11.0] — 2026-11-19

### Changed

- Moved repository license from MIT to the GNU Affero General Public License v3.0 (AGPL-3.0) to enforce copyleft and source availability across network-hosted deployments.

### Added

- Cross-project and natural-language RAG upgrade (PLAN-078):
  - Tokenized natural-language FTS5 BM25 search (`buildFTSQuery`) supporting multi-term queries, stop-word removal, and punctuation stripping. (TASK-647)
  - Cross-project knowledge search across all registered repos using `*` or empty path in MCP (`search_knowledge`, `get_focused_context`), CLI (`nexus-cli brain search --all`), REST, and Web UI. (TASK-648)
  - Automatic ingestion of `README.md` and documentation files under `docs/**/*.md` during `InitProject` with nested directory traversal and exclusion of archive and hidden folders. (TASK-649)
  - Optional hybrid vector search combining BM25 lexical ranks with cosine-similarity vector embeddings using Reciprocal Rank Fusion (RRF), with graceful degradation when no embedding provider is running. (TASK-650)
  - End-to-end verification, doc comments, and complete test suites preserving 100% statement coverage. (TASK-651)
- `docs/audit-2026-10-31.md`: a measured check of the project against the definition of done (coverage, documentation, mutation, e2e, boss files, dead code, performance) and PLAN-077 with TASK-632 to TASK-646 to close every gap.
- Antigravity CLI driver (`agy`): the prompt goes on stdin with `--model` from the provider's model, `agy models` fills the model list, and a quota, rate-limit, auth or overload failure is typed from agy's `AGY_ERROR` line, with the reset time read from "Resets in 43h54m", so routing cools the provider until then. `agy` is a known CLI, is found by discovery and promoted as its plain path (its `-p` wants the prompt as a value). Opt-in real test: `go test -tags realagy`. TASK-599
- VS Code extension shows the limits: the status bar counts `WAITING` tasks (`W`), says when every provider is cooling down, and its tooltip lists the cooling providers (until when, why), plans that are nearly used up and the tokens of the last 24 hours (`getUsage`); the queue view lists `WAITING` tasks with when they resume; the provider pickers mark a provider at a limit. The editor model bridge (`vscode.lm`) now reports token usage (the model's own count, or four characters per token) so editor models appear in the usage ledger and under budgets. TASK-623 of PLAN-075
- GitHub Action: the `api_token` input sends a bearer token to a daemon that runs with `NEXUS_API_TOKEN` (masked in logs), and a `WAITING` task logs when it resumes and names that time in the timeout error. TASK-623 of PLAN-075
- All 44 MCP tools are documented in the MCP guide, the SSE table lists `task.waiting`, `task.chunk` and `task.restart`, and the guides for token economy, switching providers and subscription bridges are on the docs site; `docscheck` fails when a tool is missing from the guides. TASK-624 of PLAN-075
- Project policy over REST, CLI and the app: `GET/PUT /api/policy`, `nexus-cli policy show|set` and a **Project policy** card on the Providers view edit the ladder, daily token budgets, quota threshold and context and history caps of `.nexus/policy.json` without hand-editing the file (validated, written atomically, applies to the next task). TASK-622 of PLAN-075
- Opt-in real-service streaming contract tests (`NEXUS_TEST_ANTHROPIC_KEY`, `NEXUS_TEST_GEMINI_KEY`, `NEXUS_TEST_LMSTUDIO_URL`) in `llm_anthropic`, `llm_gemini` and `llm_lmstudio`, documented in [docs/streaming.md](docs/streaming.md). TASK-572 of PLAN-073
- Desktop Wails smoke test in `ci.yml` launches from a non-project directory (`$HOME`) and verifies CORS headers for both `http://wails.localhost` and `wails://wails`; `scripts/mutation.sh` runs `gremlins` with `--integration` and `--timeout-coefficient` across core and adapter packages. TASK-576 of PLAN-073, TASK-605 of PLAN-074
- GitHub Copilot CLI driver (`copilot -s --no-ask-user --no-color [--model <model>]`, prompt on stdin; checked against the real `@github/copilot` 1.0.100 CLI, whose `-p` needs the prompt as a value): discovered `copilot` binaries on the `PATH` can be promoted to active providers, CLI quota/rate-limit/auth failures become typed `domain.ProviderError` values, and mid-stream SSE errors from the VS Code `vscode.lm` bridge carry their HTTP status (`429`, `403`) into the routing engine. TASK-600 of PLAN-074
- Providers UI supports `cli` providers directly (`CLI Tool (Claude / Copilot subscription)` in Add/Edit Provider) and enables promoting installed CLI tools from the Discovery panel with pre-filled `claude` / `copilot` flags. TASK-575 of PLAN-073
- Desktop app attaches to an already-running `nexus-daemon` on `NEXUS_LISTEN_ADDR` when `/api/health` is healthy instead of opening a second competing orchestrator on the same database. TASK-579 of PLAN-073
- Release CLI archives (`publish.yml` `build-cli` jobs) now build and embed the full Vue UI into `nexus-daemon` before compiling, and macOS builds set `MACOSX_DEPLOYMENT_TARGET=13.0` and `-Wl,-no_warn_duplicate_libraries`. TASK-574, TASK-580 of PLAN-073, TASK-603 of PLAN-074
- `POST /api/brain/knowledge` stores one knowledge entry (kind, topic, content) without a file, and `BrainClient.IngestKnowledge` uses it; it was the one port method that returned "not supported" over HTTP. TASK-607 of PLAN-074
- Daily token budgets per provider in `.nexus/policy.json` (`budgets`): a provider whose input plus output tokens since local midnight (from the usage ledger) reach its budget is skipped until the next local midnight, and a task waits when every candidate is out of budget. TASK-593 of PLAN-074
- Mission Control shows the token usage of the last 24 hours (calls, input and output tokens, cost, per provider, model and role) and marks a provider that is cooling down (until when, why) or whose plan is nearly used up (share used, when the client reports it). TASK-592, TASK-601 of PLAN-074
- The LM Studio adapter reports token usage, so a local fallback shows in the ledger too (found while running the daemon with Claude and a local model: [docs/switching-providers.md](docs/switching-providers.md))

### Fixed

- The Go coverage gate in CI and the release workflow is 100 % (was 96 %): scanners, readers, the LLM adapters, command runner, the `cmd/*` programs and the MCP tools are covered, and one-line `main` exits are excluded by `scripts/go-coverage.sh`. TASK-637 of PLAN-077
- Every Go function and method has a doc comment (225 were missing, mostly in the MCP and REST handlers and the scanners); `internal/docscheck` fails when one is added without. TASK-638 of PLAN-077
- Long and branching functions are split (MCP tool dispatch is a table, REST routes one function per area, the schema is data, the verification loop, agent loop, provider selection, onboarding text and plan linking are named steps); `funlen` and `gocyclo` in `.golangci.yml` keep it so. `classifySection` no longer lists the convention keywords that it returned as the default anyway. TASK-639 of PLAN-077
- The four largest Go test files (1 200 to 1 900 lines each) and `repo_test.go` are split by feature; `scripts/check-file-size.sh` checks tests too (limit 800). The old static site's stylesheet and script in `docs/assets` (never loaded) are removed, and the finished entries of `.claude/orchestrator.json` moved to `.claude/archive`. TASK-640 of PLAN-077
- Every REST route is now exercised by an end-to-end test against the real daemon (the dashboard and root redirect, beacon, how-to, settings, policy, logs, activity, discovery scans, session keep-alive and terminate, provider configuration edit and removal, knowledge delete), and `TestEveryRESTRouteIsMentionedByAnE2ETest` fails when a new route is added without one. TASK-641 of PLAN-077
- Promoting a discovered provider in the Providers view and pressing Save failed with `invalid JSON: parsing time ""`: the pre-filled form posted empty timestamps. It now leaves out the id and the timestamps, which the daemon assigns. Found by the new browser e2e. TASK-642 of PLAN-077
- End-to-end tests run the real daemon through fake `claude`, `agy` and `copilot` clients (discover, promote, run, flags, token usage, a rejected limit becomes WAITING) and, in a browser, through promoting a client, History, Live Activity and every view's heading. `frontend/playwright-report` is no longer tracked. TASK-642 of PLAN-077
- Every audit document says in its first lines whether it is current or superseded and by what; a docscheck test enforces it, so an old audit's numbers are not read as today's. TASK-646 of PLAN-077
- ESLint (typescript-eslint, eslint-plugin-vue, `no-explicit-any` as an error) lints the frontend and the docs site; `npm run lint` runs in CI for both. TASK-644 of PLAN-077
- Mutation testing: `scripts/mutation.sh` covers every Go package with logic (was four) and the docs site (StrykerJS); `core/domain` rose from 85.4 % to 96.4 % with tests for every policy limit on both sides; measured results are in `docs/mutation-testing.md`. TASK-643 of PLAN-077
- `GET /api/tasks/all` is paged (`limit` default 1000, at most 5000, `offset`, `X-Total-Count`) so a long history no longer makes one huge response; benchmarks for the router, the task list and the knowledge search, and `make bench` (`scripts/bench.sh`) to catch a regression against a recorded baseline. TASK-645 of PLAN-077
- `internal/core/services` reaches 100 % test coverage; one `writePolicyFile` now serves both policy writers (atomic, written beside the target), and guards that could never fire were removed from the router, the agent loop and the ingest path. TASK-636 of PLAN-077
- The REST API's shutdown now waits for in-flight requests before `StartServer` returns (it returned as soon as shutdown began), `Start` keeps only the first server failure, and the inbound adapters, bootstrap and `connect` gained failure-path tests; branches that could never run were removed and three copies of the event broadcast, of the HTTP serve loop and of the MCP auth check were merged. TASK-635 of PLAN-077
- `repo_sqlite`, `fs_watcher` and `fs_writer` reach 100 % test coverage through fault-injection tests; `RepairForeignRows` reads each task row once and no longer ignores an error while reading, `New` closes the database handle when a pragma or migration fails, and branches that could never run were removed. TASK-634 of PLAN-077
- Removed five frontend components and views that nothing imported (`DiscoveryView`, `AISessionsView`, `TaskQueue`, `AISessionCard`, `ProviderStatus`) with their specs; the five `as any` casts and three `catch (e: any)` are typed, and a docscheck test now rejects `any` in application code. TASK-632, TASK-633 of PLAN-077
- Provider health probes no longer hold a global lock or run one after another: stale providers are probed at once, callers share a probe in flight, and `DetectActive` stops at the first healthy provider, so a slow or unreachable provider cannot delay routing to another (cold `/api/providers` took 0.95 s with 20 providers). After each scan the health cache is refilled in the background, so the next request is not the one that pays for the probes. The `agy models` list is reused for 10 minutes instead of a 2 s call every 30 s. TASK-629, TASK-630 of PLAN-076
- A flaky test of `wait_for_task` progress (it raced the handler's first read) is deterministic. TASK-628 of PLAN-076
- The daemon log keeps what matters: `accessLog` writes changes, failures (status 400 and up) and requests slower than 1 s, not every successful read and session heartbeat (65 % of a 20 MB log in 11 hours); `make start-bg` moves `daemon.log` to `daemon.log.1` above 10 MB. TASK-626 of PLAN-076
- `npm audit fix` in `frontend` and `docs` (esbuild advisory, lockfiles only). TASK-627 of PLAN-076
- The editor model bridge no longer registers the editor's own helper models (`copilot-utility*`, `copilot-dictation-cleanup-*`) as providers, so routing cannot pick one for a coding task.
- Discovery no longer offers a terminal-shim path for a CLI (cmux puts a per-session folder first on PATH, so a promoted `claude` or `agy` stopped working when that terminal closed); it takes the real binary and uses the shim only when it is the sole copy.
- Test suites of the frontend, the extension and the docs site allow 20 s per test instead of 5 s: the first test that loads many modules timed out on a busy machine and failed CI at random
- Security: `go.mod` pins the Go toolchain to 1.27.3, which fixes the 13 standard-library advisories `govulncheck` reported for 1.27.1 (`net/http`, `crypto/x509`, `html/template`, …); the GitHub Action forces `undici` 6.29.1, which clears the high-severity `@fastify/busboy` advisories in its dependency tree (`npm audit` reports none). Moving the Action to the ESM-only `@actions/*` 3.x packages needs a bundler change and is left for later
- macOS signing: the entitlements file is tracked (`packaging/macos/entitlements.plist`); the signing step referenced an ignored path and would have failed once an Apple certificate was added. `docs/releasing.md` lists the secrets. TASK-574
- Release build on Windows: `scripts/version-sync.sh` changes into the repository directory instead of building absolute paths, which Git Bash turned into `D:\d\a\…` and made the Publish workflow fail on `Build Desktop windows-amd64`
- Plan and task files: every finished plan and task is marked done, so `get_onboarding_context` names PLAN-075 as the active plan and counts the open tasks correctly

- A task that waits for a daily token budget starts again as soon as the budget is raised or removed in `.nexus/policy.json` (found on the v0.11.0 beta: it stayed parked until midnight). The budget's cooldown is lifted, and the watchdog resumes a waiting task whose providers are no longer cooling down.

### Changed

- An agent session can claim a task the engine had no provider for (`NO_PROVIDER`), not only a `QUEUED` one: with no model to run it, the agent is the way to do it (found while writing the end-to-end test of the agent flow).
- New black-box end-to-end tests through the real daemon: `nexus connect` writing a working Cursor config (keeping other servers, with a backup), plan and task folders named in the policy reaching the onboarding, and an agent session registering, being delegated to, claiming and finishing a task. TASK-604 of PLAN-074.

- Housekeeping (TASK-606): the two historical audits moved to `docs/archive/`, 221 task files planned before v0.10.0 and never started are `closed` (the Workspace Agents view and the onboarding no longer show them as open work), TASK-596 is `closed` (dropped).

### Added

- Typed provider errors (`domain.ProviderError`: rate limited, quota exhausted, overloaded) from the Anthropic, Gemini and OpenAI-compatible adapters, with the time the provider said to come back (`Retry-After`). A provider that reports one is skipped by the next tasks until then, and `GET /api/providers` shows `rateLimited`, `rateLimitedUntil` and `cooldownReason` (the field existed but was never set). TASK-581, TASK-582 of PLAN-074
- Claude subscription provider reads `claude -p --output-format stream-json`: live streaming, tokens and cost of every call, the plan's own quota reading (window, utilization, reset time) and typed limit errors; the API key is removed from the child's environment so the subscription, not the API, is billed. Promoting the discovered Claude CLI uses it. `domain.Usage` and `domain.QuotaReading` carry the numbers. TASK-583 of PLAN-074. Opt-in real check: `go test -tags realclaude ./internal/adapters/outbound/llm_cli/`
- Usage ledger: the Anthropic, Gemini, OpenAI-compatible, Ollama and Claude adapters report the tokens (and cost, where the provider says) of every call; each successful call is stored (`llm_usage` table) and read with `GET /api/usage`, the MCP tool `get_usage` (43 tools now) and `nexus-cli usage --since 7d`: per provider, model and role. TASK-584, TASK-585 of PLAN-074. LM Studio reports usage too
- Quota-aware routing: the plan's own allowance reading (Claude: window, share used, reset time) is remembered per provider, shown in `GET /api/providers` as `quota`, and a provider at or above the policy's `quotaThreshold` (default 0.9) is tried after the other providers of the chain instead of first; nothing is removed and a task that names its provider is left alone. TASK-586 of PLAN-074
- New task status `WAITING`: when every candidate provider is cooling down after a rate limit or an exhausted quota, the task waits until the earliest reset (`waitUntil`) and is queued again by the daemon (timer, watchdog and after a restart) instead of failing; it uses no retry, can be cancelled, shows in the queue, and `wait_for_task` keeps waiting through it. Agentic tasks note provider errors, skip cooled-down providers and wait too. New `task.waiting` event; UI, extension, GitHub Action and docs know the status. TASK-587 of PLAN-074. Black-box e2e through the real daemon: a provider answering 429 with Retry-After holds the task, the provider list shows the cooldown, the task completes after the reset (TASK-588)
- Model ladder (`ladder` in `.nexus/policy.json`, per role, cheapest first, `provider/model` patterns): a task starts on the first available rung, a failed verification asks the next rung up for the correction, providers outside the ladder come after it, and another model of the same provider is now its own candidate in the chain (it was dropped as a duplicate before). TASK-589, TASK-590 of PLAN-074
- Routing preview: `GET /api/routing`, the MCP tool `get_routing` (44 tools now) and `nexus-cli routing --project P --role coder` show how the providers would be ordered for a role in a project right now: ladder rung, cooldowns and quota readings. TASK-591 of PLAN-074 (the Providers view shows it with TASK-601)
- Claude subscription calls load no settings and no MCP servers (`--setting-sources ""`, `--strict-mcp-config`): a one-word call dropped from about 15 500 to about 3 700 input tokens (measured with claude 2.1.301), so far fewer tokens of the weekly limit go to the client's own setup. TASK-608 of PLAN-074
- Token budgets in `.nexus/policy.json`: `contextBudget` sends the largest context files as outlines (declarations only) and then shortened, each marked, once together they exceed the budget; `historyBudget` drops old session messages until the history fits. New [docs/token-economy.md](docs/token-economy.md) lists every lever with what was measured and what was not. TASK-594, TASK-595, TASK-597, TASK-598 of PLAN-074; summarising history and Anthropic prompt caching (TASK-596) are not done and the reasons are in the task files

## [0.10.0] — 2026-10-15

This release makes Nexus usable day to day: tasks stream while the model writes, your Claude and Copilot subscriptions can run them, the agents on your machine can call Nexus (`nexus-cli connect`, the VS Code extension), the app shows what is true (a task says who ran it, one repository is one project), plans and tasks are found in any folder, and the full UI is served by the daemon. The release pipeline, which had built nothing since #62, works again and the macOS desktop app starts when opened normally. Known limits: the macOS app is not notarized (use `scripts/install.sh --desktop`), the released daemon archives carry only the light dashboard, and the streaming and subscription providers are tested against fakes.

### Added

- The VS Code extension connects the editor's own agent to Nexus: VS Code 1.101+ gets the daemon's MCP server through VS Code's MCP support; in Antigravity (whose agent reads `~/.gemini/.../mcp_config.json`) the extension offers once to add the `nexus` server through a bundled stdio bridge (`dist/mcpProxy.js`, run with the editor's own Node), keeps the entry current across updates and never touches an invalid file. Setting `nexus.mcp.autoConnect` (`ask`/`always`/`never`), command "Nexus: Connect This Editor's Agent". Until now the extension did not register an MCP server at all, although the docs said it did
- `nexus-cli connect [--write] [--agent antigravity|cursor|claude]` (and `make connect`): finds the AI agents on this machine, shows which cannot call the Nexus MCP tools and connects them (merges the nexus server into the agent's MCP config, keeps other servers and a backup, never touches invalid JSON; Claude Code through `claude mcp add`). Antigravity's MCP config was an empty file, so its agent could not use Nexus at all. New projects get the rule "report through the Nexus tools; never edit the database by hand". `docs/how-work-reaches-nexus.md` explains what Nexus does and how work reaches it
- The daemon serves the full Vue UI at `/app/` (the root redirects there) when it is built with the frontend: `make start` / `start-bg` build it automatically with Node >= 22 (`make web` by hand) and fall back to the light dashboard at `/ui` otherwise. The UI talks to the daemon it was loaded from, whatever host and port that is
- Configurable, self-linking plan and task files: `planFiles` in `.nexus/policy.json` (`plans`, `tasks` folders, `discover`) plus the settings `nexus.planFiles.*` and the command "Nexus: Choose Plan and Task Folders"; without configuration any `PLAN-n.md` / `TASK-n.md` (or `type: plan|task`, or a `plans`/`tasks` folder) anywhere in the project is found, and tasks are linked to plans by planId, the plan's task list, their folder, or mentions; tasks no plan claims are shown as "Unassigned tasks". The daemon's onboarding and the extension share one rule set tested against `testdata/planfiles/cases.json`. See `docs/plan-files.md`
- `scripts/install.sh --desktop` installs the macOS app into `~/Applications` after a checksum check and without the quarantine flag (the app is not notarized, so a browser-downloaded copy is blocked by Gatekeeper); `--beta` / `NEXUS_CHANNEL=beta` picks the newest pre-release instead of the last stable one (which is still from April)
- Claude Pro/Max can be delegated to: provider kind `cli` runs a logged-in AI command-line tool (`claude -p`, verified against the real `claude`) per request, streams its output, and a discovered "Claude CLI" can be promoted. Only known tools may run (`NEXUS_CLI_PROVIDERS` extends the list). See `docs/delegating-subscriptions.md`
- OpenAI-compatible providers use the context length the server reports (`context_length`, `context_window`, `max_model_len`) instead of always assuming 128K; the VS Code bridge reports each editor model's `maxInputTokens`
- MCP `wait_for_task` (42 tools): blocks until a task has finished and streams the model's reply as `notifications/progress` when the caller sends a progress token and `Accept: text/event-stream`; `OrchestratorService` offers its events to in-process adapters through the optional `ports.TaskEventSource`
- Anthropic, Gemini and LM Studio providers stream (`ChatStream`, shared `sse` reader), and the single-prompt path without a session store streams too; a cut-off stream is a failure that falls over to the next provider
- Live output in the clients: VS Code channel `Nexus Live Output` (`nexus.liveOutput.enabled`, command `Nexus: Show Live Task Output`) and a "Live output" block in the task detail drawer; an OpenAI-compatible server that ignores `stream: true` is still accepted (one chunk)
- OpenAI-compatible and Ollama providers stream (`ChatStream`): server-sent events / newline-delimited JSON, a cut-off stream is a failure that falls over to the next provider
- Live output: the engine publishes a task's reply on the event stream while the model writes it (`task.chunk` with `text` and `seq`, `task.restart` before every attempt: retry, next provider, each agent turn). Optional `ports.ChatStreamer` for providers; others send one chunk. Not stored. See `docs/streaming.md`
- VS Code model bridge streams: `POST /v1/chat/completions` with `"stream": true` answers with OpenAI `chat.completion.chunk` server-sent events as the editor's model produces text (a failure mid-stream arrives as an error event, a disconnect cancels the model request)
- VS Code model bridge: with `nexus.lmBridge.enabled` the extension serves an OpenAI-compatible endpoint on loopback (bearer token) in front of `vscode.lm` and registers each model the editor offers (Copilot and others) with the daemon as a `vscode-<vendor>-<model>` provider, kept in step with daemon restarts and model changes. Off by default. See `docs/vscode-model-bridge.md`
- Rule-based workflow: `.nexus/policy.json` per project (default `verify` command, `maxFileLines`, `testsFirst`, `remember`, free-text `rules`). The engine puts a token-bounded project briefing and the rules in front of every task, applies the default verification command, refuses agent writes that break the size or tests-first rules, remembers each finished task in the project knowledge (newest 30) and sends only the newest 20 session messages; the onboarding leads with the rules; `init` creates the file once. See `docs/rulebased-workflow.md`
- Agentic `edit_file` tool: replaces the single exact occurrence of a text in a project file (refused when it is missing or ambiguous), so small changes no longer need the whole file rewritten
- Cross-surface parity matrix (`internal/docscheck/surface_matrix_test.go`): every capability must exist on REST, MCP, CLI, the desktop bindings, the frontend and the VS Code extension, or say why not; CI fails otherwise
- `docs/api-reference.md` documents every REST route, guarded by a test; architecture guide covers the execution engine, provider routing and the surface matrix
- `npm run check:docs` now also covers the docs site and requires a description comment on every Vue component
- Agentic tasks: `agentic` / `maxAgentTurns` on a task let the model read and write project files over several turns and re-verify before finishing; exposed on REST, MCP, `nexus-cli`, `nexus-submit` and the UI
- Routing parity: `providerName`, `providerHint`, `modelId`, `role`, `priority` and `tags` are accepted by `submit_task` / `create_draft` and the CLIs; GitHub Copilot and LM Studio are classified correctly for role routing
- Real-daemon end-to-end suite (`go test -tags e2e ./internal/e2e/`): builds the shipped binaries and drives REST, every MCP tool, the stdio proxy, both CLIs, restart persistence, shutdown and port conflicts
- Playwright `real-daemon` project (daemon plus a fake Ollama), VS Code extension-host tests (`npm run test:host`), a Wails desktop smoke job and a GitHub Action end-to-end job
- Local-only mutation testing for Go (gremlins) and TypeScript (Stryker) via `make mutation` / `scripts/mutation.sh`, documented in `docs/mutation-testing.md`; deliberately not run in CI to save workflow minutes; `scripts/check-tsdoc.mjs` and revive `exported` doc-comment gates, and `scripts/check-file-size.sh` (500-line cap)
- `make dogfood` / `start-bg` / `stop`, root `CLAUDE.md` and `.mcp.json` so sessions in this repository start on the orchestrator, `.nvmrc`, and `docs/agent-workflow-audit.md` (evidence-based review of the agent workflow and its gaps)
- `make` now prints the target overview (default goal is `help`); new `make start`, `status`, `connect` and `init-project` targets and `docs/using-nexus.md` for running one orchestrator across all projects

### Changed

- Releases: stable versions are clean `vX.Y.Z` tags made by release-please; betas are `X.(Y+1).0-beta.N` from develop. GitVersion and `scripts/release.sh` are gone (see [docs/releasing.md](docs/releasing.md))
- The sidebar of the UI shows five things instead of nine: Mission Control, Agents, Providers, Projects and Settings. Activity, Plans, History, Backlog and Brain are tabs of one Projects hub (`/projects`, `/projects/plans`, ...); the old paths (`/plans`, `/history`, `/backlog`, `/brain`) redirect to their tab
- Removed PrimeVue, `@primevue/themes` and `primeicons` from the frontend and the docs site (epic #64). Both now use internal primitives (`UiIcon`, `UiButton`, `UiSkeleton`, `UiSelect`, `UiDrawer`, `UiToaster`/`useToast`, `UiTabs`) with design tokens, a focus trap, reduced-motion support and an SVG icon set; see `docs/ui-foundation.md`. Bundles shrank by 42-50 % (frontend JS 190 -> 95 KiB gz, docs JS 167 -> 97 KiB gz) and CI now enforces bundle budgets (`scripts/check-bundle-budget.mjs`) and bans a UI kit (`scripts/check-no-ui-kit.mjs`).
- Astro feasibility study (`docs/astro-feasibility.md`): no-go for the frontend, no-go with checkpoints for the docs.
- Playwright regression matrix for keyboard, focus, ARIA and motion (`frontend/e2e/ui-foundation.spec.ts`).

- Repository ports (`TaskRepository`, `SessionRepository`, `ModelCapabilityRepository`) take a `context.Context`; `repo_sqlite` uses the `*Context` database calls and the `noctx` exclusion is gone
- Oversized source files split along their seams (engine, orchestrator, SQLite repository, scanners, brain service, extension client, several views)
- The GitHub Action's `command` input defaults to `auto` instead of `execute`
- Coverage ratchets: frontend, docs site, GitHub Action and extension are at 100% on every metric and gated there; Go merged coverage is 97% (96.9% in CI) with the gate at 96%

### Fixed

- A flaky test compared a fixed pid with the test process's own pid
- The UI and the editor showed state that was not true: one repository appeared as several projects and "agents" (a Claude session started in `frontend/`, `src/` or a temp directory became its own project and discovered agent), every non-Copilot language model of the editor (`copilotcli/gpt-5.4`, ...) was listed as an active agent in every window, and tasks an agent had marked processing or done by hand looked like work Nexus was doing. Activities now belong to the repository (nearest `.git`), activity in temp directories is ignored, discovered sessions at sub-folders are removed, the extension no longer reports language models as agents, and a task says who ran it: `ranBy` (read from the engine's log) in the API, "Run by Nexus on X" or "Status set by an agent — Nexus did not run this task" in the task drawer and the editor tooltip
- Task rows another tool wrote straight into the database (an agent running `sqlite3`: `IN_PROGRESS`, times as text or in seconds) are repaired at daemon start, so the watchdog and the queue queries see them too
- One hand-edited task row made `GET /api/tasks/all` answer 500 ("converting driver.Value type string to a int64"), so every client, the VS Code extension included, showed the daemon as offline: an agent had run `UPDATE tasks SET status='IN_PROGRESS', updated_at=datetime('now')` on the database. The repository now reads timestamps stored as text (SQLite datetime, ISO 8601, a number in text), reads `IN_PROGRESS`/`DONE`/`ERROR`/... as PROCESSING/COMPLETED/FAILED, and a list skips a row it cannot decode (logged) instead of failing; asking for that task by id still reports it
- The extension's task view said "daemon offline" for any failure; a daemon that answers `/api/health` but fails the list now shows "Nexus daemon error" with the reason
- `init_project` / `nexus init` only learned from `CLAUDE.md`; it now also reads `AGENTS.md`, `GEMINI.md` and `.github/copilot-instructions.md` when they exist, so a project worked on by another agent is onboarded too
- The VS Code "Workspace Agents" view said "No orchestrator.json found" for a repository whose agent (here Gemini) wrote plans and tasks as markdown under `.claude/plans` and `.claude/tasks` but no `orchestrator.json`: the view now reads those files (and `.nexus/`), merges them with the JSON when there is one, and picks the active plan; the daemon's onboarding context does the same instead of reporting "Active Plan: None"
- Registering the same provider again (the VS Code bridge after a restart) replaced nothing and left a stale duplicate; the same name and model now replace each other
- The daemon kept running (and printed its ready banner) when the REST or MCP port was already in use; it now exits non-zero
- The Action failed on the first run in any project because `execute` requires a completed plan
- Views and composables that unmounted before their first fetch finished left a poller running for the rest of the session
- `PromoteTask` was declared as returning nothing in the desktop binding while Go returns the promote result
- The "Deterministic Daemon E2E" and Playwright CI jobs could not fail (a skipped script, `continue-on-error`); both now run for real
- `make stop` was a no-op; the zig cross-builds (`build-linux-*`, `build-windows-amd64`) failed to link; `make build-gui` reported success when Wails failed; `make nice` and the frontend builds failed on a fresh checkout or Node 20 with unclear errors
- Binaries built with `make build` (and every other Makefile build) lacked SQLite FTS5, so `nexus-daemon` exited at start-up with `no such module: fts5`
- `make nice` type-checked nothing in the frontend (references-only tsconfig) and ran `gofmt -w .` over `node_modules`; it now runs the real frontend and docs type-checks, the TSDoc gate and prettier

## [0.10.0-alpha] — 2026-03-14 (first 0.10.0 snapshot)

### Added

- `DiscoveredAgent` domain type and `AgentKind` string type with 10 constants (`claude-cli`, `claude-desktop`, `antigravity`, `cline`, `continue`, `codegpt`, `cursor`, `copilot`, `aichat`, `generic`)
- `AgentScanner` outbound port interface; `Orchestrator` interface gains `GetDiscoveredAgents` and `DelegateToNexus` methods
- `sys_scanner` adapter: `ScanAgents()` with 5 strategies — fs-config, vscode-extensions dir, MCP port sweep (8 ports), process-flag via `pgrep`, and process pattern matching
- SQLite `discovered_agents` table (persisted agent registry) + 4 additive columns on `ai_sessions`: `delegated_to_nexus`, `delegation_timestamp`, `agent_capabilities`, `detection_method`
- HTTP API: `GET /api/ai-sessions/discovered` and `POST /api/ai-sessions/{id}/delegate` endpoints
- VS Code extension: `AgentDetector` class — 4 detection strategies, 30 s polling, session lifecycle register/heartbeat/deregister
- VS Code extension: `AISessionsTreeProvider` — `nexus.aiSessions` tree view with colour-coded status icons
- VS Code extension: `nexus.delegateToNexus` command with 3 delivery paths (cli: writes `.nexus-delegate.md`; mcp: `submitTask`; copilot: `chat.open`)
- VS Code extension: `nexus.delegateAllSessions` command
- `vscode-extension/package.json`: new `nexus.enableMCPPortSweep` configuration property
- Frontend: `AIAgentsView.vue` — AI agents dashboard with 10 s polling and "Delegate All Active" button
- Frontend: `AISessionCard.vue` — per-session card with collapsible live task timeline via EventSource
- Root-level pre-commit tooling: husky v9, lint-staged v15, prettier v3 (`gofmt -w` on `.go`; `prettier --write` on TS/Vue/JSON/MD/CSS)

### Changed

- `OrchestratorService` gains `SetAgentScanner()` and `SetDiscoveredAgentRepo()` option setters; `GetDiscoveredAgents()` uses a 30 s result-cache TTL
- Both entry points (`main.go`, `cmd/nexus-daemon/main.go`) wire `AgentScanner` and `DiscoveredAgentRepo`
- `frontend/src/utils/time.ts` (new): unified `relativeTime`/`timeAgo`/`formatDate` helpers — duplicate inline functions removed from 6 Vue components
- `frontend/src/types/domain.ts` `Task` interface: added `retryCount?: number`

### Fixed

- Test mocks for `ports.Orchestrator` in `internal/adapters/inbound/cli/root_test.go` and `internal/adapters/inbound/mcp/server_test.go` now implement the full interface (added `GetDiscoveredAgents` and `DelegateToNexus` stubs)

## [0.9.4] — 2026-03-12

### Added

- VS Code extension: "Workspace Agents" read-only sidebar tree view (`nexus.workspaceAgents`) showing orchestration state from `.claude/orchestrator.json` in all open workspace folders
- VS Code extension: `nexus.refreshWorkspaceAgents` command with toolbar refresh button
- VS Code extension: `WorkspaceScanner` — file-system watcher on `.claude/orchestrator.json` per workspace folder; auto-refreshes the tree on file changes
- `DiscoveryService`: `InvalidateHealthCache()` public method; called by `TriggerScan` so a manual scan always returns fresh provider data

### Fixed

- Provider health-check over-polling: `DiscoveryService.ListProviders()` previously called `Ping()` (and `GetAvailableModels()`) on every request; now uses a 30-second TTL cache per provider
- Circuit-breaker backoff: providers with 3+ consecutive `Ping()` failures are checked with exponentially increasing intervals (30s → 60s → 120s → … capped at 10 min), preventing repeated hammering of unreachable backends
- `FindForModel()` no longer calls `GetAvailableModels()` live on each candidate — uses cached model lists

### Changed

- `frontend/src/composables/useProviders.ts`: polling interval 5 s → 30 s (matches backend cache TTL)
- `vscode-extension/src/extension.ts`: status bar polling interval 10 s → 30 s (status bar calls `/api/providers` which is now cached)

## [0.9.3] — 2026-03-12

### Added

- Wails desktop bindings for AI Sessions (`ListAISessions`, `RegisterAISession`, `DeregisterAISession`) in `app.go`
- CORS middleware in HTTP API for Wails WebView and local browser access (`wails://wails.localhost`, `http://localhost:*`)
- `registerAISession()` function in `wails.ts` (previously missing entirely)
- VS Code extension: `OutputChannel` for `Nexus Orchestrator` — session monitor logs visible in Output panel
- `dist/desktop/` and `dist/vscode/` centralized output directories for GUI and VS Code VSIX

### Fixed

- AI Sessions view shows "Load failed" — `listAISessions`/`deregisterAISession` in `wails.ts` were making raw hardcoded HTTP calls (`http://127.0.0.1:63987`) bypassing the Wails IPC binding pattern; fixed to use `isWails()` with proper `window.go` bindings
- Task Queue view rendered black — `DashboardView` used `h-full` inside a flex container with `padding-bottom: 208px`, and the task list `div` lacked `min-h-0`, preventing `overflow-auto` from activating; `TaskSubmitForm` lacked `flex-shrink-0` and was collapsed to zero height
- VS Code Copilot not recognized — `SessionMonitor.detectAndRegister()` was called once at activation with no retry; added exponential backoff (2 s / 5 s / 10 s) so Copilot models are detected even when the extension host activates before Copilot finishes loading
- `make build-all` now builds all artifacts: CLI/daemon (all platforms) + Wails GUI + VS Code extension + frontend

### Changed

- Makefile: added `DIST_DESKTOP` and `DIST_VSCODE` variables; `build-gui` copies Wails output to `dist/desktop/`; `build-vscode` outputs VSIX to `dist/vscode/`; `build-all` includes `build-frontend build-vscode build-gui`
- `.github/workflows/publish.yml`: all `build/bin/` artifact paths → `dist/desktop/`; VSIX path → `dist/vscode/nexus-orchestrator.vsix`
- `.gitignore`: added `/dist/desktop/` and `/dist/vscode/`

## [0.9.2] - 2026-03-12

### Added

- GUI **Task History** view (`HistoryView.vue`) — browse completed/failed/cancelled tasks with status filter (All / Completed / Failed / Cancelled) and `TaskDetailDrawer` detail panel; sidebar "History" nav item
- GUI **Settings** view (`SettingsView.vue`) — Provider Connections section (list/add/edit/remove provider configs), Queue cap display, Server addresses with copy-to-clipboard; sidebar "Settings" nav item

### Changed

- README Features section rewritten as a grouped matrix covering all v0.9.x capabilities across 6 categories (Core, LLM Backends, Provider Discovery, Task Management, Interfaces, Observability)
- README Dogfooding section replaced with generic 4-step workflow; removed stale PLAN-002 task file references
- README Quick Start: added VS Code Extension install subsection cross-linking `vscode-extension/README.md`

### Fixed

- **Orchestrator startup recovery** — tasks stuck in `PROCESSING` at daemon crash are automatically re-queued on next startup (`recoverStuckTasks()` in `NewOrchestrator()`)
- **Path normalization** — `ProjectPath` is now cleaned to an absolute path before storage (prevents relative-path task lookup mismatches)
- **Queue cap** — `SubmitTask()` returns `ErrQueueFull` when queued task count ≥ cap (default 50, configurable via `WithQueueCap(n)`)
- **Retry limit** — failing LLM calls are retried up to 3 times (`maxRetries = 3`) before task moves to `StatusFailed`; `RetryCount` persisted on `domain.Task`

## [0.9.1] - 2026-03-12

### Fixed

- `make build-all` cross-compilation now works with zig 0.15.x — added `-tags netgo,osusergo` and `-extldflags='-static'` to Linux targets, eliminating musl `__errno_location` / `pthread_*` linker errors
- VS Code extension now auto-registers the `nexus-orchest` MCP server via `contributes.mcpServers` (VS Code 1.99+) — no manual `.vscode/mcp.json` required
- VS Code extension rebuilt at v0.2.0: bundles `SessionMonitor` (PLAN-022) and AI session auto-registration with daemon

### Changed

- VS Code extension minimum engine version bumped to `^1.99.0` to support `contributes.mcpServers`
- Linux cross-compilation uses `-tags netgo,osusergo` (pure-Go DNS/user) and `-extldflags='-static'` (static musl) to support zig 0.15.x

## [0.9.0] - 2026-03-12

### Added

#### Universal AI Session Orchestration (PLAN-022)

- `AISession` domain type with `AISessionStatus` (`active`/`idle`/`disconnected`) and `AISessionSource` (`mcp`/`vscode`/`http`) enums; `IsTerminal()` predicate on status
- `AISessionRepository` outbound port (5 methods: save, get, list, update-status, delete) and `AISessionMonitor` inbound port
- SQLite `ai_sessions` table with additive schema migration; `AISessionRepo` outbound adapter sharing the existing `*sql.DB`
- `RegisterAISession`, `ListAISessions`, `DeregisterAISession` methods on `OrchestratorService` and the `Orchestrator` port interface
- HTTP API: `POST /api/ai-sessions` (201), `GET /api/ai-sessions` (200), `DELETE /api/ai-sessions/{id}` (204/404) — external AI agents can self-register
- MCP tools `register_session` and `get_ai_sessions` (total: 14 tools) — MCP clients announce themselves via JSON-RPC 2.0
- GUI "AI Sessions" view (`AISessionsView.vue`) with SSE real-time updates and 5s polling fallback; status-coloured session cards; "Disconnect" action; sidebar nav item
- VS Code extension `SessionMonitor` — detects GitHub Copilot via `vscode.lm.selectChatModels`, auto-registers with daemon, 60s heartbeat, graceful deregister on extension deactivate; session count added to status bar tooltip
- `AISessionRepo` wired into both daemon (`cmd/nexus-daemon/main.go`) and Wails desktop (`main.go`) entry points

#### System-Wide Provider Discovery + Background Service Mode (PLAN-023)

- `DiscoveredProvider` domain type with `DiscoveryMethod` (`port`/`cli`/`process`) and `DiscoveryStatus` (`reachable`/`installed`/`running`) enums
- `SystemScanner` outbound port; `sys_scanner` adapter probes 6 TCP ports, 5 CLI tools, and 4 running processes with 8-goroutine semaphore and 5s deadline
- `GetDiscoveredProviders`, `TriggerScan`, `PromoteProvider` methods on the `Orchestrator` port and service; 30s periodic re-scan (configurable via `NEXUS_SCAN_INTERVAL`)
- HTTP API: `GET /api/providers/discovered`, `POST /api/providers/discovered/scan`, `POST /api/providers/promote/{id}`
- MCP tools `discover_providers` and `promote_provider`
- In-app log console (`LogHub` SSE fan-out with 500-entry ring buffer; `GET /api/logs`; `LogPanel.vue` with drag-resize, level filter, auto-scroll)
- `DiscoveryView.vue` with provider discovery panel and sidebar nav
- Wails `HideWindowOnClose: true` — desktop app hides to tray instead of quitting; `OnBeforeClose` hook

#### Multi-Project Planning & Idea Staging (PLAN-024)

- `DRAFT` and `BACKLOG` task statuses; `Priority` (`critical`/`high`/`medium`/`low`) and `Tags []string` fields on `Task`; `ProviderName` per-task routing override
- SQLite additive migrations for new columns
- Backlog CRUD on HTTP API (`POST /api/tasks/draft`, `GET /api/tasks/backlog`, `POST /api/tasks/promote/{id}`), MCP, CLI, and Wails binding
- `BacklogView.vue`, `BacklogList.vue`, `ProjectSelector.vue` GUI components; `TaskSubmitForm.vue` split-button for submit vs. save-to-backlog

### Fixed

- MCP JSON Schema: `"type": "array"` properties (`contextFiles`, `tags`) now correctly include `"items": {"type": "string"}` — fixes Copilot/Claude Desktop tool validation error
- All download links on docs site now resolve correctly — prefix corrected from
  `nexusOrchestrator-*` to `nexus-orchestrator-*` to match actual GitHub Release artifact names
- macOS Desktop download links now point to `.zip` format (matching pipeline output);
  previously linked to `.tar.gz` which would 404
- Checksum verification examples on downloads page now reference correct file names

### Added (standalone)

- macOS Gatekeeper / quarantine workaround instructions on Downloads page
  (prominent warning section explaining "Apple could not verify" is expected for
  unsigned open-source apps, with right-click and `xattr` solutions)
- macOS first-run setup instructions added to Getting Started guide

## [0.8.0] - 2026-03-12

### Added

#### Provider Management (PLAN-018)

- Configurable Ollama and LM Studio base URLs — override defaults via `NEXUS_OLLAMA_BASE_URL` and `NEXUS_LMSTUDIO_BASE_URL` environment variables; also configurable in the GUI
- `BaseURL` and `Error` fields added to `ProviderInfo` so the frontend can display the live endpoint and error state
- SQLite-persisted provider CRUD (`ProviderConfigRepository` port + `repo_sqlite` implementation)
- Providers management panel in the Wails GUI: add, edit, delete configured providers with preset URLs for LM Studio, Ollama, OpenAI, Anthropic, and custom OpenAI-compatible endpoints
- API key field masked (`***`) in all HTTP responses to prevent credential leakage
- VS Code extension (`vscode-extension/`) with task submit, task queue view, and status bar provider indicator

#### Release Pipeline (PLAN-019)

- `@vscode/vsce` packaging for the VS Code extension added to `publish.yml` — VSIX artifact included in every GitHub Release
- `build-vscode` job added to `ci.yml` for smoke-test validation of the extension on every PR
- VS Code extension download section added to the docs Downloads page and Homepage feature list

### Fixed

#### GUI Provider Display (PLAN-020)

- `ProviderInfo` TypeScript fields corrected from PascalCase (`Name`, `Active`, `ActiveModel`, `Models`) to camelCase (`name`, `active`, `activeModel`, `models`) to match Go JSON serialisation — provider cards were rendering blank before this fix
- `AppSidebar.vue` navigation wired with `defineEmits` — clicking "Providers" now correctly switches the view
- `ProvidersView.vue` created as a full-page provider management view (discovered providers grid + configured provider CRUD)

## [0.2.0] - 2026-03-11

### Added

#### MCP Server & Session Isolation (PLAN-001)

- MCP JSON-RPC 2.0 inbound adapter (`internal/adapters/inbound/mcp/`) listening on `:63988`
- 6 MCP tools: `submit_task`, `get_task`, `get_queue`, `cancel_task`, `get_providers`, `health`
- Per-project session isolation via `domain.Session` and `domain.Message` types
- `SessionRepository` port and SQLite implementation (`repo_sqlite.SessionRepo`)
- `Chat([]domain.Message)` multi-turn method on all LLM adapters
- `OrchestratorService` fallback to `GenerateCode()` when `sessionRepo == nil`

#### Context-Window Guard (PLAN-004)

- Token pre-flight check that blocks tasks exceeding the model's context window
- `StatusTooLarge` domain constant for rejected oversized tasks
- `GetContextWindowSize()` method on the `LLMClient` port

#### Smart Multi-Provider Routing (PLAN-005)

- `ModelID` and `ProviderHint` fields on `domain.Task` for targeted routing
- `FindForModel()` with automatic failover in `DiscoveryService`
- `llm_openaicompat` outbound adapter (OpenAI / GitHub Copilot / Azure OpenAI)
- `llm_anthropic` outbound adapter (Anthropic Claude)
- `StatusNoProvider` domain constant for tasks with no available provider
- Environment variable provider configuration: `NEXUS_OPENAI_BASE_URL`, `NEXUS_OPENAI_API_KEY`, `NEXUS_ANTHROPIC_API_KEY`

#### UI Provider & Model Control (PLAN-006)

- `ProviderConfig` domain type for runtime cloud provider registration
- `RegisterCloudProvider`, `RemoveProvider`, `GetProviderModels` methods on `Orchestrator` port
- HTTP CRUD endpoints: `POST /api/providers/{id}`, `GET /api/providers/{id}`, `DELETE /api/providers/{id}`
- Task submission form and provider management panel in the Wails GUI dashboard

#### E2E & Unit Tests (PLAN-008)

- MCP integration tests
- HTTP API coverage tests (provider CRUD, cancel, error paths)
- SSE event lifecycle tests
- Process-level smoke test script (`scripts/e2e-smoke.sh`)

#### GitHub Pages Documentation (PLAN-009)

- GitHub Pages documentation site covering architecture, API reference, getting started, and MCP integration
- `CommandType` field on `domain.Task` (`plan` / `execute` / `auto`) with smart validation in the orchestrator
- `CommandType` support in the HTTP API and MCP `submit_task` tool

#### Cross-Platform Release Pipeline (PLAN-010)

- GitHub Actions release pipeline producing CLI and daemon binaries for 5 platforms and Wails desktop for 4 platforms
- macOS code signing and notarization support (activated when `APPLE_CERTIFICATE` secret is set)
- `scripts/install.sh` one-line installer
- Downloads landing page on GitHub Pages

#### Industry-Grade Hardening (PLAN-011)

- Version injection via `ldflags -X main.version` for all binary builds
- Checksum verification and improved error handling in `install.sh`

#### Semantic Versioning (PLAN-012)

- `GitVersion.yml` configuration for GitVersion 6.x semantic versioning
- MIT `LICENSE` file

#### Unified Publish Pipeline (PLAN-014)

- `publish.yml` unified workflow replacing three separate workflows; eliminates `GITHUB_TOKEN` cross-trigger bug
- Desktop archive naming uses `-desktop-` prefix to avoid collision with CLI artifacts

#### Production GitHub Action (PLAN-015)

- `github-action/` — production-grade Node20/TypeScript GitHub Action for submitting tasks from CI
- Built-in agent identity loading from `el-j/agency-agents`
- 24 unit tests covering action logic

#### Release Finalization (PLAN-016)

- `CHANGELOG.md` (this file)

### Changed

#### CI Action Versions (PLAN-013)

- Updated all GitHub Actions to latest stable versions: `gittools/actions@v4.3.3`, zig 0.14.0 cross-compiler

### Fixed

#### Security Hardening (PLAN-007)

- Path traversal vulnerability in `fs_writer`: attacker-controlled filenames could escape the project directory
- Arbitrary file read in `ReadContextFiles()` via the same path traversal vector
- HTTP request body size limit added to prevent DoS via oversized payloads
- SQLite hardening: WAL journal mode, `PRAGMA busy_timeout`, `PRAGMA foreign_keys=ON`, connection pool limits applied
- XSS vulnerability in HTML dashboard (`onclick` handler JavaScript string context was unescaped)
- Goroutine lifecycle moved out of `internal/core/services/` into inbound adapter layer (hexagonal architecture compliance)
- Systematic error swallowing in `processNext()`: all `repo.UpdateStatus` / `repo.UpdateLogs` failures are now logged
- Post-`Stop()` use-after-free: `SubmitTask()` now returns `ErrStopped` after shutdown

#### Release Pipeline (PLAN-016)

- Removed `version.yml` and `release.yml` (superseded by `publish.yml`); fixes release pipeline trigger regression

### Security

- Resolved path traversal in `fs_writer` and `ReadContextFiles()` — untrusted input is now validated against the project root before any file operation
- HTTP body size cap prevents memory exhaustion from malformed or malicious API requests
- SQLite `PRAGMA foreign_keys=ON` prevents referential integrity violations; WAL mode reduces write contention

[Unreleased]: https://github.com/el-j/nexus-orchestrator/compare/v0.15.0...HEAD
[0.15.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.9.4...v0.10.0
[0.9.4]: https://github.com/el-j/nexus-orchestrator/compare/v0.9.3...v0.9.4
[0.9.3]: https://github.com/el-j/nexus-orchestrator/compare/v0.9.2...v0.9.3
[0.9.2]: https://github.com/el-j/nexus-orchestrator/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/el-j/nexus-orchestrator/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/el-j/nexus-orchestrator/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/el-j/nexus-orchestrator/releases/tag/v0.8.0
[0.2.0]: https://github.com/el-j/nexus-orchestrator/releases/tag/v0.2.0
