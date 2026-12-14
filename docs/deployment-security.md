---
layout: default
title: Deployment security
nav_order: 21
---

# Deployment security

Nexus is loopback-first. This page says what that means, what you must add before anything else can reach it, and how the daemon and the standalone `nexus-router` differ.

## Defaults and what to add

| Situation                                     | What protects it                                                                            | What you add                                                                                          |
| --------------------------------------------- | ------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| Daemon on `127.0.0.1` (default)               | Host and Origin checks: a web page in your browser, or a rebinding hostname, cannot call it | Nothing. Set `NEXUS_API_TOKEN` if other local users share the machine                                 |
| Daemon in a container (`0.0.0.0`)             | Origin checks; the Host check is off because the name is not known                          | **`NEXUS_API_TOKEN` and `NEXUS_MCP_TOKEN`**, a network that only the consumer can reach, TLS in front |
| Daemon reached by Virtual Agency              | A service token (bearer)                                                                    | The token, TLS in front, one token per consumer                                                       |
| `nexus-router serve` on `127.0.0.1` (default) | The same Host and Origin checks                                                             | `--api-key` if other local users share the machine                                                    |
| `nexus-router serve --host 0.0.0.0`           | Origin checks only                                                                          | **`--api-key`**, a restricted network, TLS in front                                                   |

The daemon logs a `WARNING` at start when it listens beyond this machine with no API token, and `nexus-router serve` prints one when it is bound beyond loopback without `--api-key`. A warning is not a block: containers bind `0.0.0.0` by design.

## TLS

Nexus speaks plain HTTP. Terminate TLS in a reverse proxy in front of it (Caddy, nginx, Traefik, a cloud load balancer) and forward `Authorization` unchanged. Keep the daemon's ports off the public network; only the proxy listens publicly. Mutual TLS is not part of v0.16.0 ([decision D3](2026-12-04-agency-infrastructure-transition.md)).

On a loopback bind, `localhost` and every `*.localhost` name (for example `nexus.localhost`) are accepted for Host and Origin: RFC 6761 makes them resolve to loopback. An entry in `NEXUS_ALLOWED_HOSTS` or `NEXUS_ALLOWED_ORIGINS` that starts with `*.` matches real subdomains only: `*.orb.local` matches `vm.orb.local`, not `orb.local` or `evilorb.local`.

See [reach Nexus by name](reach-by-name.md) for `nexus.localhost` and OrbStack VM setups.

A proxy that rewrites the `Host` header (to the service name, say) is fine for a daemon bound to `0.0.0.0`; for a loopback bind, list the public name in `NEXUS_ALLOWED_HOSTS`.

## Browsers and CORS

|                | Daemon                                  | `nexus-router serve`                                 |
| -------------- | --------------------------------------- | ---------------------------------------------------- |
| Foreign Origin | `403` before any handler                | `403` before any handler                             |
| Allowed origin | Echoed in `Access-Control-Allow-Origin` | Echoed, with `Vary: Origin`                          |
| Wildcard `*`   | Never                                   | Never (it used to answer `*` to everyone; see below) |
| Extra origins  | `NEXUS_ALLOWED_ORIGINS`                 | `NEXUS_ALLOWED_ORIGINS`                              |
| Extra hosts    | `NEXUS_ALLOWED_HOSTS`                   | `NEXUS_ALLOWED_HOSTS`                                |
| Key or token   | Bearer token, constant-time compare     | Bearer key, constant-time compare                    |

## Changed with this page

- `nexus-router serve` answered every request with `Access-Control-Allow-Origin: *` and no Host or Origin check, so any web page could drive the proxy and spend the configured providers. It now applies the daemon's policy. **A browser app on another origin must be listed in `NEXUS_ALLOWED_ORIGINS`.**
- The router's API key was compared with `!=` and also accepted without the `Bearer` scheme. It is now a constant-time comparison and requires `Bearer`.

## Guarantees

| ID      | Guarantee                                                                                                                     | Asserted by                                                      |
| ------- | ----------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| **GW4** | The router's guard refuses a foreign Origin or a rebinding Host, serves plain clients and local pages, and never answers `*`. | `TestServer_TheGuardKeepsABrowserPageFromUsingTheProxy`          |
| **GW5** | The router's key must be a Bearer token and exact.                                                                            | `TestServer_TheKeyMustBeABearerTokenAndExact`                    |
| **GW6** | The daemon refuses foreign Origins and Hosts, serves local ones and allows a configured origin.                               | `TestDaemonRefusesForeignOriginsAndHostsAndAllowsConfiguredOnes` |

## Not built

- TLS inside the daemon or the router, and mutual TLS.
- Per-consumer scopes: one token still grants everything on its endpoint. See [scoped access](scoped-access.md).
