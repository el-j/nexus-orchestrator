---
id: TASK-718
title: 'Fix the flaky TestOrchestrator_CancelTask_RemovesFromQueue'
role: backend
planId: PLAN-087
phase: 1
status: todo
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-087, the gaps that docs/audit-2026-12-13.md lists as still open against the definition of done.

## Scope

- The test fails under load (a worker race); it passes alone. Find the race, write a failing test that reproduces it, fix it.

## Acceptance criteria

- [ ] The test passes 50 of 50 runs under load with -race.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
