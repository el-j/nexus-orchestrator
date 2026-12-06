---
id: TASK-667
title: 'Idempotent task submit and promote by client key'
role: backend
planId: null
status: done
dependencies: []
createdAt: 2026-12-04T15:05:49Z
---

## Context

Virtual Agency must be able to recover from a lost response to `POST /api/tasks` or `POST /api/tasks/{id}/promote` without duplicating work. Nexus has no client-key contract, so an uncertain outcome cannot be resolved safely. This task adds an opt-in idempotency key. It does not change execution, output capture (TASK-666) or authorization.

Related: `../virtualAgencyProject/docs/integrations/nexus-v0.14.0-compatibility.md`; TASK-666 (durable task output, open PR).

## Files to Read

- `internal/core/domain/task.go`, `internal/core/ports/ports.go`
- `internal/adapters/inbound/httpapi/handlers_tasks.go`, `routes.go`
- `internal/adapters/inbound/mcp/tools_tasks.go` (`submit_task`, `promote_task`)
- `internal/adapters/outbound/repo_sqlite/schema.go`, `schema_columns.go`, `migrations.go`, `repo.go`
- `internal/docscheck/surface_matrix_test.go`, `docs/api-reference.md`

## Implementation Steps

1. Accept an optional `idempotencyKey` (REST header `Idempotency-Key` and MCP argument) on submit and promote. Validate length (<= 128) and charset; reject invalid keys with 400.
2. Persist the key with a SHA-256 of the canonical request and the resulting task ID, in a unique-indexed column or table added by an idempotent migration. Insert key and task in one transaction so concurrent duplicates yield exactly one task.
3. Same key and same request returns the original response (same task ID, 200/201 documented). Same key with a different request returns 409. Without a key, behavior is unchanged.
4. Add `GET /api/tasks/by-key/{key}` (and MCP equivalent) returning the task or 404, so a caller can resolve an unknown outcome. Define key retention (default 7 days, configurable) and cleanup; expired keys behave as unused and this is documented.
5. Make promote idempotent: repeating a promotion with the same key returns the original result, not an error or second promotion.
6. Update the surface matrix, `docs/api-reference.md`, MCP docs and changelog.
7. Test with a real SQLite repository: sequential and concurrent duplicate submits, conflicting payload, restart persistence, expiry, promote repeat, no-key compatibility.

## Acceptance Criteria

- [ ] `go vet ./...` exits 0 with the project's required FTS5 build environment.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go build ./cmd/nexus-cli/... ./cmd/nexus-daemon/...` exits 0.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./...` exits 0, or focused task tests and any broader failures are reported explicitly.
- [ ] Concurrent duplicate submissions with one key create exactly one task (race-tested).
- [ ] Same key with a different payload returns 409; invalid key returns 400.
- [ ] Lookup by key resolves an uncertain submit after daemon restart.
- [ ] Requests without a key behave exactly as before.

## Anti-patterns to Avoid

- NEVER import adapters from core services (hexagonal dependency rule).
- NEVER use goroutines inside `internal/core/services/` — goroutine lifecycle belongs in inbound adapters.
- NEVER break existing clients: every change is additive and opt-in.
- NEVER skip `fmt.Errorf("package: operation: %w", err)` error wrapping.
