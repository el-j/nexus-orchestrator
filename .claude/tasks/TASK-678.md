---
id: TASK-678
title: 'Go coverage to 100 percent: outbound adapters, bootstrap and cmd'
role: tester
planId: PLAN-085
status: done
dependencies: [TASK-674]
createdAt: 2026-12-06T00:00:00Z
---

## Context

Uncovered error branches in internal/adapters/outbound, internal/bootstrap and cmd/nexus-model.

## Implementation Steps

1. Cover fs_writer (explorer, writer), fs_workspace, repo_sqlite (idempotency, task_output, task_status_events, task_metadata_update, repo), sys_scanner, lmstudioapi, bootstrap runtime and cmd/nexus-model.

## Acceptance Criteria

- [ ] scripts/go-coverage.sh with MIN_COVERAGE=100 exits 0.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
