---
id: PLAN-092
title: 'A lean MCP surface: fewer tokens per request, measured before and after'
status: completed
createdAt: 2026-12-20
tasks: [TASK-735, TASK-736, TASK-737, TASK-738]
---

## Goal

An agent that connects to the Nexus MCP server pays for the tool definitions on every request. Today that is 54
tools and about 26 000 characters (roughly 6 500 tokens, chars / 4). Most agent sessions use a dozen tools. Cut
what the model must read per request by about two thirds without taking any capability away, and prove it with
numbers that a test keeps honest.

Background: `docs/two_tools_beat_200.md` argues for two tools, `search` and `execute` (a script sandbox). That
pays off for big APIs and loops. Nexus agents mostly make single calls, and a script sandbox in a Go daemon is a
large cost and risk, so this plan takes the cheap part of the idea (do not list what is rarely used; let the
model look it up) and leaves the sandbox out.

## Measured baseline (develop, 2026-12-20)

- 52 tools in the published contract (54 with `get_missions` and `set_ai_session_preference` in the stack).
- 25 567 characters of definitions (compact JSON), about 6.4 k tokens.
- Largest: `submit_task` 2 280, `create_draft` 1 132, `update_task_status` 1 119, `update_task` 863,
  `ingest_knowledge` 792, `purge_knowledge` 767, `register_session` 658, `get_task_output` 632.
- Per-call cost is small against a 200 k window (about 3 %), but it is paid on every request of every session,
  and it crowds out context in small-window and local models.

## Design

### 1. Tool profiles

`tools/list` returns one of two sets, chosen per connection:

- `core` (the default): the tools of the daily workflow (about 13): `submit_task`, `get_task`, `wait_for_task`,
  `get_queue`, `cancel_task`, `create_draft`, `promote_task`, `update_task`, `get_missions`,
  `get_onboarding_context`, `get_focused_context`, `search_knowledge`, `ingest_knowledge`; plus two meta tools.
- `all`: today's full list (plus the meta tools), for clients that want everything listed.

The profile is picked with `?tools=all` on the MCP URL, or `NEXUS_MCP_TOOLS=all` in the daemon environment. The
standalone `nexus-brain` and `nexus-mcp-stdio` servers keep their lists.

### 2. Two meta tools instead of a script sandbox

- `search_tools {query}`: ranks the hidden and listed tools by keyword (name weighs more than description) and
  returns the top five with name, description and input schema. The full catalog never enters the context.
- `call_tool {name, arguments}`: runs any tool by name. A client only offers the model what `tools/list` names,
  so this is how a hidden tool is reachable. `tools/call` with the real name also keeps working for clients that
  call it directly.

### 3. Leaner definitions

Shorten the descriptions of the ten largest tools (examples in schemas, long prose, repeated option lists) while
keeping every parameter and its meaning. A test compares parameters before and after so nothing is dropped.

### 4. A budget that cannot rot

`nexus-cli mcp-size` (and `scripts/mcp-token-report.sh`) prints bytes and estimated tokens per profile and per
tool. A Go test fails when `core` exceeds its budget (8 500 characters) or when `all` grows past a ceiling, so a
new tool has to say whether it is core. `docs/mcp-token-budget.md` records the before and after table.

## Decisions (defaults; say if you want otherwise)

1. `core` is the default, `all` is opt in. Existing setups that call hidden tools directly keep working
   (`tools/call` accepts every name); only clients that rely on seeing them in `tools/list` need `?tools=all`.
   This project's own `.mcp.json` keeps `?tools=all` off, to dogfood the lean profile.
2. Token estimate is characters / 4 (no tokenizer, no network). The report says so.
3. No script sandbox (no `execute`). Revisit only if a real loop-heavy workflow shows up.

## Out of scope

A tokenizer-exact count; per-client auto-detection of the profile; changing the REST API.

## Order and verification

TASK-735 (measure and budget) -> TASK-736 (profiles, `search_tools`, `call_tool`) -> TASK-737 (leaner
definitions) -> TASK-738 (docs, `.mcp.json`, final measurement). Each: failing test first, 100 % coverage,
files <= 400 lines, surface matrix, API reference, MCP docs, contract and changelog updated.

## Success

`tools/list` of the default connection is at most a third of today's size (core budget 8 500 characters against
25 567), every tool is still reachable, and `docs/mcp-token-budget.md` shows the measured before and after.
