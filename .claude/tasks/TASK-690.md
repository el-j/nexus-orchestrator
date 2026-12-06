---
id: TASK-690
title: 'Contract inventory: routes, gateway, MCP tools, CLIs, extension, Wails bindings'
role: architecture
planId: PLAN-086
phase: 1
status: todo
dependencies: [TASK-689]
issue: 221
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 1: Service contract. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Inventory payloads, errors, auth, pagination, streaming, cancellation and deprecation for every surface; generate it from the code (`routes.go`, MCP tool defs) so it cannot drift.
- Publish the result as a machine-readable contract (OpenAPI for REST, tool schemas for MCP) beside `docs/api-reference.md`.

## Acceptance criteria

- [ ] A test fails when a route or tool exists that the contract does not list.
- [ ] Surface matrix, API reference and changelog updated.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-689
