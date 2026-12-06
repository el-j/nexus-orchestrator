---
id: TASK-679
title: 'Shrink the frontend and docs bundles under their budgets'
role: frontend
planId: PLAN-085
status: todo
dependencies: []
createdAt: 2026-12-06T00:00:00Z
---

## Context

Frontend JS is 110.3 KiB gz against a 110 KiB budget and the docs site 137.3 KiB against 135 KiB. Both CI jobs fail.

## Implementation Steps

1. Reproduce with the committed lockfile.
2. Diff what grew since e059baf, then reduce it (lazy routes, dropped dependency, dead code).
3. Do not raise a budget without the owner agreeing.

## Acceptance Criteria

- [ ] npm run test:coverage passes in frontend and docs.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
