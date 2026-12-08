---
id: TASK-687
title: 'Weeding: finish the complexity list from the 2026-12-06 audit'
role: coder
planId: PLAN-086
phase: 0
status: done
dependencies: [TASK-684]
issue: 218
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Work down the strict gocognit/gocyclo/funlen list: TailorContent 44, InitProject 37, GetContext 31, UpdateRuntimeConfig 31, runSessionCleanup 31, newRunnerVerifyCmd 30 and the rest of section 2.
- One small, testable unit per extracted concern.

## Acceptance criteria

- [ ] No function above gocognit 25 and gocyclo 15 outside generated code.
- [ ] Coverage 100%.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-684

## Progress

Done (PR #250): no Go function over cognitive complexity 25.
Left: 11 functions at cyclomatic complexity 16 to 19 (target 15): waitForCompletion, handleCreateTask,
both ChatStream adapters, classifyAgyFailure, BuildProviderFromConfig, jsonAgent, agentRun.execute,
FuseRRF, UpdateTask, CheckTestFirst.

Done (weeding pass 2): complete. See CHANGELOG [Unreleased].
