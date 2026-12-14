---
id: TASK-728
title: 'Replace ESLint with oxlint in every Node package'
role: tooling
planId: PLAN-090
phase: 1
status: todo
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-090. ESLint (flat config, typescript-eslint, eslint-plugin-vue) is slow and is configured four times (frontend, docs, vscode-extension, github-action). `make nice` does not even run it; only CI does.

## Scope

- Each package gets a `.oxlintrc.json` with the rules that the ESLint configs enforced: no `any`, no unused vars (leading underscore allowed), recommended correctness, the Vue plugin where there are `.vue` files, node/browser/jest/mocha environments where they were set, and the same ignore lists.
- `npm run lint` runs `oxlint` in each package; `eslint`, `@eslint/js`, `typescript-eslint`, `eslint-plugin-vue`, `globals` (when unused) and every `eslint.config.*` are removed, lockfiles updated.
- `make nice-frontend` runs the lint of the frontend and the docs site. CI steps keep their names. The stale ESLint comment in `.github/workflows/action-ci.yml` goes.
- Prove the rules still bite: a throw-away file with an explicit `any`, an unused variable and a Vue mistake is reported by each package's lint; the real sources report 0 errors.
- Docs, `CLAUDE.md` and the agent docs that name ESLint say oxlint. CHANGELOG.

## Acceptance criteria

- [ ] `git grep -i eslint` finds only the changelog, the historical audit docs and this plan.
- [ ] `npm run lint` passes in all four packages and fails on a seeded `any` and an unused variable.
- [ ] `make nice` and the CI lint steps are green.

## Rules

- Write the failing check first (the seeded mistakes); one small change per commit.
- Never lower a gate: any rule that oxlint cannot enforce is named in the changelog.
