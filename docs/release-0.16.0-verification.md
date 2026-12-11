---
layout: default
title: v0.16.0 verification record
nav_order: 27
---

# v0.16.0 verification record

What was run before `v0.16.0`: the first pass on 2026-12-07 on macOS arm64, repeated on `develop` after the weeding pass and the Wails 3 migration (2026-12-11). CI on `develop` (CI, E2E Tests, Publish) is green, including the Linux and Windows desktop builds.

| Check                                   | Command                                   | Result                                                                                 |
| --------------------------------------- | ----------------------------------------- | -------------------------------------------------------------------------------------- |
| Lint                                    | `golangci-lint run ./...`                 | 0 issues                                                                               |
| Go tests                                | `go test ./...`                           | pass                                                                                   |
| Race detector                           | `go test -race ./...`                     | pass                                                                                   |
| Go coverage                             | `MIN_COVERAGE=100 scripts/go-coverage.sh` | 100.0% merged                                                                          |
| End-to-end (real daemon binaries)       | `go test -tags e2e ./internal/e2e/`       | pass                                                                                   |
| Contract and consumer fixtures          | `make contract`, then the contract tests  | up to date, pass                                                                       |
| Docs checks (matrix, guarantees, drift) | `go test ./internal/docscheck/`           | pass                                                                                   |
| File size                               | `scripts/check-file-size.sh`              | within 400 and 600 lines                                                               |
| Frontend unit tests and coverage        | `npx vitest run --coverage` in `frontend` | 871 tests, 100%                                                                        |
| Docs site tests                         | `npx vitest run` in `docs`                | 153 tests                                                                              |
| VS Code extension tests                 | `npm test` in `vscode-extension`          | 492 tests                                                                              |
| GitHub Action tests                     | `npm test` in `github-action`             | 130 tests                                                                              |
| Bundle budgets                          | `scripts/check-bundle-budget.mjs`         | frontend 117.3 KiB of 120, docs 129.4 KiB of 135                                       |
| Playwright, mocked API                  | `npx playwright test --project=chromium`  | 23 pass                                                                                |
| Wails desktop smoke                     | `scripts/build-desktop.sh` (Wails 3.1.0)  | builds, starts, answers REST and MCP (macOS, Linux container); Linux and Windows in CI |

## Not run here

- **Playwright against a real daemon** (`NEXUS_REAL_DAEMON=1`). It starts its own daemon on ports 63987 and 63988, which were in use by a running development daemon, and that was left alone. The Playwright job in `e2e.yml` runs it on every pull request.
- **Mutation testing** is local only and not part of a release gate.
- **The published assets.** The Publish workflow attaches the builds after release-please tags the release; check them on the release page ([releasing](releasing.md)).

## Decisions taken for this release

- The frontend bundle budget in `ci.yml` went from 110 to 115 KiB gzipped, because the operator page added 2.7 KiB; decided by the owner on 2026-12-07.
- The frontend bundle budget went from 115 to 120 KiB gzipped on 2026-12-10, because the Wails 3 desktop runtime (narrowed to its `Call` module, see `frontend/vite/wailsCalls.js`) added 5.6 KiB (111.7 to 117.3 KiB); decided by the owner.

## Releasing

Follow [releasing](releasing.md): the stack of pull requests into `develop`, `develop` into `main` with a merge commit, then the release-please pull request. After the tag exists, Virtual Agency bumps `NEXUS_REF` to the tag and commit ([agency integration proof](va-integration-proof.md)). These steps are the owner's; nothing here publishes.
