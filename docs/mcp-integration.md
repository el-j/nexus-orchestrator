---
layout: default
title: MCP Integration
nav_order: 5
---

# MCP Integration

{: .no_toc }

## Table of contents

{: .no_toc .text-delta }

1. TOC
   {:toc}

---

## What is MCP?

The [Model Context Protocol](https://modelcontextprotocol.io/) (MCP) is an open standard for connecting AI assistants to external tools and data sources. nexusOrchestrator implements an MCP server using JSON-RPC 2.0, making it compatible with Claude Desktop and any MCP-aware client.

## Claude Desktop Setup

Add the following to your Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`

**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "nexusOrchestrator": {
      "url": "http://localhost:63988/mcp"
    }
  }
}
```

Restart Claude Desktop after editing the configuration. The nexusOrchestrator tools will appear in Claude's tool palette.

{: .note }
Make sure the nexus-daemon is running before starting Claude Desktop.

## VS Code Setup

Add the following to your VS Code MCP configuration file:

**macOS/Linux**: `~/Library/Application Support/Code/User/mcp.json`  
**Windows**: `%APPDATA%\Code\User\mcp.json`

```json
{
  "servers": {
    "Nexus Orchestrator": {
      "type": "http",
      "url": "http://127.0.0.1:63988/mcp"
    }
  }
}
```

{: .important }
Use `"type": "http"` (Streamable HTTP), **not** `"type": "sse"`. The SSE transport holds a session in memory; a daemon restart invalidates it, causing `400` errors and `"terminated / Failed to parse message"` noise in the VS Code output panel. Streamable HTTP is stateless and reconnects cleanly every time.

Reload the VS Code window after saving the configuration.

## Available Tools

### Tasks (16)

| Tool                   | Description                                                                                                              |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `submit_task`          | Submit a task; optional `idempotencyKey` makes retries safe; `captureOutput: true` opts in to durable single-shot output |
| `get_task_by_key`      | Resolve a submit or promotion outcome with `idempotencyKey` while the key is retained                                    |
| `get_task`             | Retrieve task status and operational logs; it does not include captured result content                                   |
| `get_task_output`      | Read output metadata; explicitly request content with `includeContent: true` and a bounded `maxBytes`                    |
| `wait_for_task`        | Wait until a task has finished and return it; streams the reply as progress notifications when asked (`id`)              |
| `get_missions`         | Live progress of the tasks being worked on now (provider and why, turn, step, verification, output tail)                 |
| `get_queue`            | List all pending (QUEUED or PROCESSING) tasks (supports `compact` view and `limit`)                                      |
| `get_all_tasks`        | Return every task regardless of status (supports `compact` view and `limit`)                                             |
| `cancel_task`          | Cancel a pending task before it is processed (`id`)                                                                      |
| `update_task`          | Update mutable fields on an existing task (instruction, priority, provider, tags, status)                                |
| `create_draft`         | Create a draft idea for a project without entering the execution queue                                                   |
| `get_backlog`          | List draft and backlog items for a project, ordered by priority (supports `compact` view and `limit`)                    |
| `promote_task`         | Promote a draft or backlog task (`id`); optional `idempotencyKey` makes retries safe                                     |
| `claim_task`           | Claim a QUEUED task for execution by an external AI session                                                              |
| `update_task_status`   | Report task completion or failure from the executing AI session                                                          |
| `heartbeat_task`       | Keep a PROCESSING task alive (prevents watchdog from marking it failed)                                                  |
| `terminate_ai_session` | Terminate an external AI agent session (SIGTERM or SIGKILL)                                                              |

### Workspaces (1)

| Tool              | Description                                |
| ----------------- | ------------------------------------------ |
| `list_workspaces` | List daemon roots and stable workspace IDs |

### AI Sessions (6)

| Tool                          | Description                                                                           |
| ----------------------------- | ------------------------------------------------------------------------------------- |
| `register_session`            | Announce external AI agent session for visualization and orchestration                |
| `get_ai_sessions`             | Return all external AI agent sessions registered with this daemon                     |
| `deregister_ai_session`       | Soft-disconnect an AI agent session without killing process                           |
| `heartbeat_ai_session`        | Refresh last-activity timestamp of an AI session to keep it alive                     |
| `set_ai_session_preference`   | Choose the provider and model that do an AI session's work (empty provider clears it) |
| `purge_disconnected_sessions` | Delete all disconnected AI sessions inactive for > 2 hours                            |

### Providers (7)

| Tool                     | Description                                                      |
| ------------------------ | ---------------------------------------------------------------- |
| `get_providers`          | List all registered LLM providers and their liveness status      |
| `discover_providers`     | Scan the local system for installed AI providers/agents          |
| `promote_provider`       | Promote a discovered provider to an active LLM backend           |
| `list_provider_configs`  | List all persisted LLM provider configuration records            |
| `add_provider_config`    | Add a new LLM provider configuration and register when enabled   |
| `update_provider_config` | Update an existing LLM provider configuration by ID              |
| `remove_provider_config` | Delete a persisted provider configuration and deregister adapter |

### Brain / Knowledge (10)

| Tool                     | Description                                                                                                                       |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------- |
| `get_brain_status`       | Retrieve indexing status and entry count of project knowledge brain                                                               |
| `ingest_knowledge`       | Parse and inject knowledge from markdown files into project brain storage                                                         |
| `get_onboarding_context` | Everything an agent needs on arrival: project rules, active plan, open tasks and stack, bounded by a token budget                 |
| `get_project_context`    | Obtain macro context (Architectures, Conventions, File Maps) bounded by token budget                                              |
| `get_focused_context`    | Query task-specific micro context (Learning, Definitions, Gotchas) bounded by token budget                                        |
| `search_knowledge`       | Full-text search across the project's knowledge base via FTS5 BM25 matching                                                       |
| `init_project`           | Auto-ingest CLAUDE.md and initialize a project's knowledge base in one step                                                       |
| `list_knowledge`         | List all knowledge documents stored for a project, optionally filtered by kind                                                    |
| `delete_knowledge`       | Delete a knowledge document by ID from the project repository                                                                     |
| `get_file_map`           | Retrieve cached file path map knowledge document for a project                                                                    |
| `export_knowledge`       | Export every knowledge entry of a project with its source and a content hash                                                      |
| `purge_knowledge`        | Delete the knowledge entries a filter selects (`kind`, `source`, `olderThanDays`) or all of a project                             |
| `refresh_knowledge`      | Re-read the files a project's knowledge came from and report unchanged, changed, missing or failed sources; `dryRun` only reports |

### Usage & routing (2)

| Tool          | Description                                                                                                                                |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `get_usage`   | Tokens and cost the models consumed since a time (`since`, for example `24h`), per provider, model and role                                |
| `get_routing` | The order in which providers would be tried for a role in a project: ladder rung, cooldown with reason, plan quota (`projectPath`, `role`) |

### Discovery & System (8)

| Tool                    | Description                                                                             |
| ----------------------- | --------------------------------------------------------------------------------------- |
| `get_discovered_agents` | Return AI agent tools detected on the local system (Claude CLI, Copilot, etc.)          |
| `delegate_to_nexus`     | Delegate an AI agent session to the nexus task queue                                    |
| `get_discovered_plans`  | Scan for plan/task/orchestration files in a project directory                           |
| `howto`                 | Return a complete integration guide — all tools, workflow patterns, and endpoints       |
| `howto_brief`           | Ultra-compact integration guide (~200 tokens) for small-context models                  |
| `health`                | Check if the orchestrator daemon is running and responsive                              |
| `get_capabilities`      | Report the build, API version, auth mode and supported capabilities of the daemon       |
| `get_operations`        | Readiness, backlog, recent failures, routing and 24h cost; ingestion with `projectPath` |
| `search_tools`          | Find tools by keyword; returns up to 5 matches with their input schemas                 |
| `call_tool`             | Run any tool by name, listed or not                                                     |

## Tool profiles (keep the context small)

Every request an agent makes carries the definition of each tool the server lists. So `tools/list` returns a lean **core** profile by default: the daily workflow (`submit_task`, `get_task`, `wait_for_task`, `get_queue`, `cancel_task`, `create_draft`, `promote_task`, `update_task`, `get_missions`, `get_onboarding_context`, `get_focused_context`, `search_knowledge`, `ingest_knowledge`) plus two meta tools:

- `search_tools` finds any tool by keyword and returns up to five matches with their input schemas.
- `call_tool` runs any tool by name, with the same workspace checks as `tools/call`.

`tools/call` also accepts every tool by its own name, listed or not, so a client that already knows a name loses nothing. To list everything, use `http://localhost:63988/mcp?tools=all`, or start the daemon with `NEXUS_MCP_TOOLS=all`. The stdio server (`nexus-mcp-stdio`) lists everything.

Measured on the wire, the `tools/list` answer is 8 539 bytes in the core profile and 24 367 bytes with `?tools=all`. `nexus-cli mcp-size --profile core` prints the per-tool sizes; `docs/mcp-token-budget.md` has the before and after.

## Usage Examples

### Retry a Submit or Promotion Safely

Pass `idempotencyKey` to `submit_task` or `promote_task`. Keys are 1-128 ASCII letters, digits, `.`, `_`,
`~`, or `-`, and are unique daemon-wide across both operations. Same-key/same-request calls replay the
original result; a different request with the same live key returns JSON-RPC error `-32009`. Call
`get_task_by_key` with the same key to resolve an uncertain outcome; an unknown/expired key returns
`-32004`. Keys are retained for 7 days by default; configure `NEXUS_IDEMPOTENCY_RETENTION` with a positive
Go duration such as `168h`. Expired keys are treated as unused.

### Submit a Task

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "submit_task",
    "arguments": {
      "projectPath": "/path/to/project",
      "targetFile": "handler.go",
      "instruction": "Add error handling to the HTTP handler",
      "command": "execute",
      "idempotencyKey": "release-42-submit"
    }
  }
}
```

### Resolve by Key

Call the `get_task_by_key` MCP tool with `{"idempotencyKey":"release-42-submit"}`. It returns the task as
JSON in the tool text result, or error `-32004` if the key is not known or has expired.

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"id\":\"abc-123\",\"status\":\"QUEUED\"}"
      }
    ]
  }
}
```

### Get Task Status

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_task",
    "arguments": {
      "id": "abc-123"
    }
  }
}
```

### Retrieve a Captured Result

`submit_task` accepts optional `captureOutput: true` for single-shot tasks. It is off by default and
unsupported for agentic tasks. Captured tasks are executed by Nexus's worker and cannot be claimed by an
external session, because `update_task_status` does not provide an output payload. `get_task` and
`wait_for_task` remain compact task/status views; use the
separate output tool only when the exact final result is needed. A metadata-only call omits `content`:

```json
{
  "name": "get_task_output",
  "arguments": { "id": "abc-123" }
}
```

To explicitly retrieve content, include a byte bound between 1 and 1,048,576. Nexus errors instead of
truncating when the result exceeds that bound:

```json
{
  "name": "get_task_output",
  "arguments": { "id": "abc-123", "includeContent": true, "maxBytes": 65536 }
}
```

The captured payload is the exact extracted final successful result after verification/correction, is
persisted with `COMPLETED`, and survives daemon restart and workspace changes. SSE chunks from
`wait_for_task` are lossy live progress only—not the durable output. See the [REST output contract](api-reference.md#get-captured-task-output)
for response metadata, error codes, retention, sensitivity and authorization limitations.

### Check Available Providers

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "get_providers"
  }
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[{\"name\":\"LM Studio\",\"active\":true,\"activeModel\":\"codellama\"},{\"name\":\"Ollama\",\"active\":false}]"
      }
    ]
  }
}
```

### Health Check

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "health"
  }
}
```

## Brain / Project Knowledge Tools

nexusOrchestrator's brain layer indexes your project's documentation into a SQLite FTS5 store. AI agents can query it for token-budgeted, semantically-ranked context before working on tasks.

### Get Brain Status

Check the indexing state and token count for a project's knowledge base.

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": { "name": "get_brain_status", "arguments": { "projectPath": "/your/project" } }
}
```

### Ingest Knowledge

Parse and ingest a markdown file (e.g. CLAUDE.md) into the project knowledge store.

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "ingest_knowledge",
    "arguments": { "projectPath": "/your/project", "filePath": "/your/project/CLAUDE.md" }
  }
}
```

### Get Project Context

Retrieve the macro context for a project, bounded by a token budget, for use in LLM system prompts.

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "get_project_context",
    "arguments": { "projectPath": "/your/project", "maxTokens": 800 }
  }
}
```

### Search Knowledge

Full-text BM25 search across all ingested knowledge entries for a project.

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "search_knowledge",
    "arguments": { "projectPath": "/your/project", "query": "architecture", "limit": 5 }
  }
}
```

### Get Focused Context

Retrieve task-specific micro context (Learning, Definitions, Gotchas) bounded by a token budget for a specific reasoning query.

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "get_focused_context",
    "arguments": {
      "projectPath": "/your/project",
      "question": "How does authentication middleware work?",
      "maxTokens": 400
    }
  }
}
```

### Initialize Project Brain

Initialize the knowledge repository schema and auto-ingest `CLAUDE.md` in one call.

```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "method": "tools/call",
  "params": {
    "name": "init_project",
    "arguments": { "projectPath": "/your/project" }
  }
}
```

## Protocol Details

- **Protocol**: JSON-RPC 2.0
- **Version**: `2024-11-05`
- **Endpoint**: `POST /mcp`
- **Health**: `GET /health`
- **Default Port**: 63988 (configurable via `NEXUS_MCP_ADDR`)

The MCP server supports both `initialize` and `tools/list` lifecycle methods, and all tool invocations via `tools/call`.

## Troubleshooting

{: .warning }
**Connection refused**: Make sure the nexus-daemon is running and the MCP port (default 63988) is not blocked by a firewall.

{: .note }
**No tools appearing**: Verify the URL in `claude_desktop_config.json` ends with `/mcp` (not just the host:port).

| Issue                | Solution                                                                |
| -------------------- | ----------------------------------------------------------------------- |
| Connection refused   | Start nexus-daemon first: `./nexus-daemon`                              |
| Port conflict        | Use `NEXUS_MCP_ADDR=:9090` to change the MCP port                       |
| No tools in Claude   | Check URL ends with `/mcp`, restart Claude Desktop                      |
| Task stuck in QUEUED | Check `GET /api/providers` — ensure at least one LLM provider is active |
