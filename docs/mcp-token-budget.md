# MCP token budget

Every request an agent makes carries the definition of each tool the MCP server lists: a name, a description
and a JSON schema. The agent pays for those tokens before it has done anything. This page records what that
costs and keeps it from growing unnoticed. See PLAN-092.

Measure it any time, offline:

```bash
nexus-cli mcp-size --top 10     # the ten largest definitions and the total
scripts/mcp-token-report.sh     # the same, without an installed CLI (--json for machines)
```

Tokens are estimated as characters / 4. That needs no tokenizer and is good enough to compare two lists; it is
not what a provider bills.

## Baseline (2026-12-20, before PLAN-092 changes anything)

| Profile | Tools | Characters | Tokens (est.) |
| ------- | ----- | ---------- | ------------- |
| all (today's `tools/list`) | 54 | 24 765 | 6 192 |

Largest definitions: `submit_task` 2 260, `create_draft` 1 112, `update_task_status` 1 099, `update_task` 843,
`ingest_knowledge` 773, `purge_knowledge` 748, `register_session` 638, `get_task_output` 612,
`add_provider_config` 610, `get_usage` 585.

## The guard

`TestToolDefinitionsStayWithinTheCeiling` fails when the full list grows past 25 000 characters. A new tool has
to be small, shorten another one, or raise the ceiling here with a reason. The numbers of the later tasks of
PLAN-092 (core profile, shorter definitions) are added to the table above as they land.
