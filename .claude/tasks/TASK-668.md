---
id: TASK-668
title: 'Replayable task events with ids and Last-Event-ID'
role: backend
planId: null
status: done
dependencies: []
createdAt: 2026-12-04T15:05:49Z
---

## Context

`/api/events` is a lossy live feed: slow subscribers drop events and reconnects have no replay, so Virtual Agency can miss a terminal status. This task adds a bounded, durable-enough replay for task status events. SSE chunk events stay lossy live progress; the final output comes from TASK-666.

Related: `../virtualAgencyProject/docs/integrations/nexus-v0.14.0-compatibility.md`; TASK-666 (durable task output, open PR).

## Files to Read

- `internal/adapters/inbound/httpapi/hub.go`, `server.go`, `routes.go`
- `internal/core/services/stream.go`, `internal/core/ports/ports.go` (`TaskEvent`, `TaskEventSource`)
- `internal/adapters/inbound/mcp/tools_wait.go`
- `docs/streaming.md`, `docs/api-reference.md`

## Implementation Steps

1. Give every task status event a monotonically increasing `id` (SSE `id:` field and JSON field). Chunk and restart events carry no replayable id.
2. Persist status events (task ID, status, timestamp) in a bounded table or ring (default 10,000 events or 24h, configurable) via an idempotent migration; assign ids in the same transaction as the status change so ordering matches state.
3. Support `Last-Event-ID` and `?since=<id>` on `/api/events`: replay missed status events in order, then continue live. If the id is older than retention, send an explicit `replay-gap` event and let the client reconcile via `GET /api/tasks/{id}`; never pretend the replay is complete.
4. Add `GET /api/events/latest` returning the newest id so a client can start from a known cursor.
5. Keep existing clients working: without cursor the stream behaves as today. Apply existing auth and origin guards to replay.
6. Document semantics (at-least-once, ordered, dedupe by id, gap handling) in `docs/streaming.md`; update the surface matrix and changelog.
7. Test: reconnect with cursor, slow subscriber, retention gap, restart, ordering against status changes, auth.

## Acceptance Criteria

- [ ] `go vet ./...` exits 0 with the project's required FTS5 build environment.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go build ./cmd/nexus-cli/... ./cmd/nexus-daemon/...` exits 0.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./...` exits 0, or focused task tests and any broader failures are reported explicitly.
- [ ] A client that disconnects during a terminal transition receives that status after reconnecting with `Last-Event-ID`.
- [ ] A cursor older than retention produces an explicit `replay-gap` event, not silent loss.
- [ ] Streams without a cursor are unchanged; chunk events remain unreplayed and documented as such.

## Anti-patterns to Avoid

- NEVER import adapters from core services (hexagonal dependency rule).
- NEVER use goroutines inside `internal/core/services/` — goroutine lifecycle belongs in inbound adapters.
- NEVER break existing clients: every change is additive and opt-in.
- NEVER skip `fmt.Errorf("package: operation: %w", err)` error wrapping.
