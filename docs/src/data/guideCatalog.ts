/**
 * guideCatalog.ts: the guides of the site as plain data. Each is a markdown file of the
 * repository's docs/ folder; the build renders it (see build-tools/markdownPages.ts).
 * The catalogue is separate from the rendered pages so the build itself can read the slugs.
 */

/** One guide's identity: its page address, its title and summary, and its markdown file in docs/. */
export interface GuideEntry {
  slug: string;
  title: string;
  summary: string;
  file: string;
}

/** The guides, in the order the index lists them. */
export const guideCatalog: GuideEntry[] = [
  {
    slug: 'using-nexus',
    title: 'Using Nexus',
    summary:
      'Run one orchestrator for all your projects: start it, connect your agents, introduce a project.',
    file: 'using-nexus.md',
  },
  {
    slug: 'how-work-reaches-nexus',
    title: 'How work reaches Nexus',
    summary: 'What Nexus really does, the one way in for each thing, and what is not a way in.',
    file: 'how-work-reaches-nexus.md',
  },
  {
    slug: 'delegating-subscriptions',
    title: 'Delegating to your subscriptions',
    summary:
      'Claude Pro/Max through the claude CLI, Copilot and other editor models through the VS Code bridge.',
    file: 'delegating-subscriptions.md',
  },
  {
    slug: 'streaming',
    title: 'Live output',
    summary:
      'See the reply while the model writes it: events, where it shows up, what happens on failure.',
    file: 'streaming.md',
  },
  {
    slug: 'rulebased-workflow',
    title: 'Rule-based workflow',
    summary:
      'The project policy (.nexus/policy.json): verification, file limits, tests first, rules, task memory.',
    file: 'rulebased-workflow.md',
  },
  {
    slug: 'plan-files',
    title: 'Plans and tasks',
    summary:
      'Where plan and task files may live, how they are found and linked, and how to configure it.',
    file: 'plan-files.md',
  },
  {
    slug: 'vscode-model-bridge',
    title: 'VS Code model bridge',
    summary: 'Share the models your editor offers (Copilot and others) with the orchestrator.',
    file: 'vscode-model-bridge.md',
  },
  {
    slug: 'token-economy',
    title: 'Token economy',
    summary:
      'Spend fewer tokens: lean Claude calls, outlines for big files, history limits, budgets per provider.',
    file: 'token-economy.md',
  },
  {
    slug: 'switching-providers',
    title: 'Switching providers at a limit',
    summary:
      'A real run: Claude hits its limit, the task moves to a local model, and the cooldown shows.',
    file: 'switching-providers.md',
  },
  {
    slug: 'subscription-bridges',
    title: 'Subscription bridges',
    summary: 'Which of your Claude, Copilot and Antigravity subscriptions Nexus can use, and how.',
    file: 'subscription-bridges.md',
  },
  {
    slug: 'standalone-clis',
    title: 'Standalone CLIs & microservices',
    summary:
      'Run RAG (nexus-brain), LLM Gateway (nexus-router), and Runner Gates (nexus-runner) independently.',
    file: 'standalone-clis.md',
  },
  {
    slug: 'unified-orchestration',
    title: 'Unified Autonomous Orchestration',
    summary:
      'End-to-end pipeline combining dynamic RAG, affinity routing, TDD harness, and continuous learning.',
    file: 'unified-orchestration.md',
  },
];
