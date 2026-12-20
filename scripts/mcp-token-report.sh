#!/usr/bin/env bash
# Prints what the MCP tool definitions cost an agent on every request (characters and estimated tokens,
# characters / 4). Offline: it measures the server's own list. `--json` for machines, `--top N` for the largest.
set -euo pipefail
cd "$(dirname "$0")/.."
CGO_CFLAGS="${CGO_CFLAGS:--DSQLITE_ENABLE_FTS5}" go run ./cmd/nexus-cli mcp-size "$@" 2> >(grep -v '^ld:' >&2)
