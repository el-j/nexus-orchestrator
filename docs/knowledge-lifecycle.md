---
layout: default
title: Knowledge lifecycle
nav_order: 14
---

# Knowledge lifecycle

What the brain keeps about a project, where each entry came from, how to see that it is still true, and how to take it out or take it away. Search stays BM25 (SQLite FTS5) unless an embedding provider is configured; that is reported, not assumed.

## Provenance

Every entry carries a `source`:

| Source          | Meaning                                                                                                                     |
| --------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `file:<path>`   | Read from a file in the project, `<path>` relative to the project (`file:CLAUDE.md`, `file:docs/api.md`). Can be refreshed. |
| `upload:<name>` | Content a client sent (a file picked in a browser). Cannot be refreshed: there is no path to read again.                    |
| _(none)_        | A hand-written entry, from an agent or a person. Cannot be refreshed.                                                       |

The export adds a sha256 `contentHash` of each entry's content, so two copies can be compared without reading them.

## Operations

All three exist on REST, MCP, the CLI, the desktop app, the frontend client and the extension client (the surface matrix checks that).

| Operation                               | REST                              | MCP                 | CLI                   |
| --------------------------------------- | --------------------------------- | ------------------- | --------------------- |
| Export a project's knowledge            | `GET /api/brain/export`           | `export_knowledge`  | `nexus brain export`  |
| Delete by filter, or everything         | `POST /api/brain/knowledge/purge` | `purge_knowledge`   | `nexus brain purge`   |
| Refresh from the source files, or check | `POST /api/brain/refresh`         | `refresh_knowledge` | `nexus brain refresh` |

- **Retention** is explicit, not automatic: `purge` with `olderThanDays` removes entries not updated for that long, optionally of one `kind` or `source`. Nothing is deleted behind your back.
- **Diagnostics** are `refresh` with `dryRun`: per source `unchanged`, `changed`, `missing`, `failed` or `not-refreshable`, with the counts of sections added, updated and removed, plus `problems`, `hybridSearch` and `embeddedEntries`. A refresh that finds a missing or unreadable file says so; it never hides it.
- **Project access** is the project identity of [project identity](project-identity.md): a path outside the workspace roots is refused with `403` on all three.

## Guarantees

| ID     | Guarantee                                                                                                                                                                                  | Asserted by                                            |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ |
| **K1** | The export lists every entry of the project and no entry of another, each with its source and a content hash that matches the content.                                                     | `TestKnowledgeLifecycleExportsWithProvenance`          |
| **K2** | A dry-run refresh reports changed, missing and unchanged sources and changes nothing; the same refresh applied makes the entries match the file, and a second refresh finds nothing to do. | `TestKnowledgeLifecycleRefreshReportsThenApplies`      |
| **K3** | A purge deletes exactly what its filters select; a purge with no filter, or `all` together with a filter, is refused with `400` and deletes nothing.                                       | `TestKnowledgeLifecyclePurgeDeletesOnlyWhatIsSelected` |
| **K4** | A source outside the project is never read: its refresh fails visibly, and a project outside the workspace roots is refused with `403`.                                                    | `TestKnowledgeLifecycleStaysInsideTheProject`          |

## Limits

- A refresh compares sections by kind and heading. A section whose heading changes counts as one removed and one added.
- A refresh does not look for new files; `nexus brain init` ingests those. It also keeps the entries of a file that is gone: remove them with `purge --source file:<path>`.
- An export is not an import. Entries are plain data and carry the hashes needed to compare, but there is no import operation yet.
- Embeddings are derived data, not exported; the importing side rebuilds them.
