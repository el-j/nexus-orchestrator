---
id: TASK-730
title: 'Mission snapshots: GET /api/missions, SSE mission.progress, MCP get_missions, nexus-cli missions'
role: backend
planId: PLAN-091
phase: 2
status: todo
dependencies: [TASK-729]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

Derive per running task: phase, turn/maxTurns, verification state and attempt, route (provider, model, reason), lastActivityAt, latest step, a bounded in-memory tail (20 lines) dropped when the task ends. REST, SSE event, MCP tool, CLI command, contract, surface matrix (Wails, frontend, extension), API reference, changelog. Tests first; e2e through the real daemon with a fake model; 100% coverage.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
