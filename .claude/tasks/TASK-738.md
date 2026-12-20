---
id: TASK-738
title: 'Docs, .mcp.json and the final measurement'
role: docs
planId: PLAN-092
phase: 4
status: todo
dependencies: [TASK-737]
createdAt: 2026-12-20T00:00:00Z
---

## Context

Part of PLAN-092 (a lean MCP surface). Read the plan's Design and Decisions first.

## Scope

docs/mcp-token-budget.md with the before and after table, docs/mcp-integration.md on profiles, CLAUDE.md note, .mcp.json on the lean profile, changelog.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
