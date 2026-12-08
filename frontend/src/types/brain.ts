// Types of the Context Brain, its knowledge entries and Project Auto-Mode.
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
