---
layout: default
title: Compatibility policy
nav_order: 10
---

# Compatibility policy

What a client of the daemon (Virtual Agency, the editor extension, a CI job, your own CLI or agent) can rely on when it upgrades, and what the project promises before it changes or removes something.

## What is covered

The **published contract** in [`docs/contract/`](contract/README.md): every REST operation (`openapi.json`), every MCP tool (`mcp-tools.json`), and the commands of the CLIs, the desktop app and the editor extension (`surfaces.json`). It is generated from the code, so it is exactly what the release serves.

Not covered: the dashboard and the full UI (they are for people), the OpenAI-compatible gateway under `/v1/` (it follows the OpenAI API), log text, the order of fields, and anything marked internal.

## Three version numbers

| Number                           | Where to read it                | Meaning                         |
| -------------------------------- | ------------------------------- | ------------------------------- |
| **Release** `vX.Y.Z`             | the git tag, `build.version`    | the daemon you installed        |
| **Commit**                       | `build.commit`                  | the exact source of that build  |
| **Contract** `MAJOR.MINOR.PATCH` | `apiVersion`, `docs/contract/*` | what a client may call and read |

`GET /api/capabilities` (also the MCP tool `get_capabilities` and `nexus capabilities`) reports all three. **Pin a consumer to a release tag and its commit**, not to a branch: only a tagged release has been through the contract tests below. A client that sends `?clientContract=MAJOR.MINOR.PATCH` is told whether it fits.

## What a release may change

| Release                                                   | Contract | May contain                                                                                                                                                                            |
| --------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Patch** (`0.16.1`)                                      | patch    | bug fixes, wording, performance; no change to a request or a reply                                                                                                                     |
| **Minor** (`0.17.0`)                                      | minor    | new operations, tools, commands, optional request fields, new reply fields, new capabilities, a new value in a set a client reads (for example a task status)                          |
| **Major** (`1.0.0`, or a minor while the daemon is `0.x`) | major    | removing or renaming an operation, tool, field or command; making an optional request field required; changing the type or meaning of a field; changing a status code a client acts on |

While the daemon is `0.x`, release-please bumps the minor for a breaking change. The **contract major version** still goes up, so a client can tell: read `apiVersion`, not the release number.

### Rules for clients

- Ignore reply fields you do not know. Adding a field is never a break.
- Treat an unknown value of a status or kind as "not final, look again", not as an error. A new value is announced as a minor change under _Added_ in the changelog.
- Send only documented fields and documented headers.

## Removing something

1. The change is announced under **Deprecated** in `CHANGELOG.md`, naming what replaces it, in a minor release.
2. It keeps working for **at least two minor releases and 60 days**, whichever is longer.
3. It is removed only in a release that raises the contract major version, listed under **Changed** with the word **Breaking**.

Exception: a security fix may remove or change behaviour at once; it is announced as **Security** in the same release.

## How it is enforced

- `make contract` regenerates `docs/contract/`; a test fails when a route, tool, command or payload changes without it, and when a REST route has no description.
- **Consumer-driven fixtures** in [`docs/contract/consumers/`](contract/consumers/) describe, per consumer, the requests it really sends and the reply fields it really reads. Today: `virtual-agency.json` (taken from Virtual Agency's own client and schemas) and `cli-mcp-script.json` (an independent script using REST and MCP).
- The _Deterministic Daemon E2E_ job builds the daemon binary of the commit and plays every fixture against it (`internal/e2e/consumer_contract_test.go`). A release that breaks a consumer fails there, naming the consumer, the scenario and the step.
- A unit test checks that fixtures call only operations and tools of the published contract.

## Changing a fixture

A fixture is a promise to a consumer. Do not edit one to make a failing test pass. If a change breaks it, either keep the old behaviour, or treat it as a breaking change: follow _Removing something_, update the fixture in the same pull request, and say so in the changelog.

To add a consumer, copy `docs/contract/consumers/cli-mcp-script.json`. A step is a REST call (`"call": "METHOD /path"`) or an MCP tool call (`"mcp": {...}`) with what the consumer expects of the reply: status, and for each field it reads its type, exact value or allowed values. List only what the consumer reads. `{{name}}` is replaced by a variable (`project`, `key`, or a value captured from an earlier step); `pollSeconds` repeats a step until a task has settled.

## For the person releasing

1. `make contract`, then read the diff of `docs/contract/openapi.json`. A removed or retyped entry means a major contract bump: change `domain.APIVersion`, and `CONTRACT_VERSION` in `frontend/src/types/domain.ts` and `vscode-extension/src/nexusTypes.ts` (a test checks that they agree).
2. Fill in `CHANGELOG.md` under _Added_, _Changed_, _Deprecated_, _Security_; a breaking change says **Breaking**.
3. Make sure the consumer fixtures pass (`go test -tags e2e ./internal/e2e/`).
4. Tell the consumers which release and commit to pin. Virtual Agency pins it in `NEXUS_REF`.
