---
id: TASK-695
title: 'Explicit execution policy: roots, command scope, budgets'
role: security
planId: PLAN-086
phase: 2
status: todo
dependencies: [TASK-693]
issue: 226
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 2: Reliable task execution. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Make allowed workspace roots, command scope, isolation and turn/time/resource budgets explicit, documented and enforced; treat task text, files and retrieved knowledge as untrusted.
- Preserve runner and agentic behaviour; add negative tests.

## Acceptance criteria

- [ ] Policy documented in `docs/` and enforced by tests that try to escape it.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-693
