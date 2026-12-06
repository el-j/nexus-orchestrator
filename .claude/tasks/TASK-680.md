---
id: TASK-680
title: 'Quality audit report and correctness findings'
role: architecture
planId: PLAN-085
status: done
dependencies: []
createdAt: 2026-12-06T00:00:00Z
---

## Context

Audit the whole project for dead code, unsafe patterns, complexity and drift, and fix the correctness findings.

## Implementation Steps

1. Run deadcode (production entry points), staticcheck, govulncheck, strict golangci-lint (gocognit, nilerr, contextcheck, gosec, exhaustive, goconst, nestif).
2. Triage: correctness (nilerr, contextcheck, gosec, wastedassign) first, then complexity.
3. Write docs/audit-2026-12-06.md in the style of docs/audit-2026-10-31.md.
4. Audit frontend, docs, vscode-extension and github-action for unused exports and dependencies.

## Acceptance Criteria

- [ ] The report lists each finding as fixed, accepted with a reason, or follow-up.
- [ ] Every correctness finding is fixed or justified.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
