---
id: TASK-681
title: 'Reduce complexity and duplication found by the audit'
role: coder
planId: PLAN-085
status: todo
dependencies: [TASK-680]
createdAt: 2026-12-06T00:00:00Z
---

## Context

Split the functions the strict thresholds flag (gocognit, funlen, nestif, goconst, dupl) into small, standalone-testable units.

## Implementation Steps

1. Work from the audit list, one small change per commit.
2. Keep every file under 500 lines and every function testable alone.

## Acceptance Criteria

- [ ] No behaviour change; all tests and the coverage gate stay green.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
