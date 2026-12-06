---
id: TASK-700
title: 'Authoritative provider lifecycle and deterministic routing'
role: backend
planId: PLAN-086
phase: 4
status: todo
dependencies: [TASK-692]
issue: 231
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 4: Routing and provider management. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Provider configuration, discovery, explicit promotion, credentials, routing ladders, health/cooldown and usage are authoritative in Nexus mode.
- Publish semantics for role, provider/model overrides, cost/privacy constraints and capability mismatch.

## Acceptance criteria

- [ ] Overrides are deterministic and tested; documented.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-692
