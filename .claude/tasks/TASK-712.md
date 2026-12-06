---
id: TASK-712
title: 'Rollout safety: keep old artifacts and safe rollback'
role: sre
planId: PLAN-086
phase: 6
status: todo
dependencies: [TASK-710]
issue: 243
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Keep previous release artifacts available; make rollback safe for already accepted tasks; document the procedure and test it.

## Acceptance criteria

- [ ] Rollback drill documented and exercised in a test.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-710
