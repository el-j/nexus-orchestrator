---
layout: default
title: Daemon gateway versus standalone nexus-router
nav_order: 17
---

# Daemon gateway versus standalone nexus-router

Two things can answer an OpenAI-style chat request: the gateway inside the daemon, and the separate `nexus-router` binary ([standalone CLIs](standalone-clis.md)). They are **not one authority**. Setting `NEXUS_ADDR` does not make the router borrow the daemon's routing state.

## What `NEXUS_ADDR` changes

| Router command        | Without `NEXUS_ADDR`                                | With `NEXUS_ADDR`                             |
| --------------------- | --------------------------------------------------- | --------------------------------------------- |
| `status`, `providers` | The router's own providers                          | The daemon's providers                        |
| `routing`             | The router's own chain; `--project` defaults to `.` | The daemon's preview; `--project` is required |
| `prompt`, `serve`     | The router's own providers                          | **The router's own providers, unchanged**     |

So with a daemon address the read-only commands describe the daemon while `prompt` and `serve` route somewhere else. A preview is therefore not a prediction of what `prompt` will do.

## What is shared

| State               | Daemon gateway                                                   | Standalone router                                                                                                                    |
| ------------------- | ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Providers           | Provider configs, discovery and promotion in the daemon database | Built from the environment (`NEXUS_OLLAMA_URL`, `NEXUS_LMSTUDIO_URL`, `NEXUS_OPENAI_API_KEY`, `NEXUS_ANTHROPIC_API_KEY`, …) at start |
| Credentials         | Stored by the daemon                                             | Read from the environment                                                                                                            |
| Usage ledger        | Recorded and visible in `/api/usage`                             | **Not recorded**: the router has no ledger and tells the daemon nothing                                                              |
| Cooldowns and quota | Kept by the daemon and applied to its tasks                      | Kept in the router process only                                                                                                      |
| Project policy      | Read through the daemon's workspace roots                        | Read from the project path on the local disk, without roots                                                                          |
| Ladders             | Policy and runtime default ladder                                | Policy file only                                                                                                                     |

Nothing is shared in the direction of `prompt` and `serve`. Do not advertise one routing authority across both; where a single authority is wanted, send requests through the daemon.

## Guarantees

| ID      | Guarantee                                                                                                                                 | Asserted by                                                                                  |
| ------- | ----------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| **GW1** | With `NEXUS_ADDR`, `status`, `providers` and `routing` show the daemon's state and none of the router's own providers.                    | `TestRouter_WithADaemonAddressItsReadOnlyCommandsShowTheDaemonsState`                        |
| **GW2** | With `NEXUS_ADDR`, `prompt` still answers from the router's own providers and sends the daemon no request at all (no usage, no cooldown). | `TestRouter_WithADaemonAddressPromptStillUsesTheRoutersOwnProvidersAndTellsTheDaemonNothing` |
| **GW3** | Without `NEXUS_ADDR`, the router describes its own providers.                                                                             | `TestRouter_WithoutADaemonAddressItDescribesItsOwnProviders`                                 |

## Not built

- Making `prompt` and `serve` delegate to the daemon when `NEXUS_ADDR` is set. It would give one authority and usage in one ledger; it changes what the router is for (it works without a daemon), so it needs an owner decision and a flag rather than a silent switch.
- Usage reporting from the router to the daemon (`POST /api/usage` exists).
