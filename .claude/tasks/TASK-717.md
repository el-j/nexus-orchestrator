---
id: TASK-717
title: 'Drive the macOS desktop app in CI or document why not'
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

- The macOS app is built and launched but its window is never inspected. Add a check on macos-latest or document the limit in docs/audit-2026-12-13.md.

## Acceptance criteria

- [ ] A macOS job opens the window and checks it, or the limit is written down with the reason.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
