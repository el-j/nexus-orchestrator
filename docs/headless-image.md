---
layout: default
title: Headless image
nav_order: 20
---

# Headless image

The daemon does not need the web frontend. A build without it serves the HTTP API, the MCP endpoint and the built-in dashboard at `/ui`, and ships the CLI. Use it where nobody opens a browser: a server, a CI runner, the container Virtual Agency talks to.

## Build

```sh
make docker-build-headless          # tag <version>-headless
docker build --build-arg UI=none .  # the same, by hand
```

`UI=full` (the default) is the ordinary image with the frontend embedded. With `UI=none` the Node build stage is replaced by an empty one, so the build is shorter and the image smaller. Nothing else differs: same ports (63987 API, 63988 MCP), same `/data` volume, same environment variables.

## What the headless daemon offers

| Surface                                        | Available              |
| ---------------------------------------------- | ---------------------- |
| HTTP API, SSE events                           | yes                    |
| MCP                                            | yes                    |
| CLI (`nexus-cli`, `nexus-submit`) in the image | yes                    |
| `/ui` dashboard (queue, submit, providers)     | yes, it needs no build |
| `/`                                            | redirects to `/ui`     |
| `/app/` (full UI, including the operator page) | no, returns 404        |

Operator diagnosis without the full UI is `nexus status`, `nexus queue`, `nexus routing`, `nexus brain status` and `nexus cancel`, or the `/ui` dashboard. The [UI inventory](ui-inventory.md) lists the replacement of every UI function.

## What is not affected

The desktop app (Wails) and the VS Code extension are built and shipped as before; the desktop app embeds its own frontend. The release workflow still publishes the ordinary image only; publishing a `-headless` tag is a release decision.

## Surface exemptions

The [surface matrix](api-reference.md) test requires every capability to be present on REST, MCP, the CLI, the desktop app, the frontend and the extension, or to carry an exemption that says why it is absent. An exemption must be a real sentence: a placeholder or a reason under 25 characters fails the build, so the desktop and frontend columns cannot be emptied silently.

## Guarantees

| ID      | Guarantee                                                                                                | Asserted by                                                       |
| ------- | -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| **HL1** | A daemon built without the frontend serves the API, MCP and `/ui`; `/` goes to `/ui` and `/app/` is 404. | `TestHeadlessDaemonServesAPIMCPAndTheDashboardWithoutTheFrontend` |
