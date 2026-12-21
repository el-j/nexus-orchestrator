---
layout: default
title: Reach Nexus by name
nav_order: 22
---

# Reach Nexus by name

The Host and Origin checks described in [deployment security](deployment-security.md) stay on. These are the ways to use a name instead of `127.0.0.1`.

## Standalone: `nexus.localhost`

On a loopback bind, `localhost` and every `*.localhost` name resolve to loopback (RFC 6761) and are accepted. Example: `curl http://nexus.localhost:63987/api/health`.

The port stays in the URL unless you turn on the [proxy](#without-a-port-the-reverse-proxy).

## Nexus in an OrbStack VM

Inside the VM, bind beyond loopback, set both tokens and allow the shared domain:

| Variable                | Value           |
| ----------------------- | --------------- |
| `NEXUS_LISTEN_ADDR`     | `0.0.0.0:63987` |
| `NEXUS_API_TOKEN`       | a secret token  |
| `NEXUS_MCP_TOKEN`       | a secret token  |
| `NEXUS_ALLOWED_HOSTS`   | `*.orb.local`   |
| `NEXUS_ALLOWED_ORIGINS` | `*.orb.local`   |

From the Mac, use `http://<vm>.orb.local:63987` with `Authorization: Bearer <token>`.

A `*.` entry matches real subdomains only: `vm.orb.local` matches; `orb.local` and `evilorb.local` do not.

## Without a port: the reverse proxy

`NEXUS_PROXY=auto` starts a small reverse proxy in front of the daemon. It tries port 80, then the first free port from 8080 to 8099, then any free port, and reports the one it took:

- in the log (`proxy: http://nexus.localhost:8080 answers on 127.0.0.1:8080 (port 80 is in use or not allowed)`),
- in the ready banner (`Proxy → http://nexus.localhost`, with the reason when it is not port 80),
- as `proxy_url` in `GET /.well-known/nexus.json`.

`NEXUS_PROXY=<port>` tries only that port and stops startup with an error when it cannot be had. It is off by default. The proxy binds the same host as `NEXUS_LISTEN_ADDR`, never a wider one, and forwards `/mcp` to the MCP server and everything else to the REST server. Host and Origin pass through unchanged, so the daemon's own guard still decides: `curl -H 'Host: evil.example' …` through the proxy answers 403.

A port counts as free only when both its specific and its wildcard address can be bound. macOS lets `127.0.0.1:8080` be bound next to another program's `*:8080` and then sends connections to that program; without this check the proxy could report a port it does not own.

On Linux a normal user cannot bind port 80, so `auto` reports a fallback port there. On macOS, tools such as OrbStack may already hold port 80.

## Verification

- `nexus.localhost`: `TestDaemonIsReachableByTheNexusLocalhostName` (`go test -tags e2e ./internal/e2e/`).
- The proxy: `TestDaemonProxyAutoAnswersOnTheReportedPort` and the unit tests of `internal/adapters/inbound/httpproxy` and `internal/bootstrap`.
- The OrbStack VM, checked by hand on 2026-12-14: a daemon built from this branch ran in `nexus-desktop-qa` with `NEXUS_LISTEN_ADDR=0.0.0.0:64987`, both tokens set and `NEXUS_ALLOWED_HOSTS` and `NEXUS_ALLOWED_ORIGINS` set to `*.orb.local`. From the Mac, `http://nexus-desktop-qa.orb.local:64987/api/health` answered 200 (health is open by design); `/api/providers` answered 401 without the token and 200 with it; an `Origin` of `http://evil.example` got 403 and an `Origin` of `http://nexus-desktop-qa.orb.local:64987` got 200. Use ports other than 63987 and 63988 in the VM: OrbStack forwards a VM's localhost ports to the Mac, so a VM daemon on the default ports can clash with a daemon on the Mac.
