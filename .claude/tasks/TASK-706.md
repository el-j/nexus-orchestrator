---
id: TASK-706
title: 'Headless image and explicit surface-matrix exemptions'
role: tooling
planId: PLAN-086
phase: 5
status: done
dependencies: [TASK-704]
issue: 237
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 5: Operator UI and headless packaging. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- A headless image offering HTTP, MCP and CLI without the large frontend; update the Docker embedding stage, Wails packaging and root redirects.
- Replace unconditional desktop/frontend parity in `surface_matrix_test.go` with explicit exemptions.

## Acceptance criteria

- [x] The headless image starts and passes the contract tests; the matrix test lists each exemption with a reason.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-704
