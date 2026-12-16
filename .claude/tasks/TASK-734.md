---
id: TASK-734
title: 'Polish: accessibility, performance, light theme, extension parity, docs'
role: frontend
planId: PLAN-091
phase: 6
status: todo
dependencies: [TASK-733]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

ARIA live pulse, keyboard and focus order, AA contrast in both themes, many-missions performance check, VS Code status bar shows running/queued/needs-you, docs/ui-inventory.md, user guide screenshots, changelog. Acceptance: axe has no serious findings; the ten-second test of PLAN-091 passes with a person who has not seen the app.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
