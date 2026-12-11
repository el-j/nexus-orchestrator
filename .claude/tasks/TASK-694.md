---
id: TASK-694
title: 'Real-daemon failure-injection tests'
role: tester
planId: PLAN-086
phase: 2
status: done
dependencies: [TASK-693]
issue: 225
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 2: Reliable task execution. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Cover response loss, process restart, retries, draft promotion replay, event disconnect and cancellation without duplicate writes or false completion.
- Runs in `internal/e2e` against the real binaries.

## Acceptance criteria

- [x] The scenarios pass in CI; each guarantee from 693 has a failing-then-passing test.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-693
