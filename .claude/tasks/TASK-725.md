---
id: TASK-725
title: 'A session can carry a preferred provider and model that its tasks inherit'
role: backend
planId: PLAN-089
phase: 2
status: done
dependencies: [TASK-724]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-089: the operator must be able to choose which provider does the work, per agent session, and unpinned routing must be predictable.

## Scope

- Add `PreferredProvider` and `PreferredModel` to AISession (domain, sqlite repo and migration, REST: PATCH /api/ai-sessions/{id}, MCP: register_session and a new update field, CLI: `nexus-cli sessions set`, contract, API reference). A task with an AISessionID and no explicit provider inherits the session's preference; an explicit provider on the task wins; an unknown provider is rejected with a clear 400. Update the surface matrix, docs and CHANGELOG. Tests first, including an e2e through the real daemon.

## Acceptance criteria

- [ ] A task routed through a session with a preferred provider runs on it; an explicit provider overrides; the preference survives a daemon restart; all gates stay green.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
