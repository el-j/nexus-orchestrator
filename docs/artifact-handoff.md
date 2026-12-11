---
layout: default
title: Artifact and context handoff
nav_order: 15
---

# Artifact and context handoff

How a control layer such as Virtual Agency hands source material to Nexus and takes results back, and what it can prove about each step. The mechanism is a **shared workspace**: both sides see the same project directory (named by [workspace ID and relative path](project-identity.md)), and Nexus reads and writes files there. There is no separate artifact store; see "Not built" below.

## What a client can rely on

| Need                           | Mechanism                                                                                                                              |
| ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| Identifiers                    | The task ID; an `Idempotency-Key` for retried submits ([lifecycle](task-lifecycle.md)); the project as workspace ID plus relative path |
| Ordered manifest of the inputs | The `context manifest:` line in the task log                                                                                           |
| Checksums                      | sha256 of every context file as read, and of a captured result                                                                         |
| Bounds                         | A captured result is at most 1 MiB; one ingested document at most 1 MiB; the context budget of the project policy                      |
| Permissions                    | Workspace roots and the API token ([execution policy](execution-policy.md))                                                            |
| Failure signalling             | Task statuses and the typed error codes of the output endpoint                                                                         |

## Inputs: context files

A single-shot or plan task names `contextFiles` (paths relative to the project). Before the model is called, the engine reads each file and writes one line to the task log:

```
context manifest: [{"path":"docs/a.txt","bytes":25,"sha256":"…","delivery":"full"},{"path":"b.go",…}]
```

- The array is in the order of `contextFiles`.
- `bytes` and `sha256` are those of the file **as read**, not of what the model saw, so a client compares them with the copy it holds.
- `delivery` is `full`, or `outline` or `shortened` when the project's `contextBudget` made the engine trim the file. The model is told as well; the client can now see it too.
- A project that must give the model exactly what it sent sets `"contextStrict": true` in `.nexus/policy.json` next to `contextBudget`. A task whose files do not fit then fails with `context does not fit the budget and contextStrict is set` **before** the model is called, and nothing is written.
- A file that is missing or unreadable fails the task with `failed reading context files`; it is never skipped.

Agentic tasks read files on demand through their tools and have no manifest.

## Outputs: the captured result

A task submitted with `captureOutput: true` stores its result durably. `GET /api/tasks/{id}/output` returns the exact UTF-8 content, its byte size and sha256, and survives a restart. Reading it before the task ends, after a failure or cancellation, or when it was not captured is a typed `404` or `409` with a code (`task_not_terminal`, `task_failed`, `task_cancelled`, `output_unavailable`, `output_too_large`). A result over the limit is refused, never truncated; the target file is still written and verified. Details: [API reference](api-reference.md).

For results that are files in the project, the shared workspace is the handoff: the task's `targetFile` is written inside the project and the client reads it from its own mount, comparing against the checksum of the captured result when it asked for one.

## Guarantees

| ID     | Guarantee                                                                                                                          | Asserted by                                                     |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| **H1** | The task log carries a manifest of the context files in the order named, with the exact size and sha256 of each file as read.      | `TestHandoffManifestListsEveryContextFileExactly`               |
| **H2** | A file trimmed to fit `contextBudget` is marked `outline` or `shortened` in the manifest and is still described by the whole file. | `TestHandoffTrimmingIsVisibleInTheManifest`                     |
| **H3** | With `contextStrict`, a file that does not fit fails the task before the model is called; nothing is written.                      | `TestHandoffStrictContextFailsInsteadOfTrimming`                |
| **H4** | A context file that cannot be read fails the task visibly.                                                                         | `TestHandoffMissingContextFileFailsTheTask`                     |
| **H5** | A captured result is exact, durable across a restart, and carries its size and sha256.                                             | `TestDaemonPersistsExactOptInOutputAcrossRestart`               |
| **H6** | The result size limit counts UTF-8 bytes and is signalled, never truncated.                                                        | `TestDaemonCapturedOutputLimitCountsUTF8BytesWithoutTruncation` |
| **H7** | Reading a result that does not exist or is not final gives a typed error, and unsupported capture modes are refused at submit.     | `TestDaemonOutputErrorsAndUnsupportedCaptureModes`              |

Unit tests for the manifest and the strict mode are in `internal/core/services/context_manifest_test.go`.

## Not built

- **A dedicated artifact store.** Files travel through the shared workspace. Build a store when the control layer and Nexus cannot share a directory (separate hosts without a network file system). It would need upload and download with the same manifest and checksum rules; until then the workspace identity and probe of [project identity](project-identity.md) decide whether a mount is shared.
- **A manifest for results that are several files.** A task with a `targetFile` writes one file; an agentic task writes many and reports them only in its log.
- **A persisted manifest field.** The manifest is a log line with a fixed prefix and JSON body; a structured task field can replace it without changing the line.
