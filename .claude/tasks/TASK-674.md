---
id: TASK-674
title: 'Fix Go lint findings blocking Publish'
role: backend
planId: PLAN-085
status: done
dependencies: []
createdAt: 2026-12-06T00:00:00Z
---

## Context

Publish failed in golangci-lint with 27 findings (errcheck, errorlint, funlen, gocyclo, gocritic, noctx, unparam, staticcheck, bodyclose).

## Implementation Steps

1. Wrap deferred Close calls, wrap errors with %w, use errors.Is, ListenConfig.
2. Split handleEvents, workspaceMiddleware, validateWorkspaceArguments, SearchFiles, scanConfinedProject, bootstrap.Start and toolHowto without changing behaviour.
3. Make nexus-model main a one-line os.Exit(runMain()) and test execute/runMain.

## Acceptance Criteria

- [x] `golangci-lint run ./...` reports 0 issues.
- [x] `go test ./...` exits 0.

## Anti-patterns to Avoid

- NEVER lower a quality gate to make it pass; fix the code or ask the owner.
- NEVER skip a test to reach a coverage number.
- NEVER add a file over 500 lines (tests 800).
