---
id: TASK-676
title: 'Go coverage to 100 percent: core services'
role: tester
planId: PLAN-085
status: todo
dependencies: [TASK-674]
createdAt: 2026-12-06T00:00:00Z
---

## Context

The merged Go coverage gate (MIN_COVERAGE=100) is at 95.7%. This task closes the gap in internal/core/services and internal/core/domain.

## Implementation Steps

1. Run scripts/go-coverage.sh and list uncovered blocks per file.
2. For each uncovered branch decide: test it with fault injection, or delete it if it cannot happen.
3. Cover brain_ingest, task_idempotency, task_output, policy_admin, policy, verification, brain_service, execution_engine, planfiles_walk.

## Acceptance Criteria

- [ ] Every file in internal/core has no uncovered statement.
- [ ] No test is skipped to reach the number.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
