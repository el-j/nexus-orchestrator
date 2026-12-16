---
id: TASK-726
title: 'Choose the provider and model of a session in the Agents view and the session drawer'
role: frontend
planId: PLAN-089
phase: 3
status: todo
dependencies: [TASK-725]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-089: the operator must be able to choose which provider does the work, per agent session, and unpinned routing must be predictable.

## Scope

- In SessionCard and AgentDetailDrawer add a provider select and a model select (same options as TaskSubmitForm, with `Auto (best available)` first, showing which provider Auto would pick now), saved on change through the API of TASK-725. TaskSubmitForm preselects the session's preference. Same control in the VS Code extension's session list. Component specs and a Playwright e2e first; 100% coverage and the TS duplicate gate stay green.

## Acceptance criteria

- [ ] From the Agents page I can set a session's provider in two clicks and the next task through it runs there; the extension shows the same choice.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
