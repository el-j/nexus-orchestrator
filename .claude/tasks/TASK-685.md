---
id: TASK-685
title: 'Weeding: remove duplicated TypeScript and Vue code'
role: frontend
planId: PLAN-086
phase: 0
status: done
issue: 216
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- One source for the domain types now copied between `frontend/src/types/domain.ts` and `vscode-extension/src/nexusTypes.ts`.
- Share or generate the near-identical docs guide views (GettingStarted, McpIntegration, Architecture) and the `ui/` components copied between frontend and docs.
- Keep the existing bundle budgets (frontend 110, docs 135 KiB gz).

## Acceptance criteria

- [x] A 10-line duplicate scan over frontend, docs, vscode-extension and github-action sources finds no cross-package copies.
- [x] All TypeScript suites at 100% coverage; budgets met.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
