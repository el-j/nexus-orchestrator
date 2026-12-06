---
id: TASK-692
title: 'Compatibility policy and consumer-driven contract fixtures'
role: tester
planId: PLAN-086
phase: 1
status: todo
dependencies: [TASK-691]
issue: 223
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 1: Service contract. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Publish a release/SHA-based compatibility policy: what may change in a patch, minor and major release.
- Add consumer-driven contract fixtures (VA plus one independent CLI/MCP consumer) that run against the real daemon of the same immutable release.

## Acceptance criteria

- [ ] Contract tests pass against a built daemon binary in CI.
- [ ] Policy linked from `docs/releasing.md`.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-691
