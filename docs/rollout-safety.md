---
layout: default
title: Rollout safety and rollback
nav_order: 25
---

# Rollout safety and rollback

How to upgrade without a way back never being there, and how to go back without losing what the daemon already accepted.

## Previous releases stay available

- Every stable release is a GitHub release with its own tag (`vX.Y.Z`) and attached builds. Nothing in the release flow deletes an older one; **do not delete releases or tags**, they are your rollback targets.
- Container images are tagged `X.Y.Z`, `X.Y` and `X` ([`docker.yml`](https://github.com/el-j/nexus-orchestrator/blob/develop/.github/workflows/docker.yml)). Pin the full `X.Y.Z` in production, never `latest`, so a rollback is a one-line change.
- A release whose assets are missing can be rebuilt from its tag with the Publish workflow ([releasing](releasing.md#rebuilding-a-release)).

## Before you upgrade

1. `nexus db backup <file>` ([backup and restore](backup-restore.md)), then `nexus db verify <file>`.
2. Note the version you run (`nexus capabilities`) and keep its binary or image.
3. Read the changelog for **behaviour changes** and the [compatibility policy](compatibility-policy.md) for what a minor release may change.

## Rolling back

Going back means the old binary or image **and** the database as it was when you took the backup. Migrations only add, but a newer database is not promised to work with an older daemon, so restore the backup instead of hoping.

1. **Stop accepting work.** Point clients away, or stop the daemon. Tasks accepted after the backup are not in it; `nexus ops` shows the backlog you are about to lose, and a client can resubmit them.
2. Stop the daemon.
3. `nexus db restore <backup> --yes`. The database it replaces is kept as `<name>.pre-restore-<time>`.
4. Start the old version.
5. Check `nexus ops` (ready, and the backlog you expect).

What the drill shows (guarantee RB1): a task accepted before the backup is there after the rollback; a client that retries its submit with the same `Idempotency-Key` gets the **original task back, not a duplicate**; a task accepted after the backup is gone. A task that was running when the daemon stopped is put back in the queue when the daemon starts.

To undo the rollback, restore the `.pre-restore-` file the same way.

## Guarantees

| ID      | Guarantee                                                                                                                                                                    | Asserted by                                          |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- |
| **RB1** | The rollback drill, run against real daemons, keeps what was accepted before the backup, answers keyed retries with the original task, and drops what was accepted after it. | `TestRollbackDrillKeepsAcceptedTasksAndKeyedRetries` |

## Not built

- A version-compatibility check that refuses to start an old daemon on a newer database. Restore the backup.
- Automatic backup before an upgrade; take it yourself, or script `nexus db backup` into your deploy.
- Rolling back the desktop app, extension or action: install the earlier release of each. They talk to the daemon over the versioned contract.
