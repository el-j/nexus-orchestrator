---
layout: default
title: Execution policy
nav_order: 12
---

# Execution policy

What a task is allowed to touch, which commands it may run, and how much it may use. Everything a task carries is **untrusted input**: its instruction, its file names, its verification command, the files and knowledge entries put in front of the model, and what the model answers. The daemon enforces the limits below on its own; nothing here depends on the model behaving. Each numbered guarantee is asserted by a test that tries to get past it (`internal/e2e/execution_policy_test.go` and the unit tests it points to), and `internal/docscheck` fails when a guarantee has no test.

## The policy at a glance

| Area                                   | Default                                                      | Tighten with                                                        | Enforced by          |
| -------------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------- | -------------------- |
| Where a project may be                 | anywhere the daemon user can write (loopback-only daemon)    | `NEXUS_WORKSPACE_ROOTS`                                             | P4                   |
| Where an agent may read and write      | the task's project directory, symlinks that leave it refused | confinement follows the roots                                       | P2                   |
| Which commands a task may run          | any shell command line                                       | `NEXUS_VERIFY_ALLOW`                                                | P1                   |
| How long a command runs                | 2 minutes                                                    | fixed                                                               | verification timeout |
| How many model calls an agent may make | `maxAgentTurns` (8 by default)                               | at most 25, whatever the task asks                                  | P3                   |
| How many self-corrections              | `maxCorrectionTurns`                                         | per task                                                            | task field           |
| How many tokens                        | unlimited                                                    | `budgets`, `contextBudget`, `historyBudget` in `.nexus/policy.json` | routing              |
| How many tasks wait                    | queue cap                                                    | fixed                                                               | `429`                |

The defaults suit one person on one machine, where the daemon listens on `127.0.0.1` and everyone who can reach it is trusted. **Whoever can submit a task can run a shell command in any project the daemon may write to**, because a verification command is a shell line. Before you let anything less trusted submit tasks (a remote client, a shared machine, an agency control layer): set `NEXUS_WORKSPACE_ROOTS` and `NEXUS_VERIFY_ALLOW`, and set the API token (`NEXUS_API_TOKEN`).

## Roots

`NEXUS_WORKSPACE_ROOTS` is an OS path-list of absolute directories. With it set, a task is refused with `403` before it is stored when its project is outside the roots, or when its `targetFile` or a context file leaves the project, by `..`, an absolute path or a symlink. The file writer opens the project through a confined handle, so the check holds when a path changes after it was checked.

The `403` for a project path names what was refused and what would be accepted: `{"error":"workspace path not allowed","path":"/data/x","roots":["/workspace"]}`. The check applies to every call that carries a project path, including `POST /api/ai-sessions`, so a client whose working directory is outside the roots is refused when it registers a session, and one daemon can accept one client's paths and refuse another's.

| ID     | Guarantee                                                                                                                                                                        | Asserted by                                   |
| ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| **P4** | With roots set, a project outside them, a `..` project, an escaping target file and an escaping context file are all refused with `403`, and no task is stored.                  | `TestPolicyRootsRefuseTasksOutsideThem`       |
| **P2** | An agent whose model asks to write through `../`, an absolute path or a symlink that leaves the project is refused; nothing outside the project changes and the task still ends. | `TestPolicyAgentCannotWriteOutsideTheProject` |

## Command scope

A verification command (from the task, or `verify` in `.nexus/policy.json`) runs as `sh -c` in the project directory. It is **not** a sandbox: an allowed program can still do what that program does.

`NEXUS_VERIFY_ALLOW` is a comma-separated list of program names, for example `go,npm,make`. With it set:

- the command must be one plain command line: no `;`, `&`, `|`, `<`, `>`, backtick, `$`, backslash or line break;
- its first word, as written, must be on the list. `./go`, `/usr/bin/go`, `X=1 go` and `sh -c '...'` are not `go`.

A refused command is not run. Its output says `command not allowed: <why>`, the check counts as failed, the task asks the model to correct itself within `maxCorrectionTurns` and then ends `FAILED`. Unset or empty means no restriction. The allow-list is part of the daemon's configuration, so a task cannot change it.

| ID     | Guarantee                                                                                                                                                                                                                                            | Asserted by                                     |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------- |
| **P1** | With an allow-list, a command that is not one allowed program (another program, `;`, `$(...)`, backticks, a redirection, a path, an assignment, `sh -c`, a second line) never reaches the shell and the task ends `FAILED`; an allowed command runs. | `TestPolicyCommandScopeRefusesWhatIsNotAllowed` |

## Budgets

| ID     | Guarantee                                                                                                                   | Asserted by                           |
| ------ | --------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- |
| **P3** | An agent that never finishes stops at 25 model calls at the most, whatever `maxAgentTurns` it asks for, and the task fails. | `TestPolicyAgentStopsAtItsTurnBudget` |

Other limits, each covered by its own unit tests: a command runs for at most two minutes; at most 8 tool calls are executed per model reply; tool observations are truncated; the queue refuses new tasks beyond its cap; a provider's daily token `budgets` skip it until midnight.

## What is not enforced

- A verification command can do anything its program can do. Choose the allow-list with that in mind (`go` can run any test code in the project).
- File size limits and tests-first (`.nexus/policy.json`) bind agentic writes only, not tasks with a `targetFile`.
- There is no limit on CPU, memory or disk of a command, and no network isolation. Run the daemon in a container or under a restricted user when that matters.
- Retrieved knowledge and project files are shown to the model as data. A model that is talked into asking for something outside the policy is refused by the rules above; the policy does not stop it from writing wrong code inside the project.
