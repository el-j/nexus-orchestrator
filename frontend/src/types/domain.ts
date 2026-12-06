/** Task lifecycle status. */
export type TaskStatus =
  | 'DRAFT'
  | 'BACKLOG'
  | 'QUEUED'
  | 'WAITING'
  | 'PROCESSING'
  | 'COMPLETED'
  | 'FAILED'
  | 'CANCELLED'
  | 'TOO_LARGE'
  | 'NO_PROVIDER';

/** Task command: plan, execute or auto-routed. */
export type CommandType = 'plan' | 'execute' | 'auto';

/** A task as returned by the daemon. */
export interface Task {
  id: string;
  projectPath: string;
  targetFile: string;
  instruction: string;
  contextFiles: string[];
  modelId: string;
  providerHint: string;
  command: CommandType;
  status: TaskStatus;
  createdAt: string;
  updatedAt: string;
  retryCount?: number;
  /** When a WAITING task is queued again (ISO 8601): every provider is cooling down until then. */
  waitUntil?: string;
  logs: string;
  providerName?: string;
  /** The provider Nexus ran the task on; absent when an agent set the status or it has not run. */
  ranBy?: string;
  durationMs?: number;
  priority?: number;
  tags?: string[];
  role?: string;
  agentic?: boolean;
  maxAgentTurns?: number;
}

/** Fields accepted when submitting or drafting a task. */
export interface TaskInput {
  projectPath: string;
  targetFile: string;
  instruction: string;
  contextFiles?: string[];
  modelId?: string;
  providerHint?: string;
  command?: CommandType;
  priority?: number;
  tags?: string[];
  agentic?: boolean;
  maxAgentTurns?: number;
}

/** The contract version this frontend was built against; the daemon says whether it can serve it. */
export const CONTRACT_VERSION = '1.0.0';

/** One optional or planned ability of the daemon and whether this daemon has it. */
export interface DaemonCapability {
  name: string;
  supported: boolean;
  detail: string;
}

/** Verdict on the contract version a client announced. */
export interface ClientCompatibility {
  clientContract: string;
  compatible: boolean;
  reason?: string;
}

/** What the daemon is and can do: build, contract version, authentication mode and capabilities. */
export interface DaemonCapabilities {
  service: string;
  build: { version: string; commit: string; buildDate: string };
  apiVersion: string;
  auth: { active: 'none' | 'bearer'; modes: string[] };
  capabilities: DaemonCapability[];
  compatibility?: ClientCompatibility;
}

/** Liveness summary of one LLM backend. */
export interface ProviderInfo {
  name: string;
  active: boolean;
  activeModel: string;
  models: string[];
  baseURL?: string;
  error?: string;
  contextLimit?: number;
  timeoutSec?: number;
  lastChecked?: string;
  consecutiveFails?: number;
  /** True while the provider cools down after a rate limit, an exhausted quota or an overload. */
  rateLimited?: boolean;
  /** When a cooling-down provider is tried again (ISO 8601). */
  rateLimitedUntil?: string;
  /** Why the provider cools down, for example "anthropic: rate limited (429)". */
  cooldownReason?: string;
  /** The plan's own reading of its allowance, where the provider's client reports it. */
  quota?: {
    window: string;
    status: string;
    utilization: number;
    resetsAt?: string;
  };
}

/** Tokens and cost the models consumed, added up for one provider, model and role. */
export interface UsageSummary {
  provider: string;
  model?: string;
  role?: string;
  calls: number;
  inputTokens: number;
  outputTokens: number;
  cachedTokens?: number;
  costUSD?: number;
}

/** The usage ledger answer of `GET /api/usage`. */
export interface UsageReport {
  /** Start of the window (ISO 8601). */
  since: string;
  totals: UsageSummary;
  usage: UsageSummary[];
}

/** One candidate provider of a task, in the order routing would try it. */
export interface RoutingEntry {
  position: number;
  provider: string;
  model?: string;
  rung: number;
  coolingUntil?: string;
  cooldownReason?: string;
  utilization?: number;
}

/** What routing would do for a role in a project right now (`GET /api/routing`). */
export interface RoutingPreview {
  role?: string;
  ladder?: string[];
  quotaThreshold: number;
  order: RoutingEntry[];
}

/** A project's `.nexus/policy.json`: routing, token and rule settings (`GET/PUT /api/policy`). */
export interface ProjectPolicy {
  version?: number;
  verify?: string;
  maxFileLines?: number;
  testsFirst?: boolean;
  remember?: boolean;
  rules?: string[];
  /** Share (0 to 1) of a plan's allowance at which routing prefers the other providers. */
  quotaThreshold?: number;
  /** Models a role may use, cheapest first, as `provider/model` patterns. */
  ladder?: Record<string, string[]>;
  contextBudget?: number;
  historyBudget?: number;
  /** A task whose context files do not fit `contextBudget` fails instead of being trimmed. */
  contextStrict?: boolean;
  /** Daily token budget per provider name. */
  budgets?: Record<string, { dailyTokens: number }>;
  planFiles?: { plans?: string[]; tasks?: string[] };
}

/** The answer of `GET /api/policy`: the policy and whether the project has a policy file. */
export interface PolicyReply {
  found: boolean;
  policy: ProjectPolicy;
}

/** A saved provider configuration. */
export interface ProviderConfig {
  id: string;
  name: string;
  kind: 'lmstudio' | 'ollama' | 'openai' | 'anthropic' | 'gemini' | 'openaicompat' | 'cli';
  baseUrl: string;
  apiKey: string;
  model: string;
  enabled: boolean;
  createdAt: string;
  updatedAt: string;
}

/** Severity of a log entry. */
export type LogLevel = 'info' | 'warn' | 'error' | 'debug';

/** One daemon log line. */
export interface LogEntry {
  timestamp: string;
  level: LogLevel;
  source: string;
  message: string;
}

/** A provider found by the system scanner, not yet saved. */
export interface DiscoveredProvider {
  id: string;
  name: string;
  kind: string;
  method: 'port' | 'cli' | 'process';
  status: 'reachable' | 'installed' | 'running';
  baseUrl?: string;
  cliPath?: string;
  processName?: string;
  models?: string[];
  /** Models currently loaded in memory (Ollama /api/ps). Non-empty means actively in use. */
  activeModels?: string[];
  /** True when the provider is actively generating a response right now. */
  generating?: boolean;
  lastSeen: string;
}

/** How an AI session came to exist: registered over HTTP or discovered by VS Code. */
export type AISessionSource = 'mcp' | 'vscode' | 'http';
/** How recently an AI session was heard from. */
export type AISessionStatus = 'active' | 'idle' | 'disconnected';

/** An AI agent session known to the daemon. */
export interface AISession {
  id: string;
  source: AISessionSource;
  externalId?: string;
  agentName: string;
  projectPath?: string;
  status: AISessionStatus;
  lastActivity: string;
  routedTaskIds?: string[];
  delegatedToNexus?: boolean;
  agentCapabilities?: string[];
  createdAt: string;
  updatedAt: string;
  modelId?: string;
}

/** An agent found on the machine by the system scanner. */
export interface DiscoveredAgent {
  id: string;
  kind: string;
  name: string;
  detectionMethod: string;
  isRunning: boolean;
  lastSeen: string;
  mcpEndpoint?: string;
  configPath?: string;
  modelId?: string;
  workingDir?: string;
  parentAgentId?: string;
  subAgentIds?: string[];
}

/** Which convention a discovered plan file follows. */
export type PlanFileKind =
  | 'nexus'
  | 'claude-task'
  | 'markdown'
  | 'cursor'
  | 'mcp-config'
  | 'crewai'
  | 'claude';

/** A plan file found on disk. */
export interface DiscoveredPlanFile {
  id: string;
  path: string;
  kind: PlanFileKind;
  format: string;
  projectPath: string;
  summary?: string;
  lastModified: string;
  isActive: boolean;
}

/** Kind of an agent activity entry. */
export type ActivityType = 'message' | 'tool_use' | 'thinking' | 'file_edit' | 'generation';

/** One entry of an agent's activity stream. */
export interface AIActivity {
  id: string;
  sessionId?: string;
  agentName: string;
  activityType: ActivityType;
  summary: string;
  projectPath?: string;
  model?: string;
  tokensIn?: number;
  tokensOut?: number;
  timestamp: string;
  metadata?: Record<string, string>;
}

/** Daemon settings that can change without a restart. */
export interface RuntimeConfig {
  queueCap: number;
  apiTokenEnabled: boolean;
  mcpTokenEnabled: boolean;
  apiToken?: string;
  mcpToken?: string;
  defaultLadder?: Record<string, string[]>;
}

/** Partial update of the runtime config. */
export interface RuntimeConfigUpdate {
  queueCap?: number;
  apiToken?: string;
  mcpToken?: string;
  rotateApiToken?: boolean;
  rotateMcpToken?: boolean;
  defaultLadder?: Record<string, string[]>;
}

/** Size and health of the Context Brain. */
export interface BrainStatus {
  projectPath: string;
  initialized: boolean;
  entryCount: number;
  kindCounts: Record<string, number>;
  totalTokens: number;
  lastUpdated?: string;
}

/** Parameters of a project context request. */
export interface ContextQuery {
  projectPath: string;
  question?: string;
  maxTokens?: number;
}

/** One ranked section of project knowledge. */
export interface ContextSection {
  title?: string;
  topic?: string;
  kind: string;
  content: string;
  tokens: number;
  projectPath?: string;
  source?: string;
  tokenCount?: number;
  relevanceScore?: number;
}

/** Token-budgeted project context. */
export interface ContextResponse {
  projectPath: string;
  sections: ContextSection[];
  /** File paths the context suggests opening next. */
  suggestedFiles?: string[];
  /** Tokens used by `sections`. */
  tokensUsed: number;
  /** The budget the sections were assembled within. */
  tokenBudget: number;
  truncated: boolean;
}

/** One hit of a knowledge search. */
export type KnowledgeResult = ProjectKnowledge;

/** A stored knowledge entry. */
export interface ProjectKnowledge {
  id: string;
  projectPath: string;
  kind: string;
  topic: string;
  content: string;
  source?: string;
  tokenCount: number;
  relevanceScore: number;
  createdAt: string;
  updatedAt: string;
}

/** One entry of a knowledge export: what is stored, where it came from, and a hash of its content. */
export interface KnowledgeExportEntry {
  id: string;
  kind: string;
  topic: string;
  content: string;
  source?: string;
  contentHash: string;
  tokenCount: number;
  relevanceScore: number;
  createdAt: string;
  updatedAt: string;
}

/** Everything the brain knows about one project, as plain data. */
export interface KnowledgeExport {
  version: number;
  projectPath: string;
  exportedAt: string;
  count: number;
  entries: KnowledgeExportEntry[];
}

/** Selects knowledge entries to delete; set a filter or `all`. */
export interface KnowledgePurge {
  projectPath: string;
  kind?: string;
  /** A source, or a prefix ending in `*`, for example `file:*`. */
  source?: string;
  /** Only entries not updated for this many days. */
  olderThanDays?: number;
  all?: boolean;
}

/** How many entries a purge deleted. */
export interface KnowledgePurgeResult {
  deleted: number;
}

/** What a refresh found for one source of knowledge. */
export type KnowledgeRefreshStatus =
  | 'unchanged'
  | 'changed'
  | 'missing'
  | 'failed'
  | 'not-refreshable';

/** The state of one source in a refresh. */
export interface KnowledgeSourceReport {
  source: string;
  status: KnowledgeRefreshStatus;
  entries: number;
  added?: number;
  updated?: number;
  removed?: number;
  error?: string;
}

/** What a refresh found, and did unless it was a dry run. */
export interface KnowledgeRefresh {
  projectPath: string;
  dryRun: boolean;
  sources: KnowledgeSourceReport[];
  totalEntries: number;
  embeddedEntries: number;
  /** False means search is BM25 only: no embedding provider is configured. */
  hybridSearch: boolean;
  /** The sources that are missing or failed. */
  problems: number;
}

/** Current stage of a Project Auto-Mode run. */
export type AutoPhase =
  | 'syncing'
  | 'planning'
  | 'executing'
  | 'verifying'
  | 'repairing'
  | 'reviewing'
  | 'learning'
  | 'completed'
  | 'failed'
  | 'stopped';

/** Engineering workflow playbook for Project Auto-Mode. */
export type AutoPlaybook = 'feature' | 'bug-fix' | 'refactor' | 'investigate';

/** Request payload to start Project Auto-Mode. */
export interface AutoModeRequest {
  projectPath: string;
  goal?: string;
  playbook?: AutoPlaybook;
  reviewPanel?: boolean;
  verifyCommand?: string;
  maxTasks?: number;
  maxAgentTurns?: number;
  maxRepairAttempts?: number;
}

/** Live snapshot of a Project Auto-Mode run. */
export interface AutoModeRun {
  id: string;
  projectPath: string;
  goal?: string;
  playbook?: AutoPlaybook;
  reviewPanel?: boolean;
  phase: AutoPhase;
  activeRole?: string;
  providerName?: string;
  modelId?: string;
  taskIds: string[];
  completedTasks: number;
  failedTasks: number;
  repairAttempts?: number;
  learningsSaved?: number;
  summary?: string;
  error?: string;
  startedAt: string;
  updatedAt: string;
  finishedAt?: string;
}
