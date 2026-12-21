# nexus-orchestrator

Go daemon (plus Wails desktop app, Vue frontend, VS Code extension and GitHub Action) that queues
coding tasks, routes them to LLM providers, verifies the result and keeps per-project knowledge and
history. This repository is developed with itself: use the orchestrator for the workflow below.

## Use nexus first

The daemon must be running (`make dogfood` starts it and loads this file; `make status` checks it).
Project MCP server `nexus` is declared in `.mcp.json` (http://localhost:63988/mcp). It lists a lean core of tools to save context; reach any other tool with `search_tools` and `call_tool`, or add `?tools=all` to the URL (`docs/mcp-token-budget.md`).

1. Call `get_onboarding_context` for this project path before reading code, then
   `get_focused_context` / `search_knowledge` for the area you touch instead of scanning the tree.
2. Plans live in `.claude/plans/PLAN-NNN.md`, tasks in `.claude/tasks/TASK-NNN.md`, counters in
   `.claude/orchestrator.json`. Write the plan and its tasks before code; one task = one small change.
3. **Code is written by the orchestrator, not by hand.** Every code change (Go, TypeScript, Vue,
   scripts, workflows) is a task file that the daemon runs; you plan, submit, review and merge.
   The fastest way is the CLI, which reads the task file itself:
   `nexus-submit --task-file .claude/tasks/TASK-NNN.md --agentic --max-agent-turns 40 --turns 3 --provider vscode-copilot-claude-sonnet-5.5 --model claude-sonnet-5.5 --verify '<command>' --wait`
   (add `--role coder|tester|linter`, `--target <file>`, `--context a.go,b.go`; the daemon is on
   `127.0.0.1:63987`). A whole plan: `/execute-via-nexus`. With MCP only: `submit_task`, or
   `create_draft` then `promote_task`. Always set a verification command.
   Always pin a hosted model with `--provider` and `--model`. Unpinned, the daemon can pick LM
   Studio's local model, which is too slow and too weak for this work. Use
   `vscode-copilot-claude-opus-5.5` for design-heavy tasks; `nexus-cli routing --project <path>
--role coder` lists the providers.
   Watch a run in the dashboard (`http://127.0.0.1:63987/ui`), with `nexus-cli queue`, or read
   `providerName` and `logs` of `GET /api/tasks/<id>`; `get_task` and `wait_for_task` do the same
   over MCP. Do not edit source files yourself; when a
   result is wrong, `update_task` the task and resubmit. Editing by hand is allowed only for what
   the orchestrator cannot do (the plan and task files themselves, `CLAUDE.md`, merging, releases)
   or when the daemon is down and the user has said so.
4. The rules for this project are in `.nexus/policy.json` (see `docs/rulebased-workflow.md`); the
   onboarding states them. The orchestrator enforces them on its own runs and records each finished
   task, so do not re-derive them. Record other lessons with `ingest_knowledge` (kind `learning`).

## File map (what is where)

- `internal/core/domain`, `internal/core/ports`, `internal/core/services` — pure core, no framework imports.
- `internal/adapters/inbound/{httpapi,mcp,cli}` and `internal/adapters/outbound/*` — adapters.
- `internal/bootstrap` — wiring shared by the daemon and the desktop app; `cmd/*` — binaries.
- `internal/e2e` — black-box tests against the real daemon binaries (`-tags e2e`).
- `internal/docscheck/surface_matrix_test.go` — every capability must exist on REST, MCP, CLI, desktop, frontend, extension.
- `frontend`, `docs` (Vue sites), `vscode-extension`, `github-action` — each with its own tests and 100% coverage gate.
- `docs/using-nexus.md` how to run it; `docs/architecture.md`, `docs/api-reference.md` reference.

## Rules (enforced where noted)

- Write the failing test first, then the code. Black-box behaviour goes in `internal/e2e` or `frontend/e2e`.
- Small files: at most 400 lines, tests 600 (`scripts/check-file-size.sh`, CI). Split instead of growing. No run of 10 lines is repeated in the TypeScript and Vue sources (`scripts/check-ts-duplicates.mjs`); no Go function is above cyclomatic complexity 15.
- Document everything exported: Go doc comments (revive `exported`), TSDoc and a description comment on every Vue component (`npm run check:docs`).
- Do not widen an interface without updating the surface matrix, the API reference and the changelog.
- Mutation testing is local only (`make mutation`); never add it to a workflow.

## Commands

- `make` lists targets; `make test`, `make nice` (format, vet, lint, type-check), `make build`.
- Go needs `CGO_CFLAGS=-DSQLITE_ENABLE_FTS5` (the Makefile sets it); Node >= 22 (`.nvmrc`).
- Coverage: `scripts/go-coverage.sh` (merged Go coverage, CI gate in `.github/workflows/ci.yml`).
