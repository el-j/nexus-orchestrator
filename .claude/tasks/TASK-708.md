---
id: TASK-708
title: 'Service authentication, TLS guidance and host/origin policy'
role: security
planId: PLAN-086
phase: 6
status: done
dependencies: [TASK-707]
issue: 239
createdAt: 2026-12-06T00:00:00Z
---

## Context

Phase 6: Deployment, security and operations. Part of PLAN-086 and the v0.16.0 epic; source: `docs/2026-12-04-agency-infrastructure-transition.md`.

## Scope

- Loopback-first defaults stay; containers or remote access require explicit network restrictions, service auth, TLS termination guidance and host/origin policy. Test the daemon's guarded mount and the standalone gateway's key/CORS behaviour.

## Acceptance criteria

- [x] Both deployment modes tested; documented.

## Rules

- Write the failing test first; one small change per commit; files at most 500 lines (tests 800).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.

Depends on: TASK-707
