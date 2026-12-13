---
id: TASK-719
title: 'Run scripts/install.sh clean-room on macOS and Windows'
role: tooling
planId: PLAN-087
phase: 1
status: todo
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-087, the gaps that docs/audit-2026-12-13.md lists as still open against the definition of done.

## Scope

- Linux was run in a VM and found the --version hang. Run the documented install on macOS (fresh HOME) and add a Windows check to the Windows smoke job.

## Acceptance criteria

- [ ] The installer completes and every installed binary answers --version on macOS and Windows.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
