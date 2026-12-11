---
layout: default
title: Backup, restore and migration
nav_order: 23
---

# Backup, restore and migration

The daemon keeps the task store and the project brain in **one SQLite file** (`NEXUS_DB_PATH`, default `~/.nexus/nexus.db`). Provider keys are in it too, so a backup is as sensitive as the database.

## Commands

```sh
nexus db backup  ~/backups/nexus-2026-12-07.db   # the daemon may be running
nexus db verify  ~/backups/nexus-2026-12-07.db   # intact? how many tasks? sha256
nexus db restore ~/backups/nexus-2026-12-07.db --yes   # stop the daemon first
```

All three act on the file, not through the daemon, and take `--db <file>` to name another database.

| Step      | What it does                                                                                                                                                                                                                                                                                  |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backup`  | Takes a consistent snapshot with `VACUUM INTO`, including what is still in the write-ahead log, checks it (SQLite integrity check, the task table is there), makes it private (`0600`) and moves it into place. It never overwrites an existing file and leaves nothing behind when it fails. |
| `verify`  | Reads a file without changing it and reports intact or damaged, the task count and the sha256. Use it before relying on a backup.                                                                                                                                                             |
| `restore` | Verifies the backup, refuses when another process has the database open, **keeps the database it replaces** as `<name>.pre-restore-<time>`, writes the backup through a temporary file and checks the result. If anything fails after the swap, the old database is put back byte for byte.   |

To undo a restore, restore the `.pre-restore-` file the command printed. Two restores in the same second get distinct names; a rollback copy is never overwritten.

## Migration and rollback

The daemon migrates the schema when it starts, and migrations only **add** (tables, columns). Consequences:

- A backup from an older version restores into a newer daemon, which then migrates it forward.
- A database that a newer daemon has migrated can be read by an older one in most cases, but this is not promised. Before upgrading, take a backup and keep the old binary or image ([rollout safety](rollout-safety.md)); rolling back is then the old binary plus `nexus db restore` of that backup.
- Nothing destructive runs without a way back: take `nexus db backup` before a knowledge purge, a refresh, a re-index or any change to stored credentials. Those operations do not make the backup for you.

## Do not put the database on a network file system

SQLite's locking does not work reliably over NFS, SMB or similar, and two processes writing one file through a network mount can corrupt it. Keep `NEXUS_DB_PATH` on a local disk and let one daemon own it. If two services need the same data, give them each their own daemon, or talk to one daemon over HTTP.

## Guarantees

| ID      | Guarantee                                                                                                         | Asserted by                                                           |
| ------- | ----------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| **BK1** | A backup of a running database holds every committed row, verifies, is private, and is never overwritten.         | `TestBackup_ACopyOfARunningDatabaseHoldsEveryCommittedRowAndVerifies` |
| **BK2** | A restore replaces the database and keeps the old one as a rollback copy that can itself be restored.             | `TestRestore_ReplacesTheDatabaseAndKeepsTheOldOneAsARollbackCopy`     |
| **BK3** | A bad backup or a database open elsewhere is refused and nothing changes.                                         | `TestRestore_RefusesABadBackupAndAnInUseDatabaseAndChangesNothing`    |
| **BK4** | A backup of a running daemon, restored after it stops, gives a daemon with exactly the backed-up tasks and brain. | `TestBackupOfARunningDaemonRestoresIntoANewOne`                       |

Fault-injection tests (`internal/adapters/outbound/dbbackup/faults_test.go`) fail each file operation in turn and check that the original database is back byte for byte.

## Not built

- Scheduled or automatic backups; use cron or your platform's scheduler around `nexus db backup`.
- Encrypting a backup. Protect the file and its directory.
- A backup and restore over REST or MCP, or in the desktop app and extension: restoring needs the daemon stopped, so it cannot be a daemon call.
- Detecting a network file system automatically.
