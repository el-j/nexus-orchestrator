---
id: TASK-682
title: 'Verify the full CI matrix before pushing'
role: tester
planId: PLAN-085
status: done
dependencies: [TASK-676, TASK-677, TASK-678, TASK-679]
createdAt: 2026-12-06T00:00:00Z
---

## Context

The last red run skipped e2e and the desktop smoke job. They must run green before develop is pushed.

## Implementation Steps

1. Run go test -race, go test -tags e2e ./internal/e2e/, the frontend, docs and extension suites and make nice.

## Acceptance Criteria

- [ ] Every job of CI and Publish passes on the branch.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
