---
id: TASK-731
title: 'Frontend data layer: useMissions with SSE merge, elapsed ticker and stall detection'
role: frontend
planId: PLAN-091
phase: 3
status: todo
dependencies: [TASK-730]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

useMissions(project) returns running missions merged from /api/missions and mission.progress, a per-second elapsed ticker that does not re-render the page, stall detection (default 3 min), and the lanes' data (next up with block reasons, needs you, recently finished) computed from /api/tasks/all and /api/providers. Types, TSDoc, specs, 100% coverage.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
