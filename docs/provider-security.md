---
layout: default
title: Provider credentials and admin access
nav_order: 18
---

# Provider credentials and admin access

What Nexus does with provider API keys, who may change providers, and what it does not yet do. Routing itself is in [provider routing](provider-routing.md).

## What is guaranteed

| Surface               | Behaviour                                                                                                                                                                                                                                                                                                                                                                     |
| --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Reads                 | Every REST and MCP read of a provider configuration shows the key masked (`****` and its last four characters). The key is never returned.                                                                                                                                                                                                                                    |
| Updates               | Sending the masked value back, or leaving the key out, keeps the stored key. A new value replaces it.                                                                                                                                                                                                                                                                         |
| Errors and logs       | Text from an upstream provider is scrubbed before it reaches a task log, the daemon log, a cooldown reason or an error: stored keys wherever they occur, bearer and basic tokens, `Authorization` and `x-api-key` values, `key=` in URLs, JSON key fields and vendor key prefixes (`sk-`, `ghp_`, …). The type of the error is kept, so rate limits and cooldowns still work. |
| Streaming             | Streamed and non-streamed calls share the same scrubbing.                                                                                                                                                                                                                                                                                                                     |
| Rotation and rollback | Rotation is an update with the new key; the previous key sent again is the rollback. A bad key fails the next task visibly (`401`, scrubbed) and does not damage the stored one.                                                                                                                                                                                              |
| Admin access          | With `NEXUS_API_TOKEN` every `/api/*` provider operation needs the token; with `NEXUS_MCP_TOKEN` every MCP call does. Without a token the endpoint is open, as before.                                                                                                                                                                                                        |

## Guarantees

| ID       | Guarantee                                                                                                                                                 | Asserted by                                                       |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| **SEC1** | A key never appears in any read, task log, error or the daemon log, even when the upstream echoes it back; a masked value sent back keeps the stored key. | `TestSecretsNeverAppearInReadsLogsOrErrors`                       |
| **SEC2** | An update without a key keeps the stored one, and a bad rotation can be rolled back.                                                                      | `TestSecretsAnUpdateWithoutAKeyKeepsItAndRotationCanBeRolledBack` |
| **SEC3** | With the tokens set, provider operations on REST and MCP refuse callers without them, and a caller with them still never receives the key.                | `TestSecretsProviderAdminOperationsNeedTheToken`                  |

Unit tests of the scrubbing are in `internal/core/services/secret_redaction_test.go`.

## Fixed with this page

- An update that left the key out **erased** the stored key over REST (MCP already kept it); the handler comment said it kept it. It now keeps it; an explicit empty `apiKey` still clears it (SEC2).
- A provider that echoed the refused `Authorization` header put the token into the task log. It is scrubbed now (SEC1).

## Not built

- **Encryption at rest.** Keys are stored in the daemon database as text. Protect the file system permissions of the database; an encrypted store needs a key-management decision.
- **Import and export of provider configurations.** There is none, so there is no export that could leak a key. If it is added it must carry masked keys or none.
- **Separate admin and agent credentials.** One API token and one MCP token each grant everything on their endpoint, including provider changes. An agent given the MCP token can administer providers. Scoped access belongs to the authentication work (TASK-708/709).
- **Conflict detection for concurrent edits.** Two writers to one configuration last-write-win.
- **Scrubbing of every internal LLM call.** The task execution paths (single-shot, agentic, correction, streaming) are scrubbed; the advisor, playbook and automode planning calls log their errors as the provider gave them.
