# Nexus service contract

The contract is what a client (Virtual Agency, the editor extension, CI, a CLI of your own) can rely on. It is **generated from the code**, so it lists what the daemon really serves and cannot drift. Do not edit the JSON files by hand.

| File               | What it describes                                                                                                                                                                                                                   |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `openapi.json`     | Every REST operation (OpenAPI 3.1): path, method, parameters, request and reply types, success status, whether it needs the bearer token, and whether it streams. Payload types come from the Go types the handlers read and write. |
| `mcp-tools.json`   | The MCP endpoints and every tool with its JSON-Schema arguments, and which tools the standalone brain server also offers.                                                                                                           |
| `consumers/*.json` | Consumer-driven fixtures: what Virtual Agency and an independent CLI/MCP script really send and read. Hand-written, not generated; see the compatibility policy.                                                                    |
| `surfaces.json`    | The commands and flags of `nexus-cli`, `nexus-brain`, `nexus-router` and `nexus-runner`; the methods the desktop app exposes; the commands of the editor extension.                                                                 |

Not in the contract: the OpenAI-compatible gateway under `/v1/` (it follows the OpenAI API; see `docs/api-reference.md`), the built-in dashboard at `/ui` and the full UI under `/app/`, which are for people, not programs.

## Regenerating

```
make contract
```

`go test ./internal/contract/` fails when the committed files differ from what the code says, so a change to a route, a tool, a command or a payload cannot be merged without its contract change. Adding a REST route also needs a description in `internal/adapters/inbound/httpapi/contract_ops.go`; a test fails for a route without one and for a description without a route.

## What the schemas promise, and what they do not

- A property is listed when the Go type has it. **No property is marked required**: the same type is a request (the caller sends some fields) and a reply (the daemon sends all of them). What a handler insists on is in the operation's description.
- Times are RFC 3339 strings; durations are integer nanoseconds.
- Every error reply is a JSON body `{"error": "message"}` with the matching HTTP status.
- Authentication: when the daemon has an API token, every `/api/*` and `/v1/*` operation needs `Authorization: Bearer <token>`, except the ones marked public in `openapi.json` (health, how-to and the discovery document). Without a token the API is open on the loopback. See `docs/api-reference.md`.

## Versions

`contractVersion` (in `openapi.json` as `info.version`, and in the other two files) is `MAJOR.MINOR.PATCH`:

- **Major**: something a client may use was removed or changed meaning.
- **Minor**: something was added (an operation, a field, a tool).
- **Patch**: wording only.

The [compatibility policy](../compatibility-policy.md) says what a release may change, how long a deprecation lasts and how consumers are tested. Per-consumer fixtures, which are played against a built daemon in CI, are in `consumers/`.
