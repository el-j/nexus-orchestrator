/**
 * Static content for the MCP Integration page: setup snippets, the tool
 * catalogue, usage examples and GitHub Action samples.
 */

export const toc = [
  { id: 'what-is-mcp', label: 'What is MCP?' },
  { id: 'connect-command', label: 'Connect Your Agents' },
  { id: 'claude-desktop', label: 'Claude Desktop Setup' },
  { id: 'vscode-setup', label: 'VS Code Setup' },
  { id: 'available-tools', label: 'Available Tools' },
  { id: 'examples', label: 'Usage Examples' },
  { id: 'brain-examples', label: 'Brain Tools' },
  { id: 'protocol', label: 'Protocol Details' },
  { id: 'troubleshooting', label: 'Troubleshooting' },
  { id: 'github-actions', label: 'GitHub Actions' },
];

/** The command that connects the agents on this machine to the daemon's MCP server. */
export const connectCommand = `# Which agents on this machine can call Nexus? (changes nothing)
nexus-cli connect

# Connect them: Antigravity, Cursor, Claude Code
nexus-cli connect --write
nexus-cli connect --write --agent antigravity`;

/** Claude Desktop / Claude Code MCP server entry that points at the local daemon. */
export const claudeConfig = `{
  "mcpServers": {
    "nexus-orchestrator": {
      "url": "http://localhost:63988/mcp"
    }
  }
}`;

/** Worked JSON-RPC request/response pairs for the task tools. */
export const examples = [
  {
    title: 'Submit a Task',
    request: `{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "submit_task",
    "arguments": {
      "projectPath": "/path/to/project",
      "targetFile": "handler.go",
      "instruction": "Add error handling to the HTTP handler",
      "command": "execute"
    }
  }
}`,
    response: `{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\\"id\\":\\"abc-123\\",\\"status\\":\\"QUEUED\\"}"
      }
    ]
  }
}`,
  },
  {
    title: 'Get Task Status',
    request: `{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_task",
    "arguments": {
      "id": "abc-123"
    }
  }
}`,
    response: '',
  },
  {
    title: 'Check Available Providers',
    request: `{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "get_providers"
  }
}`,
    response: `{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[{\\"name\\":\\"LM Studio\\",\\"active\\":true,\\"activeModel\\":\\"codellama\\"},{\\"name\\":\\"Ollama\\",\\"active\\":false}]"
      }
    ]
  }
}`,
  },
  {
    title: 'Health Check',
    request: `{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "health"
  }
}`,
    response: '',
  },
  {
    title: 'Compact Task Query (Token-Optimized)',
    request: `{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "get_task",
    "arguments": {
      "id": "abc-123",
      "compact": true,
      "truncateLogs": 160
    }
  }
}`,
    response: `{
  "jsonrpc": "2.0",
  "id": 5,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\\"id\\":\\"abc-123\\",\\"status\\":\\"COMPLETED\\",\\"targetFile\\":\\"handler.go\\",\\"hasLogs\\":true,\\"logsPreview\\":\\"ok: tests passed\\"}"
      }
    ]
  }
}`,
  },
];

/** VS Code `mcp.json` entry that points at the local daemon. */
export const vsCodeConfig = `{
  "servers": {
    "Nexus Orchestrator": {
      "type": "http",
      "url": "http://127.0.0.1:63988/mcp"
    }
  }
}`;

/** Worked JSON-RPC request/response pairs for the brain (knowledge base) tools. */
export const brainExamples = [
  {
    title: 'Check Brain Status',
    request: `{
  "jsonrpc": "2.0",
  "id": 10,
  "method": "tools/call",
  "params": {
    "name": "get_brain_status",
    "arguments": {
      "projectPath": "/your/project"
    }
  }
}`,
    response: `{
  "jsonrpc": "2.0",
  "id": 10,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\\"projectPath\\":\\"/your/project\\",\\"entryCount\\":42,\\"lastIngested\\":\\"2025-01-01T00:00:00Z\\"}"
      }
    ]
  }
}`,
  },
  {
    title: 'Ingest a Knowledge File',
    request: `{
  "jsonrpc": "2.0",
  "id": 11,
  "method": "tools/call",
  "params": {
    "name": "ingest_knowledge",
    "arguments": {
      "projectPath": "/your/project",
      "filePath": "/your/project/CLAUDE.md"
    }
  }
}`,
    response: `{
  "jsonrpc": "2.0",
  "id": 11,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\\"ingested\\":12,\\"projectPath\\":\\"/your/project\\"}"
      }
    ]
  }
}`,
  },
  {
    title: 'Get Project Context',
    request: `{
  "jsonrpc": "2.0",
  "id": 12,
  "method": "tools/call",
  "params": {
    "name": "get_project_context",
    "arguments": {
      "projectPath": "/your/project",
      "maxTokens": 800
    }
  }
}`,
    response: '',
  },
  {
    title: 'Search Knowledge Base',
    request: `{
  "jsonrpc": "2.0",
  "id": 13,
  "method": "tools/call",
  "params": {
    "name": "search_knowledge",
    "arguments": {
      "projectPath": "/your/project",
      "query": "architecture",
      "limit": 5
    }
  }
}`,
    response: '',
  },
];

/** Protocol facts shown in the "Protocol" table. */
export const protocolDetails = [
  { label: 'Protocol', value: 'JSON-RPC 2.0' },
  { label: 'Version', value: '2024-11-05' },
  { label: 'Endpoint', value: 'POST /mcp' },
  { label: 'Default Port', value: '63988' },
];

/** Common connection problems with their fixes. */
export const troubleshootingRows = [
  {
    issue: 'Connection refused',
    solution: 'Start nexus-daemon first: <code class="text-slate-300">./nexus-daemon</code>',
  },
  {
    issue: 'Port conflict',
    solution: 'Use <code class="text-slate-300">NEXUS_MCP_ADDR=:9090</code> to change the MCP port',
  },
  {
    issue: 'No tools in Claude',
    solution:
      'Check URL ends with <code class="text-slate-300">/mcp</code>, restart Claude Desktop',
  },
  {
    issue: 'Task stuck in QUEUED',
    solution:
      'Check <code class="text-slate-300">GET /api/providers</code> — ensure at least one LLM provider is active',
  },
];
