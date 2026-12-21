---
id: TASK-720
title: 'httpguard accepts *.localhost and wildcard suffixes in NEXUS_ALLOWED_HOSTS and NEXUS_ALLOWED_ORIGINS'
role: backend
planId: PLAN-088
phase: 1
status: done
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-088: reach a standalone Nexus by a name (nexus.localhost) and a Nexus in an OrbStack VM by its shared domain (<vm>.orb.local), without weakening the Host and Origin checks in docs/deployment-security.md.

## Scope

- In internal/adapters/inbound/httpguard/guard.go: (1) on a loopback bind, HostAllowed and OriginAllowed accept `localhost` and any `*.localhost` name (RFC 6761: it always resolves to loopback, so it cannot be a rebinding name); (2) an entry in NEXUS_ALLOWED_HOSTS or NEXUS_ALLOWED_ORIGINS that starts with `*.` matches any host with that suffix (`*.orb.local` matches `nexus-desktop-qa.orb.local` but not `orb.local` or `evilorb.local`). Foreign hosts and origins stay refused. Tests first in guard_test.go, table-driven, including `nexus.localhost:63987`, `a.b.localhost`, `localhost.evil.com`, `evillocalhost`, `evil.com`.

## Acceptance criteria

- [ ] A request with Host nexus.localhost:63987 and Origin http://nexus.localhost:63987 reaches a handler on a loopback bind; localhost.evil.com and evillocalhost are refused; a `*.` suffix entry matches only real subdomains; 100% coverage and lint stay clean; docs/deployment-security.md, the env table in docs/api-reference.md and CHANGELOG.md are updated.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
