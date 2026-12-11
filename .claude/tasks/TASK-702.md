---
id: TASK-702
title: 'Secure provider migration, rotation and admin protection'
role: security
planId: PLAN-086
phase: 4
status: done
dependencies: [TASK-700]
issue: 233
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 4: Routing and provider management. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Import/export without logging secrets; conflict detection, rotation, rollback; explicit admin operations protected from ordinary agent access; streaming and errors verified with local and external adapters.

## Acceptance criteria

- [x] No secret appears in logs, exports or errors (tested).

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-700
