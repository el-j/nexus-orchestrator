---
id: TASK-710
title: 'Backup, restore and migration of the SQLite stores'
role: backend
planId: PLAN-086
phase: 6
status: done
dependencies: [TASK-692]
issue: 241
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Specify and implement backups, restores and migration for the execution and brain stores with rollback; no destructive re-index or secret migration without one; do not share writable SQLite over network filesystems.

## Acceptance criteria

- [x] Backup then restore round-trip test; documented.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-692
