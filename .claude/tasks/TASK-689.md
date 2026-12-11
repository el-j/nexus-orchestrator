---
id: TASK-689
title: 'Decision D1: ownership and audience boundaries between Nexus and Virtual Agency'
role: owner
planId: PLAN-086
phase: 1
status: done
issue: 220
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 1: Service contract. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Decide what Nexus owns (execution control plane, routing, brain, verification) and what Virtual Agency owns (agency workflow, end-user authorisation).
- Record the decision in the transition document and the VA plan.

## Acceptance criteria

- [x] Written decision, linked from the epic. Blocks 690 to 692.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
