---
id: TASK-684
title: 'Weeding: remove duplicated Go code in adapters (26 duplicate blocks)'
role: coder
planId: PLAN-086
phase: 0
status: todo
dependencies: [TASK-683]
issue: 215
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Extract shared helpers for the duplicated blocks: httpapi sessions/providers handlers, mcp tools_sessions/tools_providers/tools_tasks/brain_tools, cli brain commands, repo_sqlite scan helpers (ai_session, model_capability, provider_config), execution_engine.
- Each helper lives in a small file of its own and has a standalone test.

## Acceptance criteria

- [ ] `golangci-lint` with dupl threshold 70 reports 0 findings.
- [ ] Coverage 100%, no file over 500 lines.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-683
