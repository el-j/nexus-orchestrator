---
id: TASK-721
title: 'The ready banner and the discovery document list the names the daemon can be reached by'
role: backend
planId: PLAN-088
phase: 1
status: todo
dependencies: [TASK-720]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-088: reach a standalone Nexus by a name (nexus.localhost) and a Nexus in an OrbStack VM by its shared domain (<vm>.orb.local), without weakening the Host and Origin checks in docs/deployment-security.md.

## Scope

- `formatBanner` in cmd/nexus-daemon lists `http://nexus.localhost:<port>` next to the 127.0.0.1 URL when the bind is loopback. When the bind is not loopback it also lists `http://<name>:<port>` for each exact (not `*.`) name in NEXUS_ALLOWED_HOSTS. Never list a name the guard would refuse. Tests first; the banner function stays pure (inputs: version, addresses, allowed hosts).

## Acceptance criteria

- [ ] The banner never shows a URL that the guard would answer with 403; covered by a test that feeds each listed URL's host to the guard.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
