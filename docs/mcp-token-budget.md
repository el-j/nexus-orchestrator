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

| Profile                                         | Tools | Characters | Tokens (est.) |
| ----------------------------------------------- | ----- | ---------- | ------------- |
| all, before PLAN-092 (`tools/list`)             | 54    | 24 765     | 6 192         |
| all, with `search_tools` and `call_tool`        | 56    | 25 396     | 6 349         |
| core (the new default), after TASK-736          | 15    | 9 483      | 2 371         |
| all, after the shorter descriptions of TASK-737 | 56    | 24 265     | 6 067         |
| **core, after TASK-737**                        | 15    | 8 478      | 2 120         |

Largest definitions: `submit_task` 2 260, `create_draft` 1 112, `update_task_status` 1 099, `update_task` 843,
`ingest_knowledge` 773, `purge_knowledge` 748, `register_session` 638, `get_task_output` 612,
`add_provider_config` 610, `get_usage` 585.

## The guard

`TestToolDefinitionsStayWithinTheCeiling` fails when the full list grows past 26 000 characters (raised from 25 000 for the two meta tools), and `TestProfile_CoreFitsItsBudgetAndNamesRealTools` when the core profile passes 8 500. A new tool has
to be small, shorten another one, or raise the ceiling here with a reason. The numbers of the later tasks of
PLAN-092 (core profile, shorter definitions) are added to the table above as they land.

TASK-737 shortened descriptions only. A script compared the published contract before and after: the same 56 tools, with every parameter, type and required flag unchanged.

## Final result (PLAN-092)

|                                                              | Before             | After       | Change |
| ------------------------------------------------------------ | ------------------ | ----------- | ------ |
| Tools listed by default                                      | 54                 | 15          | -72 %  |
| Definition characters in `tools/list`                        | 24 765             | 8 478       | -66 %  |
| Estimated tokens (characters / 4)                            | 6 192              | 2 120       | -66 %  |
| `tools/list` answer on the wire (JSON-RPC envelope included) | about 24 400 bytes | 8 539 bytes | -65 %  |

Nothing was taken away: the 56 tools (the 54 plus `search_tools` and `call_tool`) all answer `tools/call`, and `?tools=all` lists them as before. An agent that needs a hidden tool pays one `search_tools` call (about 500 tokens for five matches) the first time, which breaks even after a dozen requests.
