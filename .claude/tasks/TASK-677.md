---
id: TASK-677
title: 'Go coverage to 100 percent: inbound adapters'
role: tester
planId: PLAN-085
status: todo
dependencies: [TASK-674]
createdAt: 2026-12-06T00:00:00Z
---

## Context

Uncovered error branches in internal/adapters/inbound (httpapi, mcp, gateway).

## Implementation Steps

1. Cover events_stream, workspaces, handlers_tasks, handlers_task_output, handlers_task_idempotency, handlers_policy, brain_handlers, hub, mcp tools_tasks, tools_task_output, mcp workspaces, gateway.
2. Delete branches that cannot occur instead of faking a failure.

## Acceptance Criteria

- [ ] Every file in internal/adapters/inbound has no uncovered statement.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
