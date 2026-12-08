---
id: TASK-711
title: 'Observability: readiness, backlog, errors, routing, cost and correlation IDs'
role: sre
planId: PLAN-086
phase: 6
status: done
dependencies: [TASK-691]
issue: 242
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Per-service readiness, task backlog, errors, ingestion state, routing, token/cost accounting and correlation IDs; no secrets or private prompt contents in logs by default.

## Acceptance criteria

- [x] Exposed on REST/MCP/CLI; log-redaction test.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-691
