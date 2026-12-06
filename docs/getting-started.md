---
layout: default
title: Getting Started
nav_order: 4
---

# Getting Started

## Shared container workspaces

For a daemon in a different container, mount the same volume into both containers
and configure the daemon's absolute mount path in `NEXUS_WORKSPACE_ROOTS` (separate
multiple roots using the operating system's path-list separator). Leave it unset to
retain the legacy unrestricted project-path behavior.

Call `GET /api/workspaces` or MCP `list_workspaces` and select the `workspaceId`.
To verify a shared mount, the client creates a uniquely named file inside its own
mount with a cryptographically random nonce, then posts its root-relative filename,
exact nonce, and workspace ID to `POST /api/workspaces/probe`. Only proceed if the
probe succeeds; remove the client file even on failure. The daemon independently
tests its own write/read/delete access and cleans up its own probe file. Then submit
with that `workspaceId` and a relative `projectPath`. IDs are identifiers, not
secrets or tenant isolation; an OS sandbox is needed for untrusted commands.

{: .no_toc }

## Table of contents

{: .no_toc .text-delta }

1. TOC
   {:toc}

---

## Prerequisites

- **Go 1.27+** with CGO support (`CGO_ENABLED=1`)
- **C compiler** — `gcc` or `clang` (required by `go-sqlite3`)
- **At least one LLM provider**:
  - [LM Studio](https://lmstudio.ai/) running on `127.0.0.1:1234`, or
  - [Ollama](https://ollama.ai/) running on `127.0.0.1:11434`, or
  - Cloud API keys for OpenAI, Anthropic, or GitHub Copilot

LM Studio's available model list can include downloaded models that are not loaded.
Nexus reports a loaded LLM instance as active; if none is loaded, it selects an
available LLM for a request so LM Studio can load it when just-in-time loading is enabled.
When native metadata is unavailable, the compatible model list does not identify
loaded models or model types, so Nexus cannot verify either before selecting one.

## Installation

```sh
# Clone the repository
git clone https://github.com/el-j/nexus-orchestrator.git
cd nexus-orchestrator

# Build all binaries
CGO_ENABLED=1 go build ./...

# Or build specific binaries
CGO_ENABLED=1 go build -o nexus-daemon ./cmd/nexus-daemon/...
CGO_ENABLED=1 go build -o nexus-cli ./cmd/nexus-cli/...
```

## macOS: Allow nexusOrchestrator to Run

When you first open the Desktop app (or run a binary) after downloading, macOS may show **"Apple could not verify nexusOrchestrator.app"**. This is expected — the app is ad-hoc signed and not yet notarized by Apple.

**Easiest:** install with the script, which downloads without the quarantine flag:

```sh
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh -s -- --desktop
```

**Method 1 (Terminal):**

```sh
xattr -dr com.apple.quarantine nexusOrchestrator.app
```

**Method 2 (System Settings):** after the blocked attempt open **System Settings → Privacy & Security**, scroll down to the message about nexusOrchestrator and click **Open Anyway**. (On macOS 15 and later right-click → Open no longer works for unnotarized apps.)

> **Note:** You only need to do this once per download.

## Starting the Daemon

```sh
# Start with default settings
./nexus-daemon
# HTTP API:  http://127.0.0.1:63987
# MCP server: http://127.0.0.1:63988/mcp
# Dashboard:  http://127.0.0.1:63987/ui
```

### Custom Configuration

```sh
# Use environment variables for custom settings
NEXUS_DB_PATH=/path/to/nexus.db \
NEXUS_LISTEN_ADDR=:8080 \
NEXUS_MCP_ADDR=:8081 \
./nexus-daemon
```

### Cloud Provider Configuration

```sh
# OpenAI
NEXUS_OPENAI_API_KEY=sk-... NEXUS_OPENAI_MODEL=gpt-4o-mini ./nexus-daemon

# Anthropic
NEXUS_ANTHROPIC_API_KEY=sk-ant-... NEXUS_ANTHROPIC_MODEL=claude-3-5-sonnet-20241022 ./nexus-daemon

# GitHub Copilot
NEXUS_GITHUBCOPILOT_TOKEN=ghu_... NEXUS_GITHUBCOPILOT_MODEL=gpt-4o ./nexus-daemon
```

## Submitting Your First Task

```sh
# Submit a code-generation task
curl -s -X POST http://localhost:63987/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "projectPath": "'$PWD'",
    "targetFile": "hello.go",
    "instruction": "Write a Go function that returns Hello World"
  }' | jq .
```

Response:

```json
{
  "id": "a1b2c3d4-...",
  "projectPath": "/path/to/project",
  "targetFile": "hello.go",
  "instruction": "Write a Go function...",
  "status": "QUEUED",
  "createdAt": "2025-01-01T00:00:00Z"
}
```

## Checking Task Status

```sh
# Get task by ID
curl -s http://localhost:63987/api/tasks/TASK_ID | jq .

# List all pending tasks
curl -s http://localhost:63987/api/tasks | jq .
```

## Cancelling a Task

```sh
curl -X DELETE http://localhost:63987/api/tasks/TASK_ID
# Returns 204 No Content on success
```

## Managing Providers at Runtime

```sh
# List all providers
curl -s http://localhost:63987/api/providers | jq .

# Register a new cloud provider
curl -s -X POST http://localhost:63987/api/providers \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My OpenAI",
    "kind": "openai-compat",
    "baseURL": "https://api.openai.com/v1",
    "apiKey": "sk-...",
    "model": "gpt-4o-mini"
  }' | jq .

# Remove a provider
curl -X DELETE http://localhost:63987/api/providers/My%20OpenAI
```

## Using the Dashboard

Open `http://localhost:63987/ui` in your browser for a live dashboard that:

- Shows all tasks with real-time status updates via SSE
- Allows submitting new tasks
- Displays provider status and model information
- Auto-refreshes every 2 seconds

## Running Tests

```sh
# Full test suite with race detection
CGO_ENABLED=1 go test -race ./...

# Service tests only
CGO_ENABLED=1 go test ./internal/core/services/...

# Lint
go vet ./...
```

## Using from VS Code

### VS Code Extension

Download the [`.vsix`](https://github.com/el-j/nexus-orchestrator/releases/latest/download/nexus-orchestrator-vscode.vsix)
and install via `code --install-extension nexus-orchestrator-vscode.vsix`.
Configure the daemon URL under `Nexus > Daemon URL` in VS Code settings (default: `http://127.0.0.1:63987`).

Alternatively, install the companion extension from source (see [`vscode-extension/README.md`](../vscode-extension/README.md)). Once the daemon is running, you can submit tasks directly from your editor without leaving VS Code.

## Project Brain / Knowledge Intelligence

nexusOrchestrator includes a **project knowledge layer** that ingests your project's documentation
(CLAUDE.md, architecture docs, etc.) into a SQLite FTS5 index. AI agents can then retrieve
context-budgeted, semantically-ranked knowledge before tackling tasks.

### Quick Start

**Initialize a project's knowledge base:**

```bash
curl -X POST http://localhost:63987/api/brain/init \
  -H 'Content-Type: application/json' \
  -d '{"projectPath":"/path/to/your/project"}'
```

**Ingest a specific file:**

```bash
curl -X POST http://localhost:63987/api/brain/ingest \
  -H 'Content-Type: application/json' \
  -d '{"projectPath":"/path/to/project","filePath":"/path/to/project/CLAUDE.md"}'
```

**Query for AI context:**

```bash
curl -X POST http://localhost:63987/api/brain/context \
  -H 'Content-Type: application/json' \
  -d '{"projectPath":"/path/to/project","maxTokens":800}'
```

### AI Agent Workflow

AI agents should call `get_project_context` (MCP) or `POST /api/brain/context` (HTTP) **before
claiming tasks** to load relevant project knowledge into their context window.

## Next Steps

- [API Reference](/api-reference) — Full HTTP, Context Brain, and MCP endpoint docs
- [MCP Integration](/mcp-integration) — Connect with Claude Desktop
- [Architecture](/architecture) — Understand the hexagonal design
