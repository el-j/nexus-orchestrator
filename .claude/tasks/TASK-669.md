---
id: TASK-669
title: 'Allowed workspace roots and stable workspace identity'
role: backend
planId: null
status: done
dependencies: []
createdAt: 2026-12-04T15:05:49Z
---

## Context

Virtual Agency and Nexus may run in different containers or hosts, so a `projectPath` valid for one can be meaningless or unsafe for the other, and a daemon-wide token does not confine a caller to a workspace. This task adds daemon-side workspace roots so submitted paths are validated, and exposes the mapping so clients can verify it before submitting work. It does not add per-project users or tenant isolation.

Related: `../virtualAgencyProject/docs/integrations/nexus-v0.14.0-compatibility.md`; TASK-666 (durable task output, open PR).

## Files to Read

- `internal/adapters/inbound/httpapi/handlers_tasks.go`, `handlers_projects.go` (if present), `server.go`
- `internal/adapters/outbound/` file writer implementation and `ports.FileWriter`
- `internal/core/services/orchestrator_config.go`
- `internal/adapters/inbound/mcp/tools_tasks.go`, `init_project` tool
- `docs/api-reference.md`, `docs/getting-started.md`

## Implementation Steps

1. Add optional configuration `NEXUS_WORKSPACE_ROOTS` (path list). When unset, behavior is unchanged; when set, task submission, draft, init_project and context-file paths must resolve (after symlink evaluation) inside a root, else 403 with a clear error.
2. Add `GET /api/workspaces` (and MCP read tool) returning configured roots, whether each exists and is writable, and an opaque stable `workspaceId` per root.
3. Accept an optional `workspaceId` + relative `projectPath` on submit as an alternative to an absolute path, resolved by the daemon, so clients need no knowledge of the daemon's mount layout.
4. Add `POST /api/workspaces/probe` (write and read back a nonce file in a root, then delete it) so a client can verify a shared mount actually matches before any work is submitted.
5. Enforce confinement in the file writer for targetFile and context files as well (`..`, absolute targets, symlink escapes), with tests.
6. Document container deployment (shared volume vs workspaceId), update the surface matrix and changelog.
7. Test: path traversal, symlink escape, unset roots compatibility, probe success/failure, workspaceId resolution.

## Acceptance Criteria

- [ ] `go vet ./...` exits 0 with the project's required FTS5 build environment.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go build ./cmd/nexus-cli/... ./cmd/nexus-daemon/...` exits 0.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./...` exits 0, or focused task tests and any broader failures are reported explicitly.
- [ ] With roots configured, paths outside them are rejected on every surface that takes a path.
- [ ] `workspaceId` submissions resolve to the same directory as the equivalent absolute path.
- [ ] The probe detects a mismatched or read-only mount.
- [ ] With roots unset, all existing tests pass unchanged.

## Anti-patterns to Avoid

- NEVER import adapters from core services (hexagonal dependency rule).
- NEVER use goroutines inside `internal/core/services/` — goroutine lifecycle belongs in inbound adapters.
- NEVER break existing clients: every change is additive and opt-in.
- NEVER skip `fmt.Errorf("package: operation: %w", err)` error wrapping.
