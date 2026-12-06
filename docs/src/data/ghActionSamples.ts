/**
 * Static content for the GitHub Action section of the MCP Integration page: example workflows and
 * the action's inputs.
 */

/** Example workflow: run one task with the GitHub Action. */
export const ghActionBasic = `# .github/workflows/ai-task.yml
name: AI Code Generation

on:
  workflow_dispatch:
    inputs:
      instruction:
        description: 'What should the LLM implement?'
        required: true

jobs:
  generate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Submit AI task
        id: nexus
        uses: el-j/nexus-orchestrator@v1
        with:
          instruction: \${{ github.event.inputs.instruction }}
          target_file: 'output.go'
          command: execute
          openai_api_key: \${{ secrets.OPENAI_API_KEY }}

      - name: Show result
        run: echo "\${{ steps.nexus.outputs.logs }}"`;

/** Example workflow: run a task as a named agent persona. */
export const ghActionAgents = `# Single agent — identity loaded automatically from el-j/agency-agents
jobs:
  generate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Submit AI task as Backend Architect
        id: nexus
        uses: el-j/nexus-orchestrator@v1
        with:
          agent: engineering-backend-architect   # fetched from el-j/agency-agents@main
          instruction: 'Add JWT authentication middleware to the HTTP handler'
          target_file: 'internal/middleware/auth.go'
          command: execute
          anthropic_api_key: \${{ secrets.ANTHROPIC_API_KEY }}

      - name: Commit generated code
        if: steps.nexus.outputs.status == 'COMPLETED'
        run: |
          git config user.name "nexus-bot"
          git config user.email "nexus-bot@users.noreply.github.com"
          git add -A
          git commit -m "feat: AI-generated auth middleware" || echo "nothing to commit"
          git push`;

/** Example workflow: load several agent personas and orchestrate them as a team. */
export const ghActionSwarm = `# Swarm — load all engineering agents and orchestrate as a team
jobs:
  swarm:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Submit task to engineering swarm
        id: nexus
        uses: el-j/nexus-orchestrator@v1
        with:
          agent_category: engineering        # loads all agents in the category
          instruction: 'Design and implement a rate-limiter for the API'
          command: plan
          openai_api_key: \${{ secrets.OPENAI_API_KEY }}
          openai_model: gpt-4o`;

/** Inputs of the GitHub Action with their defaults and descriptions. */
export const actionInputs = [
  {
    name: 'instruction',
    default: '—',
    desc: 'Task text sent to the LLM (required unless task_file is set)',
  },
  {
    name: 'task_file',
    default: '—',
    desc: 'Path to a .md/.txt file whose content becomes the instruction',
  },
  {
    name: 'agent',
    default: '""',
    desc: 'Single agent slug from el-j/agency-agents (e.g. "engineering-backend-architect")',
  },
  {
    name: 'agents',
    default: '""',
    desc: 'Comma-separated agent slugs — generates a combined swarm prompt',
  },
  {
    name: 'agent_category',
    default: '""',
    desc: 'Load ALL agents in a category (e.g. "engineering", "design", "testing")',
  },
  {
    name: 'agent_ref',
    default: 'main',
    desc: 'Git ref of el-j/agency-agents to fetch from (branch, tag, SHA)',
  },
  {
    name: 'system_prompt',
    default: '""',
    desc: 'Raw system prompt override — takes precedence over agent/agents/agent_category',
  },
  {
    name: 'target_file',
    default: '""',
    desc: 'Relative path the LLM should write (e.g. src/utils.go)',
  },
  {
    name: 'command',
    default: 'auto',
    desc: '"plan" (orchestration), "execute" (code generation, needs a prior completed plan) or "auto"',
  },
  {
    name: 'openai_api_key',
    default: '""',
    desc: 'OpenAI API key — enables GPT models on the local daemon',
  },
  {
    name: 'anthropic_api_key',
    default: '""',
    desc: 'Anthropic API key — enables Claude models on the local daemon',
  },
  {
    name: 'github_copilot_token',
    default: '""',
    desc: 'GitHub Copilot token — enables GPT-4o via Copilot',
  },
  {
    name: 'timeout_seconds',
    default: '300',
    desc: 'Seconds to wait for task completion before failing',
  },
  { name: 'nexus_version', default: 'latest', desc: 'Release version to install (e.g. v0.2.0)' },
  {
    name: 'start_daemon',
    default: 'true',
    desc: 'Download + start a local daemon; set false to use daemon_url',
  },
  {
    name: 'daemon_url',
    default: 'http://127.0.0.1:63987',
    desc: 'URL of existing daemon (only when start_daemon=false)',
  },
];
