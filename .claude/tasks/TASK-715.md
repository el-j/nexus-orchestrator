---
id: TASK-715
title: 'Measure mutation efficacy for the packages that gave no result'
role: tooling
planId: PLAN-087
phase: 1
status: todo
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-087, the gaps that docs/audit-2026-12-13.md lists as still open against the definition of done.

## Scope

- Find why gremlins reports 0.00% for llm_anthropic, llm_gemini, httperr, sse, llm_cli and usagebox (their tests live in other packages or need in-package tests), fix the cause without lowering a gate, and record real numbers in docs/mutation-testing.md.

## Acceptance criteria

- [ ] Every Go package with logic has a measured efficacy (or a stated reason) in docs/mutation-testing.md.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
