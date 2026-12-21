---
id: TASK-716
title: 'Verify the desktop window check on a GitHub runner'
role: tooling
planId: PLAN-087
phase: 1
status: done
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-087, the gaps that docs/audit-2026-12-13.md lists as still open against the definition of done.

## Scope

- PR #296 makes the app path absolute. Watch the first CI run of desktop-smoke on develop and fix what shows.

## Acceptance criteria

- [ ] The Open the window step passes on a runner and the screenshot artifact shows the frontend; desktop-smoke-windows stays green.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
