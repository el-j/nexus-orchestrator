---
id: TASK-697
title: 'Knowledge provenance, refresh, retention, export and deletion'
role: backend
planId: PLAN-086
phase: 3
status: todo
dependencies: [TASK-696]
issue: 228
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 3: Brain and artifact boundaries. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Ingest provenance and source version, refresh and re-index, tenant/project access, retention, export and deletion; diagnostics for stale or failed ingestion and whether hybrid search is enabled.
- Keep FTS/BM25 explicit; test embeddings wiring separately.

## Acceptance criteria

- [ ] Each lifecycle operation exists on every surface and is tested; failures are visible.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-696
