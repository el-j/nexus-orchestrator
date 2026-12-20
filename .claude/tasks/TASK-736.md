---
id: TASK-736
title: 'Core and all tool profiles, search_tools and call_tool'
role: backend
planId: PLAN-092
phase: 2
status: done
dependencies: [TASK-735]
createdAt: 2026-12-20T00:00:00Z
---

## Context

Part of PLAN-092 (a lean MCP surface). Read the plan's Design and Decisions first.

## Scope

Profile per connection (?tools=all, NEXUS_MCP_TOOLS), core default of about 13 tools. search_tools ranks tools by keyword and returns definitions. call_tool runs any tool by name. tools/call by real name keeps working. Surface matrix, API reference, MCP docs, contract, changelog; e2e through the real daemon; 100% coverage; a test that core stays within the budget.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
