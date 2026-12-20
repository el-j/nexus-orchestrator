---
id: TASK-737
title: 'Shorter definitions for the ten largest tools'
role: backend
planId: PLAN-092
phase: 3
status: todo
dependencies: [TASK-736]
createdAt: 2026-12-20T00:00:00Z
---

## Context

Part of PLAN-092 (a lean MCP surface). Read the plan's Design and Decisions first.

## Scope

Trim submit_task, create_draft, update_task_status, update_task, ingest_knowledge, purge_knowledge, register_session, get_task_output, add_provider_config, get_usage. A test proves every parameter and its type survive. Re-measure.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
