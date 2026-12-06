---
id: TASK-691
title: 'Capability and version discovery'
role: backend
planId: PLAN-086
phase: 1
status: todo
dependencies: [TASK-690]
issue: 222
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 1: Service contract. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- One endpoint and MCP tool (and CLI, desktop, frontend, extension surfaces) reporting daemon version, build SHA, API version and supported capabilities (idempotency, event replay, workspaces, auth modes).
- Unsupported capabilities and incompatible client versions are reported explicitly.

## Acceptance criteria

- [ ] Surface matrix passes with the new capability on every surface.
- [ ] e2e test against the real daemon.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-690
