---
id: TASK-699
title: 'Isolation test: no context leaks between projects'
role: tester
planId: PLAN-086
phase: 3
status: todo
dependencies: [TASK-697, TASK-698]
issue: 230
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 3: Brain and artifact boundaries. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Two isolated projects with similar queries cannot see each other's context; cleanup and deletion verified.

## Acceptance criteria

- [ ] Leak test in CI; failing before any fix.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-697, TASK-698
