---
id: TASK-722
title: 'Black-box test and a how-to for reaching Nexus by name, including an OrbStack VM'
role: tooling
planId: PLAN-088
phase: 1
status: todo
dependencies: [TASK-720, TASK-721]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-088: reach a standalone Nexus by a name (nexus.localhost) and a Nexus in an OrbStack VM by its shared domain (<vm>.orb.local), without weakening the Host and Origin checks in docs/deployment-security.md.

## Scope

- Add an e2e test that starts the real daemon, sends `Host: nexus.localhost:<port>` and expects 200 on /api/health and 403 for a foreign Host. Add docs/reach-by-name.md: nexus.localhost (the port stays in the URL; a URL without a port needs a reverse proxy on port 80, not built), and an OrbStack VM: NEXUS_LISTEN_ADDR=0.0.0.0:63987 with NEXUS_API_TOKEN and NEXUS_MCP_TOKEN, NEXUS_ALLOWED_HOSTS and NEXUS_ALLOWED_ORIGINS=\*.orb.local, then http://<vm>.orb.local:63987. Link it from docs/deployment-security.md and README. Verify the VM URL by hand in nexus-desktop-qa and record the result.

## Acceptance criteria

- [ ] e2e test passes with -tags e2e; the doc page is linked and docscheck is green; the VM URL answered from the Mac.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
