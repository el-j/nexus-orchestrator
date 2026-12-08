---
id: TASK-686
title: 'Weeding: split oversized files by responsibility'
role: coder
planId: PLAN-086
phase: 0
status: done
dependencies: [TASK-684]
issue: 217
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Every non-test Go file over 400 lines (automode, brain_service, ports, handlers_tasks, httpapi_client/client, gateway, task_service, dashboard, sys_scanner/scanner, execution_engine, planfiles, tools_sessions) is split into focused files; `ports.go` by port; tests over 600 lines split likewise.
- Same for TS/Vue sources over 400 lines (MissionControlView, wails.ts, DownloadsView, submitTask, nexusClient, SettingsView, AgentsView).

## Acceptance criteria

- [ ] No non-test source file over 400 lines and no test over 600, outside generated code.
- [ ] Pure moves plus extraction: no behaviour change.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-684

## Progress

Done (PRs #248, #250): no Go source over 400 lines, no Go test over 600; extension and docs sources split.
Left: eight frontend views over 400 lines and `types/wails.ts`. Held until decision D2 (#234), because
those views may be retired, and `types/wails.ts` is replaced by the generated contract in TASK-690.

Done (weeding pass 2): complete. See CHANGELOG [Unreleased].
