---
id: TASK-729
title: 'Design prototype and review of the new Mission Control'
role: frontend
planId: PLAN-091
phase: 1
status: done
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

Static prototype with fixtures for every state (3 running, none, many, daemon down, stalled, waiting, failed), dark and light, desktop and narrow. Playwright screenshots under docs/screens. Review with the owner before TASK-730 starts. Acceptance: the owner signs off the wireframe, the card anatomy and the decisions in PLAN-091.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
