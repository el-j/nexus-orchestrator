---
id: TASK-735
title: 'Measure the MCP tool definitions and set a budget'
role: backend
planId: PLAN-092
phase: 1
status: done
dependencies: []
createdAt: 2026-12-20T00:00:00Z
---

## Context

Part of PLAN-092 (a lean MCP surface). Read the plan's Design and Decisions first.

## Scope

`nexus-cli mcp-size` and scripts/mcp-token-report.sh: bytes and estimated tokens (chars/4) of tools/list per tool and per profile. A Go test that records the baseline in docs/mcp-token-budget.md and fails when the all list grows past a ceiling. First numbers go into the doc (before).

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
