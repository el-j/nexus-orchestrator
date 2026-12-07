---
layout: default
title: Observability
nav_order: 24
---

# Observability

What an operator or a monitor can ask of a running daemon, and what the daemon never writes down.

```sh
nexus ops                     # text; exit code 1 when the daemon is not ready
nexus ops --json --project /path/to/repo
curl -H "Authorization: Bearer $TOKEN" http://localhost:63987/api/ops
```

`GET /api/ops`, the MCP tool `get_operations` and `nexus ops` return the same report (field list in the [API reference](api-reference.md#operations)): readiness per service, backlog by status, recent failures, routing, the model cost of the last 24 hours and, with a project, the state of its brain.

| Service     | Ready when                                       |
| ----------- | ------------------------------------------------ |
| `store`     | the task store can be read                       |
| `providers` | at least one provider can take work now          |
| `ledger`    | the usage ledger can be read                     |
| `brain`     | asked with a project, and its status can be read |

A part that is down makes `ready` false and says why in `detail`; the report itself still answers `200`, so a monitor reads the body. Use `/api/health` for "is the process up" and `/api/ops` for "can it do work". Ingestion is reported per project, so ask with `projectPath`; there is no daemon-wide ingestion total.

## Correlation IDs

Every REST response has an `X-Request-ID`. Send your own to find the daemon's log line from yours; a malformed one (spaces, control characters, over 64 characters) is replaced, so a client cannot write extra lines into the log. The access log line is `METHOD path -> status bytes duration remote id=<ID>`. It records failures (status 400 and up), slow requests and writes, not routine reads.

## What is never logged

- **Query strings.** Only the path is logged; a query can hold a key or part of a prompt.
- **Headers and bodies.** Authorization headers, tokens and request bodies are not written.
- **Provider errors and failure reasons** pass through the secret scrubber ([provider security](provider-security.md)), and a failure reason in the report is the last log line cut to 160 characters.
- The report has task IDs and project paths, never instructions, prompts or file contents.

## Guarantees

| ID      | Guarantee                                                                                                                                                | Asserted by                                                       |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| **OB1** | The report counts the backlog, lists recent failures with secrets removed and the reason cut short, summarises routing and cost, and names what is down. | `TestOperations_ReportsBacklogErrorsRoutingAndCostWithoutSecrets` |
| **OB2** | Every response carries a correlation ID; a well-formed client ID is kept, a malformed one replaced.                                                      | `TestRequestID_EveryResponseCarriesOneAndAGoodClientIDIsKept`     |
| **OB3** | The log never contains a query string, an Authorization header or a request body, and carries the request ID.                                            | `TestAccessLog_NeverWritesQueryStringsHeadersOrBodies`            |
| **OB4** | A real daemon reports its own state over REST and echoes the correlation ID.                                                                             | `TestRealDaemonReportsOperationsAndEchoesRequestIDs`              |

## Not built

- Prometheus or OpenTelemetry export, and metrics history: the report is a snapshot.
- Correlation IDs in MCP calls and in the task log lines written by the engine.
- A desktop, UI or extension view of the report.
- Alerting. Poll `nexus ops` or `/api/ops` from your monitor.
