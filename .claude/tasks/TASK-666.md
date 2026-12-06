---
id: TASK-666
title: 'Expose durable opt-in task output for external clients'
role: backend
planId: null
status: done
dependencies: []
createdAt: 2026-12-04T14:22:42Z
---

## Context

Virtual Agency needs the exact completed output of a Nexus task. Nexus v0.14.0 writes single-shot output to `targetFile`, while task `logs` describe execution; the VA workflow currently reads the task response rather than that file. VA can unblock locally using a safely shared workspace and an attempt-specific file, but a durable on-demand Nexus output contract is preferable for independent clients and deployments. The VA compatibility baseline is `../virtualAgencyProject/docs/integrations/nexus-v0.14.0-compatibility.md`.

This task adds the smallest opt-in contract for **single-shot** task output. It does not replace project workspace access for file-editing tasks, create a general artifact platform, implement task idempotency, or certify VA integration. Preserve all existing clients and default task behavior.

## Files to Read

- `internal/core/domain/task.go`, `internal/core/ports/ports.go`
- `internal/core/services/execution_engine.go`, `internal/core/services/verification.go`, `internal/core/services/agent_loop.go`
- `internal/adapters/outbound/repo_sqlite/schema.go`, `schema_columns.go`, task repository and migration code
- `internal/adapters/inbound/httpapi/routes.go`, `handlers_tasks.go`, `server.go`
- `internal/adapters/inbound/mcp/tools_tasks.go`, `tools_wait.go`, `compact_token_test.go`
- `internal/docscheck/surface_matrix_test.go`, `internal/e2e/`, `docs/api-reference.md`, `docs/streaming.md`
- The current VA workflow dispatch and `packages/core/src/services/pipeline/nexus-answer.ts` in the sibling repository; compare the pinned v0.14.0 source with the current Nexus checkout.

## Implementation Steps

1. Define an additive request option, default off, to capture a single-shot task's final output for retrieval. Define the response as the exact UTF-8 bytes that Nexus would write to `targetFile` after code-fence extraction and any successful verification/correction, not operational logs, an earlier model attempt or a retrieval summary. When no target file is requested, define and document the equivalent extraction. Do not make an additional model call.
2. Persist an immutable snapshot keyed by task ID, with byte length and SHA-256, independent of subsequent workspace edits, file deletion and daemon restart. Commit the snapshot and completed status atomically in the same database transaction. A capture/persistence error must not be reported as a successful captured result; specify crash/recovery and legacy-task behavior. Protect existing target-file writes, verification and non-opt-in behavior.
3. Add authenticated `GET /api/tasks/{id}/output` for an explicitly captured, completed result. Return versioned metadata and the exact content on demand. Define distinguishable errors for missing task, output not captured/unavailable, not-yet-terminal, failed/cancelled task, and storage failure. Never use logs or silently return an empty result as success. Do not accept client-supplied filesystem paths.
4. Enforce an explicit maximum of 1,048,576 UTF-8 bytes for opt-in capture. Oversize output must fail explicitly, never truncate and present it as complete. Document the limit and ensure the legacy path is unaffected. Test multibyte boundary behavior. Avoid storing secrets in logs; apply existing HTTP token and origin/host guards and document that daemon-wide credentials do not provide project-level authorization.
5. Keep status/list responses and ordinary MCP `get_task` / `wait_for_task` responses free of the captured content, so polling and agent context do not repeatedly carry full output. Add a separate explicit MCP retrieval operation if needed for agent consumers; it must default to metadata only, require an explicit bounded content request, report oversize without silent truncation, and preserve compact-mode behavior. Update the surface matrix to record intentional surface coverage/exemptions.
6. Document request/response shapes, lifecycle, errors, byte limit, retention/deletion, sensitivity, compatibility and the fact that SSE chunks are lossy live progress, not the durable output. Update `docs/api-reference.md`, related MCP/CLI documentation and changelog as appropriate. Do not change the default release pin in VA as part of this task.
7. Test a real daemon with a deterministic fake provider and isolated temporary workspace: submit an opt-in single-shot task, verify exact final corrected output and digest, retrieve after restart and after changing/deleting the workspace file, and cover failures, cancellation, unsupported/legacy output, permission failure and auth. Confirm normal task polling does not contain output and no extra model invocation is made.

## Acceptance Criteria

- [ ] `go vet ./...` exits 0 with the project's required FTS5 build environment.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go build ./cmd/nexus-cli/... ./cmd/nexus-daemon/...` exits 0.
- [ ] `CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./...` exits 0, or focused task tests and any broader failures are reported explicitly.
- [ ] An explicitly captured single-shot result is byte-for-byte identical to the final written output and digest, including after correction and daemon restart; incomplete/failed/cancelled/uncaptured tasks do not return success-shaped output.
- [ ] Normal REST task reads, lists, and ordinary MCP reads do not embed captured output; no new model call or implicit LLM summarization is needed to retrieve it.
- [ ] Outputs at 1,048,576 bytes succeed and larger outputs fail explicitly; UTF-8 boundary, storage errors, existing authentication and task-ID isolation are tested. Document the lack of project-level authorization rather than claiming it exists.
- [ ] Existing task submissions, target files, existing REST/MCP clients and non-opt-in behavior remain compatible.
- [ ] A real-daemon fake-provider E2E verifies output retrieval without a shared client filesystem; documentation explains the remaining VA workspace, authorization and idempotency prerequisites.

## Anti-patterns to Avoid

- Never treat operational logs or partial SSE chunks as the final result.
- Never infer required context from RAG search or silently truncate it.
- Never return large generated output on every poll or introduce an LLM call just to retrieve a result.
- Never import adapters from core services or expose arbitrary server-side paths.
- Never claim tenant isolation or exactly-once submission based on a daemon-wide token or output retrieval alone.
