---
layout: default
title: Provider lifecycle and routing
nav_order: 16
---

# Provider lifecycle and routing

In Nexus mode the daemon is the single authority for providers: which exist, whether they are alive, which one a task runs on and what it has used. A control layer such as Virtual Agency asks; it does not decide.

## What Nexus owns

| Concern                          | Where it lives                                                                                                                                        |
| -------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Configuration and credentials    | Provider configs (`/api/providers/config`, the CLI, desktop and extension); how keys are stored and rotated is a separate hardening step              |
| Discovery and explicit promotion | Discovered providers are listed and become active only when promoted (`/api/providers/discovered`, `/api/providers/promote/{id}`, `promote_provider`) |
| Health and cooldown              | Liveness probes; a provider that fails or hits a limit cools down until a stated time and is skipped                                                  |
| Ladders and quotas               | `ladder` and `quotaThreshold` in `.nexus/policy.json`, daily `budgets` per provider                                                                   |
| Usage                            | `/api/usage`                                                                                                                                          |
| Preview                          | `GET /api/routing` shows the order a task of a role would get right now, changing nothing                                                             |

## How a provider is chosen

Inputs are applied in this order; the first that applies decides, the later ones only break ties or order what is left.

1. **`providerName`** pins the task to that provider. It must exist; otherwise the task is `NO_PROVIDER` and the log says `provider "x" not found`.
2. **`modelId`** keeps only live providers that serve the model (it is their active model or in their model list). `providerHint` (a part of a provider name) picks among those that serve it. If none does, the task is `NO_PROVIDER` and the log names the model; Nexus never substitutes another model.
3. **`role`** orders what is left: routine roles (`linter`, `formatter`, `tester`, …) local providers first, demanding roles (`architect`, `techlead`, `backend`, …) cloud frontier providers first.
4. The project **ladder** for the role, when there is one, orders by rung; then providers over their quota share go last, and cooling ones are skipped.

The order is a function of the task, the policy and the registered providers: the same inputs give the same chain.

A task that cannot run on its first choice (an error, a cooldown) falls back to the next provider of its chain, and the log says so (`[failover: …]`). That includes a pinned task unless the policy forbids it.

## Cost and privacy constraints

Two project policy fields, in `.nexus/policy.json`:

| Field       | Effect                                                                                                                                                                                                |
| ----------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pinStrict` | A task with `providerName` runs only there. If it fails or cools down the task is retried on that provider and then fails; it never moves.                                                            |
| `localOnly` | Every task of the project runs on local providers (Ollama, LM Studio, vLLM and the like). A task that names a cloud provider, or finds no local one, is `NO_PROVIDER` and nothing leaves the machine. |

Cost is limited with the daily `budgets` and `quotaThreshold` of the same file ([token economy](token-economy.md)).

## Guarantees

| ID      | Guarantee                                                                                         | Asserted by                                                                   |
| ------- | ------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| **RT1** | The chain follows the precedence above and is the same on every call with the same inputs.        | `TestRouting_ThePrecedenceIsProviderNameThenModelThenHintThenRole`            |
| **RT2** | A model that no live provider serves gives `NO_PROVIDER` naming the model; no provider is called. | `TestRouting_ACapabilityMismatchNamesTheModelAndNeverFallsBackToAnotherModel` |
| **RT3** | A pinned task may fall back unless `pinStrict` is set; then it never leaves its provider.         | `TestRouting_APinnedProviderMayFallBackUnlessThePolicyForbidsIt`              |
| **RT4** | With `localOnly` no cloud provider is called, including by name.                                  | `TestRouting_LocalOnlyKeepsTheTaskOffCloudProviders`                          |

## Not built

- A per-task cost ceiling. Cost is controlled per project and provider through budgets.
- Choosing by a provider's declared data region. `localOnly` is the privacy control; a provider counts as local by its name (see `isLocalProvider`).
