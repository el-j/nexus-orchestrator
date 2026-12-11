---
id: TASK-701
title: 'Daemon gateway versus standalone nexus-router: document and test the differences'
role: tester
planId: PLAN-086
phase: 4
status: done
dependencies: [TASK-700]
issue: 232
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 4: Routing and provider management. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- The standalone router initialises local discovery and gateway even when `NEXUS_ADDR` points at a daemon; document it and test whether config and usage are shared.

## Acceptance criteria

- [x] Behaviour documented; test pins it.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-700
