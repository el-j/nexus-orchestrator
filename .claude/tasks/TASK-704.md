---
id: TASK-704
title: 'UI capability inventory and classification'
role: architecture
planId: PLAN-086
phase: 5
status: todo
dependencies: [TASK-703]
issue: 235
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 5: Operator UI and headless packaging. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Classify each function of `/app/`, `/ui`, Wails and the extension as agency workflow (VA), operator diagnostic (small Nexus UI) or CLI/MCP/API only; validate against real users.

## Acceptance criteria

- [ ] Complete table in `docs/`; every removed flow has a documented replacement.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-703
