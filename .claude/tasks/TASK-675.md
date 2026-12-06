---
id: TASK-675
title: 'Correct the task system state'
role: tooling
planId: PLAN-085
status: done
dependencies: []
createdAt: 2026-12-06T00:00:00Z
---

## Context

orchestrator.json listed finished tasks as todo/in-progress, an active plan that was complete, and a stale plan counter (82 while PLAN-084 exists).

## Implementation Steps

1. Mark TASK-599, 600, 667-669 done with real merge times.
2. Set PLAN-074 completed, activePlanId null, orchestrator idle, nextPlanId 85, nextTaskId 674.

## Acceptance Criteria

- [x] No task is todo or in-progress unless it is open work.
- [x] Counters do not collide with existing plan or task files.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
