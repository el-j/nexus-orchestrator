---
id: TASK-705
title: 'Small operator UI: daemon, router, brain, runner'
role: frontend
planId: PLAN-086
phase: 5
status: done
dependencies: [TASK-704, TASK-691]
issue: 236
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 5: Operator UI and headless packaging. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Tabs for daemon (version, capabilities, health, queue, errors), router (health, routing, cooldown, usage), brain (index status, ingestion freshness) and runner (current/last execution, logs, cancel).
- Runs alongside the existing UI.

## Acceptance criteria

- [x] Operator diagnosis works with VA offline; UI tests at 100% coverage.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-704, TASK-691
