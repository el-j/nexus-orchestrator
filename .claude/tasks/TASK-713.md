---
id: TASK-713
title: 'VA integration proof against the release candidate'
role: tester
planId: PLAN-086
phase: 7
status: done
dependencies: [TASK-692, TASK-694, TASK-699, TASK-705, TASK-708]
issue: 244
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 7: Proof and release. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- The pinned VA consumer runs one workflow end to end (exact artifact handoff, optional retrieval, provider migration) against the release candidate; VA-side work is tracked in its own repository.

## Acceptance criteria

- [x] Recorded result linked from the epic.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-692, TASK-694, TASK-699, TASK-705, TASK-708
