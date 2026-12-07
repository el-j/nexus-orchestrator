---
id: PLAN-086
title: 'Agency infrastructure transition (v0.16.0)'
status: active
createdAt: 2026-12-06
tasks:
  [
    TASK-683,
    TASK-684,
    TASK-685,
    TASK-686,
    TASK-687,
    TASK-688,
    TASK-689,
    TASK-690,
    TASK-691,
    TASK-692,
    TASK-693,
    TASK-694,
    TASK-695,
    TASK-696,
    TASK-697,
    TASK-698,
    TASK-699,
    TASK-700,
    TASK-701,
    TASK-702,
    TASK-703,
    TASK-704,
    TASK-705,
    TASK-706,
    TASK-707,
    TASK-708,
    TASK-709,
    TASK-710,
    TASK-711,
    TASK-712,
    TASK-713,
    TASK-714,
  ]
---

# PLAN-086 — Agency infrastructure transition (v0.16.0)

Implements `docs/2026-12-04-agency-infrastructure-transition.md`: Nexus stays useful on its own as a local-first execution control plane, with small operator surfaces, while Virtual Agency owns agency workflow. Phase 0 weeds the codebase first (dead code, duplication, oversized files) so the new work lands on clean ground.

**Owner decisions** (tasks 689, 703, 707) gate the work behind them. Nothing is removed from the UI or desktop app before decision D2 and tasks 704 to 706.

**Release:** v0.16.0 (a minor: new capabilities and contracts). Tracked as the GitHub milestone _v0.16.0 – Agency infrastructure_: epic #246 and issues #214 to #245, one per task (the issue number is in each task file).

## Phase 0: Weeding

| Task     | Title                                                                | Role     | Status | Issue |
| -------- | -------------------------------------------------------------------- | -------- | ------ | ----- |
| TASK-683 | Weeding: remove dead code, unused parameters and style findings (Go) | coder    | done   | #214  |
| TASK-684 | Weeding: remove duplicated Go code in adapters (26 duplicate blocks) | coder    | done   | #215  |
| TASK-685 | Weeding: remove duplicated TypeScript and Vue code                   | frontend | done   | #216  |
| TASK-686 | Weeding: split oversized files by responsibility                     | coder    | todo   | #217  |
| TASK-687 | Weeding: finish the complexity list from the 2026-12-06 audit        | coder    | todo   | #218  |
| TASK-688 | Weeding: make it stick with CI gates                                 | tooling  | todo   | #219  |

## Phase 1: Service contract

| Task     | Title                                                                           | Role         | Status | Issue |
| -------- | ------------------------------------------------------------------------------- | ------------ | ------ | ----- |
| TASK-689 | Decision D1: ownership and audience boundaries between Nexus and Virtual Agency | owner        | done   | #220  |
| TASK-690 | Contract inventory: routes, gateway, MCP tools, CLIs, extension, Wails bindings | architecture | done   | #221  |
| TASK-691 | Capability and version discovery                                                | backend      | done   | #222  |
| TASK-692 | Compatibility policy and consumer-driven contract fixtures                      | tester       | done   | #223  |

## Phase 2: Reliable task execution

| Task     | Title                                                    | Role         | Status | Issue |
| -------- | -------------------------------------------------------- | ------------ | ------ | ----- |
| TASK-693 | Task lifecycle and retry-safety specification            | architecture | done   | #224  |
| TASK-694 | Real-daemon failure-injection tests                      | tester       | done   | #225  |
| TASK-695 | Explicit execution policy: roots, command scope, budgets | security     | done   | #226  |

## Phase 3: Brain and artifact boundaries

| Task     | Title                                                         | Role         | Status | Issue |
| -------- | ------------------------------------------------------------- | ------------ | ------ | ----- |
| TASK-696 | Project and namespace identity independent of paths           | backend      | done   | #227  |
| TASK-697 | Knowledge provenance, refresh, retention, export and deletion | backend      | done   | #228  |
| TASK-698 | Artifact and context handoff contract                         | architecture | done   | #229  |
| TASK-699 | Isolation test: no context leaks between projects             | tester       | todo   | #230  |

## Phase 4: Routing and provider management

| Task     | Title                                                                            | Role     | Status | Issue |
| -------- | -------------------------------------------------------------------------------- | -------- | ------ | ----- |
| TASK-700 | Authoritative provider lifecycle and deterministic routing                       | backend  | done   | #231  |
| TASK-701 | Daemon gateway versus standalone nexus-router: document and test the differences | tester   | done   | #232  |
| TASK-702 | Secure provider migration, rotation and admin protection                         | security | done   | #233  |

## Phase 5: Operator UI and headless packaging

| Task     | Title                                                 | Role         | Status | Issue |
| -------- | ----------------------------------------------------- | ------------ | ------ | ----- |
| TASK-703 | Decision D2: UI sunset policy                         | owner        | done   | #234  |
| TASK-704 | UI capability inventory and classification            | architecture | done   | #235  |
| TASK-705 | Small operator UI: daemon, router, brain, runner      | frontend     | done   | #236  |
| TASK-706 | Headless image and explicit surface-matrix exemptions | tooling      | done   | #237  |

## Phase 6: Deployment, security and operations

| Task     | Title                                                                        | Role     | Status | Issue |
| -------- | ---------------------------------------------------------------------------- | -------- | ------ | ----- |
| TASK-707 | Decision D3: authentication model between VA and Nexus                       | owner    | done   | #238  |
| TASK-708 | Service authentication, TLS guidance and host/origin policy                  | security | done   | #239  |
| TASK-709 | Scoped access and the multi-tenant claim gate                                | security | todo   | #240  |
| TASK-710 | Backup, restore and migration of the SQLite stores                           | backend  | todo   | #241  |
| TASK-711 | Observability: readiness, backlog, errors, routing, cost and correlation IDs | sre      | todo   | #242  |
| TASK-712 | Rollout safety: keep old artifacts and safe rollback                         | sre      | todo   | #243  |

## Phase 7: Proof and release

| Task     | Title                                              | Role    | Status | Issue |
| -------- | -------------------------------------------------- | ------- | ------ | ----- |
| TASK-713 | VA integration proof against the release candidate | tester  | todo   | #244  |
| TASK-714 | Release v0.16.0                                    | tooling | todo   | #245  |
