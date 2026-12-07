---
layout: default
title: Agency integration proof
nav_order: 26
---

# Agency integration proof

The reference workflow of the [agency transition](2026-12-04-agency-infrastructure-transition.md), run against a real daemon the way Virtual Agency (VA) uses it: with a scoped service token, not the daemon's own.

## The workflow

| Step                 | What the agency does                                                           | What is asserted                                                                                                |
| -------------------- | ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------- |
| Handoff in           | Submits a task with a context file and `captureOutput`                         | The task log's manifest names the file with its exact size and sha256 ([artifact handoff](artifact-handoff.md)) |
| Handoff out          | Reads `GET /api/tasks/{id}/output`                                             | The captured output is the model's answer, exactly                                                              |
| Retrieval (optional) | Ingests a learning, searches for it                                            | It is found; the workflow does not depend on it                                                                 |
| Provider migration   | An operator token adds a new provider; the agency's own token is refused (403) | A task pinned to the new provider is answered by it                                                             |

| ID      | Guarantee                                                                                                        | Asserted by                                              |
| ------- | ---------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| **VA1** | The workflow above passes against a real daemon with an agency token (`submit`) and an operator token (`admin`). | `TestAgencyWorkflowHandoffRetrievalAndProviderMigration` |

The consumer-driven fixtures in [`docs/contract/consumers/`](contract/consumers/) keep running against every build as part of the contract tests.

## Recorded result

|          |                                                                                                           |
| -------- | --------------------------------------------------------------------------------------------------------- |
| Run      | 2026-12-07, on `develop` plus the stacked branches up to `feature/phase6-rollout` (base commit `84b3d3a`) |
| Command  | `go test -tags e2e -run TestAgencyWorkflow ./internal/e2e/`                                               |
| Result   | pass                                                                                                      |
| Also run | the full e2e suite, the contract and consumer tests, 100% Go coverage, lint                               |

## What this does not prove

This is Nexus's side of the proof: the workflow VA depends on, driven with the requests VA sends. It is not VA's own pipeline run. These belong to the VA repository and are not done here:

- Running VA's pipeline end to end against the release candidate.
- Bumping `NEXUS_REF` in VA to the release tag and commit once `v0.16.0` is published, as the [compatibility policy](compatibility-policy.md) asks.
