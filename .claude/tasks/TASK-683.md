---
id: TASK-683
title: 'Weeding: remove dead code, unused parameters and style findings (Go)'
role: coder
planId: PLAN-086
phase: 0
status: done
issue: 214
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Delete the unused `parseModels` (sys_scanner), `runInThrowawayWorktree` (advisor) and `defaultAddr` (nexus-router) after confirming no caller.
- Fix the 84 revive findings (unused parameters and receivers: rename to `_` or drop) and the 17 gocritic findings (`http.NoBody`, `0o` octals, declaration order).
- Baseline: weed profile of 2026-12-06 (dupl 70, unused, unparam, revive unused-\*, gocritic).

## Acceptance criteria

- [x] The weed profile reports 0 unused, 0 unparam, 0 revive and 0 gocritic findings.
- [x] No behaviour change; Go coverage stays 100%.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
