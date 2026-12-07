# Nexus plan: reusable infrastructure with small operator surfaces

Date: 2026-12-04  
Status: proposed; no APIs, UI or release artifacts removed  
Companions: [cross-project audit and vision](../../virtualAgencyProject/planning/audits/2026-12-04-nexus-agency-architecture-vision.md) · [Virtual Agency plan](../../virtualAgencyProject/planning/2026-12-04-nexus-agency-transition.md)

## Outcome

Nexus remains useful independently of Virtual Agency: a local-first execution control plane with CLI, MCP, HTTP/SSE, model routing, project knowledge and technical verification. VA owns agency business and daily project UX. Nexus keeps minimal diagnostics/configuration usable even when VA is offline.

The intended destination is not necessarily many network daemons. `internal/bootstrap/runtime.go` currently composes the services in one process. Keep that deployment unless scaling, fault isolation or independent lifecycle needs justify a split; the standalone binaries do not by themselves prove distributed state consistency.

## Decision D1: who owns what (decided 2026-12-06, owner)

Nexus is the complete system for agentic work. Virtual Agency (VA) is the control instance that sets up and runs an agency on top of it.

**Nexus owns** everything that makes agents do work well, each as its own small, well-named service behind the one contract:

- retrieval (RAG) and the project brain, with provenance, refresh, retention and deletion;
- token optimisation: context budgets, history trimming, tailoring to the model tier;
- agent handling: sessions, claims, heartbeats, the agent loop, verification and self-healing;
- providers: discovery, health, lifecycle, secrets, and deterministic routing by role and ladder;
- auto-shifting between models and providers (fallback chains, cooldowns, subscription limits);
- intercommunication between agents and clients (REST, MCP, SSE, CLI, editor).

**VA owns** the agency: self-created teams, hired knowledge, the implementation of each project, and the end-user authorisation. It may use one or several Nexus connections (one per project, team or provider group).

**Both directions are optional.** VA must work alone, with its own native execution path. Nexus must work with no VA at all. Nexus makes VA better at complex workloads by separating them across providers and models; that is an enhancement VA can switch on, never a dependency.

**Consequences for the contract**

- The contract is addressed to any client, not to VA only: VA, the editor extension, CI and CLIs are all consumers of the same versioned surface.
- Nexus exposes capabilities (what this daemon can do, which version) so a client can adapt; VA never assumes a Nexus feature without asking.
- VA's end-user identity never reaches Nexus as a trust decision. Nexus authenticates the calling service and scopes it to projects; it does not know VA's users.
- A VA with several Nexus connections treats each as an independent endpoint with its own capabilities and health.
- Nothing in Nexus may require VA state to run a task; nothing in VA may require Nexus to run a workflow.

## Decision D2: UI sunset policy (decided 2026-12-07, owner)

**Keep both.** The desktop app and the full `/app/` UI stay and nothing is removed in v0.16.0. A small operator UI (daemon, router, brain, runner) and a headless image ship next to them. Any later sunset is announced separately with a written window, a bookmark migration and a rollback, and only once the operator UI covers every flow the old UI offers (the inventory of TASK-704 decides that). Until then the surface matrix keeps its desktop and frontend columns; exemptions are explicit per capability, not blanket.

## Decision D3: authentication between VA and Nexus (decided 2026-12-07, owner)

**Static service tokens with scopes.** Keep bearer tokens for the API and MCP endpoints and add scopes (at least read, submit and admin) with an optional per-project binding. TLS is terminated by a reverse proxy and documented, not built into the daemon. VA end-user authorisation stays in VA; Nexus only sees service credentials. Mutual TLS is not part of v0.16.0. Scopes (read, submit, admin) are built on REST (`docs/scoped-access.md`); per-project binding and scoped MCP tools are not, so a multi-tenant claim stays gated and is not made in v0.16.0 (TASK-709).

## 1. Decide and publish the service contract

1. Inventory actual REST routes in `internal/adapters/inbound/httpapi/routes.go`, gateway `/v1`, MCP tools, CLIs, editor extension and Wails bindings. Record payloads, errors, auth, pagination, streaming, cancellation, defaults and state ownership. Separate supported contracts from internal implementation.
2. Publish a release/SHA-based compatibility policy and machine-readable capability/version discovery. The `1.0.0` how-to value is not by itself a release guarantee. Add consumer-driven contract fixtures for the selected VA release; test serialized request and response behavior, not just route presence.
3. Define explicit transport and authorization for each consumer. Keep HTTP suitable for VA's backend; MCP supports agents, with an intentionally smaller authorized tool surface where appropriate. Preserve backward compatibility with an announced sunset for any removed surface.

**Exit:** VA and an independent CLI/MCP consumer pass contract tests against the same immutable Nexus release; unsupported capabilities and incompatible versions are explicit.

## 2. Reliable task execution across a process boundary

1. Specify task creation, draft/promotion, status, cancellation, timeouts and terminal states. Identify which operations can run verification or mutate files, and when they are safe to retry.
2. Add or prove durable client-supplied idempotency and lookup/reconciliation for submit and promotion. After an accepted request whose response was lost, retry must return/recover the same logical attempt rather than schedule duplicate work. Define deduplication scope, retention and conflict behavior; validate across daemon restart.
3. Specify events, IDs, ordering and delivery guarantees. If SSE replay is unavailable, document it and provide authoritative task read/reconciliation; clients must handle missed/duplicate/out-of-order notifications. Distinguish cancellation accepted from a running process actually stopped.
4. Make execution policy, allowed workspace roots, command scope, isolation and resource/turn/time budgets explicit. Treat task text, files and retrieved knowledge as untrusted. Preserve and test runner and agentic behavior across the pinned release.

**Exit:** real-daemon tests cover response loss, process restart, retries, draft promotion, event disconnect and cancellation without duplicate writes or false completion.

## 3. Project brain and artifact boundaries

1. Provide stable project/namespace identity and lifecycle independent of machine-specific filesystem paths; define authorized path mapping and what a remote client may read/write.
2. Specify knowledge ingest provenance, source version, refresh, re-index, tenant/project access, retention, export and deletion. Provide diagnostics for stale or failed ingestion and whether hybrid/vector search is enabled.
3. Keep FTS/BM25 behavior explicit; embeddings are optional in the daemon and local standalone brain wiring must be tested separately. Vector search currently scans stored entries; measure scale before promising service-level performance. Do not describe keyword-only search as guaranteed semantic retrieval.
4. Support an exact, durable artifact/context handoff contract agreed with VA: identifiers, ordered manifests, checksums, bounds, permissions and failure signaling. This may use shared workspaces or a dedicated artifact service/API; choose after a design spike. Search results and token-budgeted contexts are supplementary and cannot guarantee complete required inputs.

**Exit:** two isolated projects with similar queries cannot leak context; required source artifacts are delivered exactly, ingest failures and truncation are visible, and cleanup/deletion is verified.

## 4. Model routing and provider management

1. Make provider configuration, discovery, explicit promotion, credentials, routing ladders, health/cooldown and usage authoritative in Nexus mode. Publish semantics for role, provider/model overrides, cost/privacy constraints and model capability mismatch.
2. Document and test differences between daemon gateway and standalone `nexus-router`: the standalone binary initializes local discovery/gateway even when a remote daemon address is configured; do not assume that `NEXUS_ADDR` makes its inference share daemon routing state. Establish whether and how configuration and usage are shared before advertising a single authority.
3. Support secure migration/import without logging secrets; define conflict detection, rotation, rollback and export limitations. Protect explicit admin operations from ordinary agent access. Verify streaming, error handling and role/provider selection with both local and external adapters.

**Exit:** provider lifecycle and intended routing work through authenticated interfaces with deterministic overrides; secrets do not leak; independent deployment modes are accurately documented.

## 5. Replace the heavy UI carefully

Inventory each function in full `/app/`, `/ui`, Wails and extension. Classify as **agency workflow → VA**, **operator diagnostic/config → small Nexus UI**, or **CLI/MCP/API only**. Validate real users and downstream integrations before removing anything.

Proposed minimum operator views:

| Surface | Minimum useful information                                                                                               |
| ------- | ------------------------------------------------------------------------------------------------------------------------ |
| Daemon  | Version/capabilities, health/dependencies, execution queue and recent errors, authenticated access status.               |
| Router  | Provider/model health, routing choice, cooldown and usage; privileged configuration only after authorization.            |
| Brain   | Project/index status, ingestion freshness/failures and scoped query diagnostics; no unrestricted cross-project browsing. |
| Runner  | Current/last execution, verification result and logs, with safe cancellation when actually supported.                    |

These can be tabs in one small UI initially; one UI per independently deployed service is optional, not a requirement to create more processes. Decide whether desktop remains an optional client, is replaced, or is deprecated; decide how existing bookmarks and `/app/` users migrate. Keep `/ui` where useful and offer a CLI recovery path. Do not make a UI required for the daemon, CLI, MCP or Docker build.

Update the Docker frontend embedding stage, Wails build/release packaging, root redirects, extension integrations, documentation, UI tests and `internal/docscheck/surface_matrix_test.go` only after mapping each capability to a supported surface. Replace unconditional desktop/frontend parity with explicit exemptions and continued contract tests; don't simply delete failing checks.

**Exit:** a headless image starts and offers HTTP/MCP/CLI without the large frontend; operator diagnosis works with VA offline; all removed user flows have a documented replacement, deprecation window and rollback.

## 6. Deployment, security and operations

- Keep loopback-first defaults; for containers or remote access require explicit network restrictions, service authentication, appropriate TLS termination and host/origin policy. The standalone gateway's optional key/CORS behavior differs from the daemon's guarded mount; test both.
- Separate VA end-user authorization from Nexus service credentials. A shared bearer token alone does not establish per-project isolation. Gate any multi-tenant claim on demonstrated scoped access and workspace isolation.
- Specify backups/restores and migration for the SQLite execution and brain stores; no destructive re-index or secret migration without rollback. Do not make independently running processes share writable SQLite over an unsuitable network filesystem.
- Report per-service readiness, task backlog, errors, ingestion state, model routing, token/cost accounting and correlation IDs without logging secrets or private prompt contents by default.
- Preserve old release artifacts during rollout and make rollback safe for already accepted tasks.

## Sequencing and release gates

1. Agree on ownership, audience and UI deprecation decisions; inventory current clients and pin release.
2. Deliver contracts/auth/idempotency/reconciliation and project/workspace identity.
3. Prove one VA workflow with exact artifact handoffs and optional retrieval; verify provider migration and native-mode independence on the VA side.
4. Ship small operator surface/headless packaging in parallel with the old UI, then announce any sunset.
5. Remove full UI/desktop only after users have a supported alternative and release/rollback gates pass. Consider actual service separation only after evidence warrants it.

Run focused Go/CLI/UI tests for touched code; require real-daemon contract and failure-injection tests, security/isolation checks, and integration with the pinned VA consumer before declaring the migration complete. This plan is based on static inspection; no runtime validation or release certification has been performed.
