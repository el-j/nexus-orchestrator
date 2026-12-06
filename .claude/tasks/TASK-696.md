---
id: TASK-696
title: 'Project and namespace identity independent of paths'
role: backend
planId: PLAN-086
phase: 3
status: todo
dependencies: [TASK-692]
issue: 227
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 3: Brain and artifact boundaries. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Stable project identity and lifecycle that does not depend on a machine-specific path; authorised path mapping and what a remote client may read or write (builds on workspace IDs from 0.15).

## Acceptance criteria

- [ ] Two clients with different mount paths address the same project; unauthorised paths are refused.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-692
