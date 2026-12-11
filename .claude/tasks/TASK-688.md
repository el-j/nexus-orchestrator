---
id: TASK-688
title: 'Weeding: make it stick with CI gates'
role: tooling
planId: PLAN-086
phase: 0
status: done
dependencies: [TASK-683, TASK-684, TASK-685, TASK-686, TASK-687]
issue: 219
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 0: Weeding. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Add dupl, unused, unparam and revive unused-\* to `.golangci.yml`; add a TypeScript duplicate check and a 400-line source cap to `scripts/check-file-size.sh`; wire both into CI.
- Gates are set at the level that passes after tasks 683 to 687; never lowered afterwards.

## Acceptance criteria

- [ ] CI fails on a new duplicate block, unused code or an oversized file.
- [ ] `docs/audit-2026-12-06.md` follow-ups are all closed or listed as accepted.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-683, TASK-684, TASK-685, TASK-686, TASK-687

## Progress

Done (PRs #248, #250): dupl, revive unused-\*, gocritic httpNoBody/octalLiteral and gocognit 25 are on in
golangci-lint; gocyclo ratchet is 19.
Left: TypeScript duplicate check, and the 400/600 file-size cap (needs the frontend splits in TASK-686).

Done (weeding pass 2): complete. See CHANGELOG [Unreleased].
