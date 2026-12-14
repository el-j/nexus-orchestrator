---
id: TASK-732
title: 'MissionCard, LiveMissionsBoard and the density toggle'
role: frontend
planId: PLAN-091
phase: 4
status: todo
dependencies: [TASK-731]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-091 (Mission Control redesign). Read the plan's Design and Data sections first.

## Scope

Card anatomy of PLAN-091 (title, project, status, timer, provider and route reason, progress, step, verification, live tail with pause on hover, Open/Cancel/Copy id, stall hint), row density, skeletons, empty state, reduced-motion handling, virtualisation past 30. Component specs and Playwright.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
