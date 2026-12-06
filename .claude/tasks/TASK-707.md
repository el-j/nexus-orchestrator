---
id: TASK-707
title: 'Decision D3: authentication model between VA and Nexus'
role: owner
planId: PLAN-086
phase: 6
status: todo
dependencies: [TASK-689]
issue: 238
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Decide service credentials versus end-user authorisation, and what a shared bearer token may and may not claim.

## Acceptance criteria

- [ ] Written decision. Blocks 708 and 709.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-689
