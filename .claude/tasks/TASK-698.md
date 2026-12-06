---
id: TASK-698
title: 'Artifact and context handoff contract'
role: architecture
planId: PLAN-086
phase: 3
status: todo
dependencies: [TASK-696]
issue: 229
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 3: Brain and artifact boundaries. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Exact, durable handoff with VA: identifiers, ordered manifests, checksums, bounds, permissions and failure signalling; shared workspace or a dedicated artifact store.

## Acceptance criteria

- [ ] Required source artifacts are delivered exactly; truncation and failures are visible; contract test added.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-696
