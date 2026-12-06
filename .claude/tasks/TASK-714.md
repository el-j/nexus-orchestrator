---
id: TASK-714
title: 'Release v0.16.0'
role: tooling
planId: PLAN-086
phase: 7
status: todo
dependencies: [TASK-713, TASK-688, TASK-712]
issue: 245
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 7: Proof and release. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Changelog section, full verification matrix (lint, 100% coverage, race, e2e, budgets, Playwright, Wails smoke), the release flow in `docs/releasing.md`, and the `NEXUS_REF` bump in VA.

## Acceptance criteria

- [ ] `v0.16.0` published with all assets; epic closed.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-713, TASK-688, TASK-712
