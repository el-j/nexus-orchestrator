---
id: TASK-733
title: 'Recompose Mission Control: pulse header, lanes, new-task drawer'
role: frontend
planId: PLAN-091
phase: 5
status: done
dependencies: [TASK-732]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

Replace Active Work and the bottom panels with the pulse header, the live board, agents working, next up, needs you, recently finished and the providers/usage rail; move the submit form into a drawer (button and the n key); keep the project filter and the other-projects count; keep History's full list reachable. MissionControlView stays <= 400 lines (split into components). Update specs and e2e.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
