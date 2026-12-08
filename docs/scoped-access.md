---
layout: default
title: Scoped access and the multi-tenant claim
nav_order: 22
---

# Scoped access and the multi-tenant claim

[Decision D3](2026-12-04-agency-infrastructure-transition.md) chose static service tokens with scopes. This page says what is built, how to use it, and what Nexus **does not** claim.

## Service tokens

Set `NEXUS_SERVICE_TOKENS` to a JSON array, one entry per consumer:

```sh
export NEXUS_SERVICE_TOKENS='[
  {"name":"va","token":"<at least 12 random characters>","scopes":["submit"]},
  {"name":"dashboard","token":"<...>","scopes":["read"]},
  {"name":"ops","token":"<...>","scopes":["admin"]}
]'
```

A consumer sends `Authorization: Bearer <token>`. The daemon's own `NEXUS_API_TOKEN`, when set, still works and may do everything. Service tokens alone also turn authentication on (capabilities then report `auth.active: bearer`).

| Scope    | Allows                                                                                                                                                  |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `read`   | Every `GET` (tasks, backlog, providers and their liveness, routing, usage, brain reads, events) except the configuration below                          |
| `submit` | `read`, plus creating and changing tasks and drafts, promoting, claiming, cancelling, ingesting knowledge, gateway completions                          |
| `admin`  | `submit`, plus providers and their configuration, the daemon settings (`/api/config`), the policy, deleting and purging anything, ending agent sessions |

Reading `/api/config` and `/api/providers/config` needs `admin`: even with keys masked it is operator material. A refusal is `403` with `{"error":"insufficient scope","code":"insufficient_scope","required":"submit"}`, and the daemon logs which token lacked what.

A value that does not parse (a short token, an unknown scope, a repeated token) is refused as a whole and logged; the daemon then runs with its own token as before. It never falls back to something more open than configured.

## Guarantees

| ID      | Guarantee                                                                                                                                                                     | Asserted by                                     |
| ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------- |
| **SC1** | The daemon enforces the scopes over real HTTP: read reads, submit submits, admin administers, unknown or missing tokens are refused, and the refusal names the missing scope. | `TestScopedServiceTokensAreEnforcedByTheDaemon` |

Unit tests of the route classification, scope hierarchy, parsing and the middleware are in `internal/adapters/inbound/httpapi/service_tokens_test.go`.

## The multi-tenant claim

**Nexus does not claim multi-tenant isolation.** Scoped tokens separate what a consumer may do, not which projects it may touch.

What is demonstrated:

- Knowledge, tasks and drafts of similar projects never appear in each other's reads, and deleting one project's knowledge leaves the other whole (guarantees S1 and S2 in [project identity](project-identity.md)).
- Paths are confined to the configured workspace roots, however a project is named (ID2).
- Scopes limit the operations (SC1).

What is not, and why the claim stays out:

- **No project binding.** A token that may submit may submit for any project the daemon's roots allow. There is no "this token only for project X".
- **Cross-project listings.** `GET /api/tasks/all`, the event stream, activity and usage without a project filter span every project; a read token sees all of them.
- **MCP and the stream.** The MCP endpoint has its own single token (`NEXUS_MCP_TOKEN`) with no scopes, and the provider tools there are as powerful as admin.
- **One shared daemon and database.** Tenants would share one process and one SQLite file.

Run one daemon per tenant if tenants must not see each other, and keep Virtual Agency's end-user authorisation in Virtual Agency. A multi-tenant claim needs project-bound tokens, filtered listings and events, and scoped MCP tools, each with isolation tests; it is not part of v0.16.0.
