/**
 * Static content for the home page: headline numbers, feature cards, providers, quick-start steps and
 * the code samples shown beside them.
 */

/** Content of the home page: stats. */
export const stats = [
  { value: '10+', label: 'LLM Providers (local, API, subscriptions)' },
  { value: '46', label: 'MCP tools' },
  { value: 'Live', label: 'Streamed output' },
  { value: '1', label: 'Project brain per repo' },
  { value: '0', label: 'Telemetry' },
];

/** Content of the home page: features. */
export const features = [
  {
    icon: '🔀',
    title: 'Any model, one queue',
    desc: 'LM Studio, Ollama, OpenAI, Anthropic, Gemini and any OpenAI-compatible endpoint, with discovery, health checks, role-based routing and automatic failover.',
  },
  {
    icon: '🎟️',
    title: 'Your subscriptions',
    desc: 'Delegate to Claude Pro/Max through the logged-in claude CLI, and to GitHub Copilot and other editor models through the VS Code model bridge. No API key.',
  },
  {
    icon: '📡',
    title: 'Live output',
    desc: 'The reply streams to the UI, VS Code and MCP clients while the model writes it. A failing provider hands over to the next one; partial text never reaches your file.',
  },
  {
    icon: '🧠',
    title: 'Project brain',
    desc: 'SQLite FTS5 knowledge per repository, learned from CLAUDE.md, AGENTS.md, GEMINI.md and what agents ingest. Every session starts with a token-budgeted briefing.',
  },
  {
    icon: '📐',
    title: 'Rules that are enforced',
    desc: '.nexus/policy.json: default verification command, file-size limit, tests first, free-text rules. The engine enforces them on its own runs and remembers each outcome.',
  },
  {
    icon: '🗂️',
    title: 'Plans in any folder',
    desc: 'PLAN-n / TASK-n files are found anywhere in the project (or in the folders you configure) and linked to each other automatically, whichever agent wrote them.',
  },
  {
    icon: '🔌',
    title: 'MCP server, 47 tools',
    desc: 'Claude Code, Claude Desktop, Cursor, Antigravity and VS Code Copilot all use the same tools; wait_for_task streams progress. nexus-cli connect wires up the agents on your machine.',
  },
  {
    icon: '🤝',
    title: 'Agents report here',
    desc: 'Agents register, claim a task and report its status through MCP, so what you see is what happened. Hand-edited state is shown as such: a task says who ran it.',
  },
  {
    icon: '🖥️',
    title: 'Full UI, everywhere',
    desc: 'Mission Control, Agents, Providers, Projects (activity, plans, history, backlog, brain) and Settings, served by the daemon at /app/ and as a desktop app for macOS, Windows and Linux.',
  },
  {
    icon: '🧩',
    title: 'VS Code extension',
    desc: "Task queue, live output, plan view and brain commands in your editor; shares the editor models with Nexus and connects the editor's own agent (VS Code 1.101+, Antigravity).",
  },
  {
    icon: '🌐',
    title: 'Standalone CLIs & Microservices',
    desc: 'Modular binaries: nexus-brain for RAG/MCP, nexus-router for OpenAI-compatible gateway proxy, nexus-runner for verification gates, plus the unified nexus CLI and REST API.',
  },
  {
    icon: '🛡️',
    title: 'Safe by default',
    desc: 'Loopback only, origin and host guards, pre-flight context guard (TOO_LARGE), plan-first gate, verification with self-healing turns, zero telemetry.',
  },
];

/** Content of the home page: providers. */
export const providers = [
  'LM Studio',
  'Ollama',
  'OpenAI',
  'Anthropic',
  'Google Gemini',
  'Claude (subscription)',
  'GitHub Copilot',
  'vLLM / LocalAI',
  'Any OpenAI-compatible',
];

/** Content of the home page: quickSteps. */
export const quickSteps = [
  {
    title: 'Start Nexus',
    desc: 'make start — daemon, REST on :63987, MCP on :63988, full UI at /app/ (or install the desktop app)',
  },
  {
    title: 'Connect your agents',
    desc: 'nexus-cli connect --write adds Nexus to Antigravity, Cursor and Claude Code; the VS Code extension connects its own editor',
  },
  {
    title: 'Add a provider',
    desc: 'LM Studio or Ollama are found automatically; add a cloud key, the claude CLI or the editor models',
  },
  {
    title: 'Introduce a project and submit a task',
    desc: 'make init-project PROJECT=/path/to/repo, then submit via the UI, MCP, CLI or your editor',
  },
];

/** Content of the home page: codeStart. */
export const codeStart = `# From source (Node >= 22 builds the full UI)
make start
# REST      → http://localhost:63987
# Full UI   → http://localhost:63987/app/
# MCP       → http://localhost:63988/mcp

# macOS desktop app, no Gatekeeper dialog
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh -s -- --desktop`;

/** Content of the home page: codeConnect. */
export const codeConnect = `# Which agents on this machine can call Nexus? (changes nothing)
nexus-cli connect

# Connect them: Antigravity, Cursor, Claude Code
nexus-cli connect --write

# Teach Nexus a project once
make init-project PROJECT=/path/to/your/repo`;

/** Content of the home page: codeSubmit. */
export const codeSubmit = `curl -X POST http://localhost:63987/api/tasks \\
  -H "Content-Type: application/json" \\
  -d '{
    "projectPath": "/path/to/project",
    "targetFile": "auth.go",
    "instruction": "Add JWT auth middleware",
    "command": "execute"
  }'`;

/** Content of the home page: codeMcp. */
export const codeMcp = `{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "submit_task",
    "arguments": {
      "projectPath": "/path/to/project",
      "targetFile": "auth.go",
      "instruction": "Add JWT auth middleware"
    }
  }
}`;

/** Content of the home page: archDiagram. */
export const archDiagram = `┌─────────────────────────────────────┐
│         Inbound Adapters            │
│  HTTP API │ MCP (JSON-RPC) │ CLI   │
├─────────────────────────────────────┤
│           Core Services             │
│  OrchestratorService │ Discovery   │
├─────────────────────────────────────┤
│          Port Interfaces            │
│  LLMClient │ TaskRepo │ Session   │
├─────────────────────────────────────┤
│         Outbound Adapters           │
│  LM Studio │ Ollama │ SQLite      │
└─────────────────────────────────────┘`;
