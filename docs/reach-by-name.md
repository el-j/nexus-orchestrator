---
layout: default
title: Reach Nexus by name
nav_order: 22
---

# Reach Nexus by name

The Host and Origin checks described in [deployment security](deployment-security.md) stay on. These are the ways to use a name instead of `127.0.0.1`.

## Standalone: `nexus.localhost`

On a loopback bind, `localhost` and every `*.localhost` name resolve to loopback (RFC 6761) and are accepted. Example: `curl http://nexus.localhost:63987/api/health`.

The port stays in the URL. A URL without a port needs a reverse proxy on port 80, which is not built.

## Nexus in an OrbStack VM

Inside the VM, bind beyond loopback, set both tokens and allow the shared domain:

| Variable | Value |
| --- | --- |
| `NEXUS_LISTEN_ADDR` | `0.0.0.0:63987` |
| `NEXUS_API_TOKEN` | a secret token |
| `NEXUS_MCP_TOKEN` | a secret token |
| `NEXUS_ALLOWED_HOSTS` | `*.orb.local` |
| `NEXUS_ALLOWED_ORIGINS` | `*.orb.local` |

From the Mac, use `http://<vm>.orb.local:63987` with `Authorization: Bearer <token>`.

A `*.` entry matches real subdomains only: `vm.orb.local` matches; `orb.local` and `evilorb.local` do not.

## Verification

The `nexus.localhost` case is covered by `TestDaemonIsReachableByTheNexusLocalhostName` (`go test -tags e2e ./internal/e2e/`). The VM URL still has to be checked by hand from the Mac (nexus-desktop-qa); the result is not recorded yet.
