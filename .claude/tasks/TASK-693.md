---
id: TASK-693
title: 'Task lifecycle and retry-safety specification'
role: architecture
planId: PLAN-086
phase: 2
status: done
dependencies: [TASK-692]
issue: 224
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 2: Reliable task execution. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Specify creation, draft/promotion, status, cancellation, timeouts and terminal states; mark which operations run verification or mutate files and when a retry is safe.
- Specify event IDs, ordering and delivery guarantees (builds on replayable events and idempotency keys shipped in 0.15).

## Acceptance criteria

- [x] `docs/` page plus tests that assert each stated guarantee.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-692
