---
layout: default
title: Project identity
nav_order: 13
---

# Project identity

A project is a directory, and the daemon, the person's editor and an agency control layer may all see that directory at different paths: `/Users/ann/work/site`, `/workspace/site`, `/mnt/agency/site`. A client that sends its own path to the daemon addresses a project the daemon cannot find, or worse, a different one.

## The identity of a project

With `NEXUS_WORKSPACE_ROOTS` set, a project is identified by **the workspace ID plus the path relative to that workspace**. Both are the same for every client, whatever its mount path:

- the workspace ID is stable for the configured root (`GET /api/workspaces`);
- the relative path (`agency/site`, or `.` for the root) does not change with the mount.

The daemon resolves that pair to its own absolute path, which is what it stores. Tasks, knowledge, sessions, usage and the policy are all keyed by that path, so two clients that name the project by ID and relative path, or one by ID and one by the daemon-side path, work on one project.

Where to send it:

| Surface     | How                                                                                                                                                                         |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| REST, body  | `workspaceId` next to a relative `projectPath` in the JSON body (tasks, drafts, knowledge, ingest, init, sessions, policy writes, and every other call with a project path) |
| REST, query | `workspaceId` next to a relative `projectPath` (or `project`) in the query string of every read                                                                             |
| MCP         | `workspaceId` next to a relative `projectPath` in the tool arguments of every tool that takes a project                                                                     |

Without `workspaceId`, `projectPath` is the daemon-side absolute path, as before. A `workspaceId` without configured roots is refused with `400`.

## Guarantees

| ID      | Guarantee                                                                                                                                                                                                                  | Asserted by                                                    |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| **ID1** | A client that names a project by workspace ID and relative path, and one that names it by the daemon-side path, read and write the same tasks and the same knowledge.                                                      | `TestIdentityTwoClientsWithDifferentMountPathsShareOneProject` |
| **ID2** | A path the daemon is not configured for is refused with `403` however it is named: an unknown workspace ID, a relative path that leaves the workspace, an absolute path outside it, or a relative path without an ID.      | `TestIdentityUnauthorisedPathsAreRefused`                      |
| **S1**  | Two projects with near-identical knowledge never see each other's content through search, context, focused context, file map, list, export, onboarding or status; deleting one project's knowledge leaves the other whole. | `TestIsolationSimilarProjectsNeverSeeEachOthersKnowledge`      |
| **S2**  | A project's task reads never list another project's tasks.                                                                                                                                                                 | `TestIsolationTasksAreNeverListedUnderAnotherProject`          |

## Limits

- Identity is the resolved path. Moving or renaming the directory on the daemon's disk makes it a different project; the history stays under the old path. Changing the workspace root moves every project's identity with it.
- A workspace ID is not a secret and not an authorization token. Who may reach the daemon at all is the job of `NEXUS_API_TOKEN`; scoped access per project and per client is planned separately.
- Responses show the daemon-side path. A client that needs its own path prefixes the relative path with its mount.
