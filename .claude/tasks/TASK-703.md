---
id: TASK-703
title: 'Decision D2: UI sunset policy'
role: owner
planId: PLAN-086
phase: 5
status: done
dependencies: [TASK-689]
issue: 234
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 5: Operator UI and headless packaging. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Decide whether the desktop app and the full `/app/` UI stay, are replaced or are deprecated, with the deprecation window and bookmark migration.

## Acceptance criteria

- [x] Written decision. Nothing is removed before this and 704 to 706 are done.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-689
