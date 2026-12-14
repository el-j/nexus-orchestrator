---
id: TASK-723
title: 'Optional reverse proxy on port 80 (or the next free port), reported on start'
role: backend
planId: PLAN-088
phase: 2
status: todo
dependencies: [TASK-720, TASK-721]
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-088. With TASK-720 the daemon answers at http://nexus.localhost:63987; this task removes the port from the URL when the owner asks for it.

## Scope

- New inbound adapter `internal/adapters/inbound/httpproxy` (a `net/http/httputil` reverse proxy) started from `internal/bootstrap` when `NEXUS_PROXY` is `auto` or a port number. Off by default.
- `/mcp` and `/mcp/*` go to the MCP address, everything else (REST, `/ui`, SSE, `/.well-known/nexus.json`) to the REST address. Server-sent events must stream (flush immediately); the `Host` and `Origin` headers pass through unchanged so the guard of the daemon decides, exactly as without the proxy.
- Port choice for `auto`: try 80; when it is busy or not allowed, take the first free port of 8080, 8081 ... 8099, then any free port the OS hands out. `NEXUS_PROXY=<n>` tries only that port and fails startup with a clear error when it cannot bind.
- Bind host: the host of `NEXUS_LISTEN_ADDR` (loopback stays loopback; never wider than the REST listener).
- The chosen address is reported: one log line, the ready banner (`Proxy → http://nexus.localhost[:port]`, with the reason when it is not 80, for example `port 80 is in use`), and a `proxy` field in `/.well-known/nexus.json` and `GET /api/capabilities` detail. Update the contract (`make contract`) and docs/api-reference.md.
- Shut down cleanly with the daemon (context cancel); the proxy must not outlive it.
- Tests first: choosing the port (80 free, 80 busy, all of 8080-8099 busy, explicit port busy), routing of /mcp vs REST, SSE streaming through the proxy, Host/Origin pass-through (a foreign Host is still 403), shutdown. An e2e test starts the real daemon with `NEXUS_PROXY=auto` and calls /api/health through the reported port.
- Docs: add a section to docs/reach-by-name.md (written by TASK-722) and a row to the env tables; CHANGELOG.

## Acceptance criteria

- [ ] With `NEXUS_PROXY=auto`, `curl -H 'Host: nexus.localhost' http://127.0.0.1:<reported port>/api/health` answers 200 and the reported port is the one listening.
- [ ] With port 80 taken, the daemon reports the next free port and why.
- [ ] Without `NEXUS_PROXY` nothing new listens.
- [ ] 100% coverage, lint, file-size and docscheck gates stay green.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
