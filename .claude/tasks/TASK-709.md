---
id: TASK-709
title: 'Scoped access and the multi-tenant claim gate'
role: security
planId: PLAN-086
phase: 6
status: done
dependencies: [TASK-707, TASK-699]
issue: 240
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Gate any multi-tenant claim on demonstrated scoped access and workspace isolation; otherwise document the explicit non-claim.

## Acceptance criteria

- [x] Either passing isolation tests or an explicit non-claim in the docs.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-707, TASK-699
