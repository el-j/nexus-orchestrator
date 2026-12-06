---
layout: default
title: Task lifecycle and retry safety
nav_order: 11
---

# Task lifecycle and retry safety

What happens to a task from the moment it is created until it ends, which calls may run a check or write a file, which calls are safe to repeat when the answer was lost, and what the event stream promises. A client in another process (Virtual Agency, a script, an agent) can build on every numbered guarantee here: each one is asserted by a test, and `internal/docscheck` fails when a guarantee has no test or a test names a guarantee that is not on this page.

## States

| State                    | Meaning                                                             | Leaves by                                                                                                                        |
| ------------------------ | ------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DRAFT`, `BACKLOG`       | Stored, not run.                                                    | `POST …/promote` → `QUEUED`; `PUT` between the two; cancel; an agent session may claim it                                        |
| `QUEUED`                 | Waiting for the worker.                                             | the worker takes it → `PROCESSING`; cancel; an agent session may claim it                                                        |
| `PROCESSING`             | Run by the daemon's engine, or claimed by an agent session.         | `COMPLETED`, `FAILED`, `CANCELLED`, `TOO_LARGE`, `NO_PROVIDER`, `WAITING`; back to `QUEUED` for a retry, a shutdown or a restart |
| `WAITING`                | Every provider is cooling down; held until `waitUntil`.             | `QUEUED` by itself at the reset time; cancel                                                                                     |
| `COMPLETED`, `TOO_LARGE` | Terminal.                                                           | nothing                                                                                                                          |
| `FAILED`, `CANCELLED`    | Terminal, but may be queued again on purpose.                       | `POST …/promote` → `QUEUED`                                                                                                      |
| `NO_PROVIDER`            | The engine found no provider. Parked: the daemon does not retry it. | cancel; an agent session may claim it                                                                                            |

## Operations

| Call                             | Effect                                    | Writes files                   | Runs the check | Repeat after a lost answer                  |
| -------------------------------- | ----------------------------------------- | ------------------------------ | -------------- | ------------------------------------------- |
| `POST /api/tasks`                | creates a `QUEUED` task                   | later, when the engine runs it | later          | **only with an `Idempotency-Key`** (R1, I1) |
| `POST /api/tasks/draft`          | creates a `DRAFT`                         | no                             | no             | **creates another draft** (R1)              |
| `PUT /api/tasks/{id}`            | edits a draft or backlog task             | no                             | no             | safe; each call announces a status event    |
| `POST /api/tasks/{id}/promote`   | `QUEUED`                                  | later                          | later          | with a key safe (I2); without, `409` (R2)   |
| `DELETE /api/tasks/{id}`         | cancels                                   | no                             | stops it       | safe (R3)                                   |
| `POST /api/tasks/{id}/claim`     | an agent session takes the task           | no, the agent does             | no             | safe for the session that holds it (R4)     |
| `PUT /api/tasks/{id}/status`     | the agent reports `COMPLETED` or `FAILED` | no                             | no             | safe when it repeats the same outcome (R5)  |
| `POST /api/tasks/{id}/heartbeat` | keeps a claimed task alive                | no                             | no             | safe                                        |
| `GET` calls                      | read                                      | no                             | no             | safe                                        |

What the **engine** writes when it runs a task: a task with a `targetFile` writes that one file inside the project, replacing its content; an agentic task (`agentic: true`) edits files and runs commands in the project through its tools, within the turn limit. A `verificationCommand` runs in the project directory after the write. What an **agent session** does to the project is outside the daemon's control.

## Guarantees

### Creating and promoting

| ID     | Guarantee                                                                                            | Asserted by                                                 |
| ------ | ---------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| **L1** | A submit that answered is stored: the task can be read at once with what was sent.                   | `TestLifecycleASubmitThatAnsweredIsReadableAtOnce`          |
| **L2** | A `DRAFT` or `BACKLOG` task is never run by the daemon, even when a provider could run it.           | `TestLifecycleDraftsAndBacklogTasksNeverRunOnTheirOwn`      |
| **L3** | Promotion accepts a draft, backlog, failed or cancelled task. Any other state is refused with `409`. | `TestLifecyclePromotionAcceptsOnlyTheStatesThatMayBeQueued` |

### Running

| ID      | Guarantee                                                                                                                                                                                                                | Asserted by                                                          |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| **L4**  | The target file is written before the check runs, and is left as it is when the check fails or the task is cancelled afterwards. There is no rollback.                                                                   | `TestLifecycleFailedVerificationLeavesTheFileAndNeverCompletes`      |
| **L5**  | With a `verificationCommand`, a task is `COMPLETED` only when the check passed.                                                                                                                                          | `TestLifecycleFailedVerificationLeavesTheFileAndNeverCompletes`      |
| **L6**  | Cancelling a task that is not running takes effect before the call answers. Cancelling the running task is **accepted** (`204`) first; the generation is then aborted, the task ends `CANCELLED` and no file is written. | `TestLifecycleCancellationIsAcceptedFirstAndTheRunningTaskIsStopped` |
| **L7**  | A terminal task stays terminal. Cancelling or promoting a `COMPLETED` task is refused with `409`.                                                                                                                        | `TestLifecyclePromotionAcceptsOnlyTheStatesThatMayBeQueued`          |
| **L8**  | A task that is `PROCESSING` without a run in the daemon and without a heartbeat for five minutes is failed by the watchdog.                                                                                              | `TestWatchdog_FailsStaleProcessingTaskAndBroadcastsOnce`             |
| **L9**  | A task whose provider calls fail is retried up to three times, then `FAILED`. `retryCount` says how often.                                                                                                               | `TestRetryLimit`                                                     |
| **L10** | A task that was `PROCESSING` when the daemon stopped or crashed is queued again when it starts.                                                                                                                          | `TestRecoverStuckTasks_RequeuesProcessingTasksOnStartup`             |

Time limits: the check runs with a limit of two minutes; a self-correction after a failed check is tried twice unless `maxCorrectionTurns` says otherwise; an agentic task stops after `maxAgentTurns` (8, at most 25); `wait_for_task` returns after `timeoutSeconds` (300, at most 3600) with `"timedOut": true`.

### Repeating a call

A client that lost an answer must not guess. Use a key, or read the task (`GET /api/tasks/{id}`), which is always the truth.

| ID     | Guarantee                                                                                                                                                                                                                                     | Asserted by                                                              |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| **R1** | Without an `Idempotency-Key`, repeating a submit or a draft creates another task.                                                                                                                                                             | `TestLifecycleUnkeyedRepeatsCreateNewTasksAndRepeatedPromotionIsRefused` |
| **R2** | Repeating a promotion without a key is refused with `409`; read the task to see that it was queued.                                                                                                                                           | `TestLifecycleUnkeyedRepeatsCreateNewTasksAndRepeatedPromotionIsRefused` |
| **R3** | Cancelling a cancelled task answers `204` like the first call, with no second event.                                                                                                                                                          | `TestLifecycleRepeatedAgentCallsGiveTheFirstAnswer`                      |
| **R4** | The session that holds a claim can repeat it and gets the claim back; it is announced and recorded once. Another session is refused.                                                                                                          | `TestLifecycleRepeatedAgentCallsGiveTheFirstAnswer`                      |
| **R5** | The owner repeating the same outcome gets the task back with the first report's logs. A different outcome for a finished task is refused.                                                                                                     | `TestLifecycleRepeatedAgentCallsGiveTheFirstAnswer`                      |
| **I1** | With an `Idempotency-Key`, a repeated submit returns the first task (`200`, same `task_id`); the same key with a different request is `409`. Keys are daemon-wide, survive a restart and expire after `NEXUS_IDEMPOTENCY_RETENTION` (7 days). | `TestIdempotencyRESTSubmitLookupAndRestart` and the two tests beside it  |
| **I2** | A keyed promotion replays its first result, also when it races with itself.                                                                                                                                                                   | `TestIdempotencyMCPSubmitAndConcurrentPromotion`                         |

### Failures

Proved against the real daemon binary, killed with SIGKILL so it has no chance to clean up.

| ID     | Guarantee                                                                                                                                                              | Asserted by                                                     |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| **F1** | A task that was running when the daemon was killed is queued again and run once more. The crash never completes it, and its check runs exactly once after the restart. | `TestFailureKilledWhileRunningTheTaskRunsAgainAndCompletesOnce` |
| **F2** | A keyed submit whose answer was lost with the process returns the first task after the restart (`200`, same `task_id`); only one task exists.                          | `TestFailureLostAnswerAcrossAKillIsAnsweredByTheKey`            |
| **F3** | A subscriber that was cut off, even by a killed daemon, reconnects with `Last-Event-ID` and gets every status event it missed, once and in order.                      | `TestFailureEventStreamResumesAfterADisconnectAndAKill`         |
| **F4** | A task cancelled before a kill is not run again after the restart: no file, never `COMPLETED`.                                                                         | `TestFailureCancelledTaskStaysCancelledAcrossAKill`             |

### Events

The stream is `GET /api/events` (server-sent events). See [streaming](streaming.md) for the frames.

| ID     | Guarantee                                                                                                                    | Asserted by                                                                             |
| ------ | ---------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| **E1** | Every status event has a number; numbers only grow, in the order the changes were committed.                                 | `TestEventsReplayUsesCursorAndPreservesOrderedStatusIDs`                                |
| **E2** | `?since=N` or `Last-Event-ID: N` replays the retained events after N in order, then goes live; the header wins over `since`. | `TestEventsReplayUsesCursorAndPreservesOrderedStatusIDs`                                |
| **E3** | A cursor older than the retained history yields a `replay-gap` event with `since`, `oldestId` and `latestId`.                | `TestEventsReplayGapAndLatestCursorEndpoint`                                            |
| **E4** | A repeated call that changed nothing (R3, R4, R5) announces nothing, so a repeat never produces a second event.              | `TestCancelTask_RepeatOnACancelledTaskIsAnAnswerNotAnError` and the two tests beside it |
| **E5** | `task.chunk` and `task.restart` are live only: unnumbered, lossy, never the result.                                          | `TestDaemonStreamsAReplyWhileTheModelIsStillWriting`                                    |

Delivery is **at least once**. A client keeps the last number it processed, ignores numbers it has seen, and treats every event as a hint to read the task. After a disconnect, a gap, or a restart of the client: reconnect with `Last-Event-ID`; on a `replay-gap`, read every task it cares about; events may arrive out of order between different tasks, never for the same task.

## Limits to know about

These are the places where the daemon does less than a client might assume. They are stated so a client can plan for them; the failure-injection guarantees F1 to F4 prove the behaviour at the crash points.

1. **A crash can run a task twice** (L10). The task was `PROCESSING`, so it is queued again: the target file is written again, the check runs again, an agentic task repeats its edits and commands. Make verification commands and agentic work safe to repeat. A task an agent session had claimed is queued again too, so the daemon and the agent can both work on it.
2. **Accepted is not stopped** (L6). `204` on a running task means the cancel was accepted. If the task had finished its work at that moment it ends `COMPLETED` or `FAILED` instead. Read the task for the outcome.
3. **Cancelling an agent's task does not stop the agent.** The task is taken off the board; the agent keeps running until it notices.
4. **Files are never rolled back** (L4). A cancelled or failed task leaves what it wrote.
5. **`NO_PROVIDER` is not retried.** Start a provider and promote a copy, or let an agent claim it.
6. **Without a key there is no deduplication** (R1).
