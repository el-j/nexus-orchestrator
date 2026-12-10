import type {
  Task,
  TaskInput,
  ProviderInfo,
  DaemonCapabilities,
  ProviderConfig,
  AISession,
  TaskStatus,
  RuntimeConfig,
  RuntimeConfigUpdate,
  BrainStatus,
  ContextResponse,
  ContextSection,
  ProjectKnowledge,
  KnowledgeExport,
  KnowledgePurge,
  KnowledgePurgeResult,
  KnowledgeRefresh,
} from './domain';
import type { DiscoveredProvider } from './domain';
import type { PromoteResult } from './wailsCore';

/**
 * The methods of the Go `App` that the desktop app binds to the frontend (service `main.App`).
 * `binding_parity_test.go` keeps this list and the Go methods in step.
 */
export interface AppBindings {
  SubmitTask(task: TaskInput): Promise<string>;
  GetTask(id: string): Promise<Task>;
  GetQueue(): Promise<Task[]>;
  GetAllTasks(): Promise<Task[]>;
  GetProviders(): Promise<ProviderInfo[]>;
  GetCapabilities(clientContract: string): Promise<DaemonCapabilities>;
  CancelTask(id: string): Promise<void>;
  AddProviderConfig(cfg: Partial<ProviderConfig>): Promise<ProviderConfig>;
  ListProviderConfigs(): Promise<ProviderConfig[]>;
  UpdateProviderConfig(cfg: ProviderConfig): Promise<ProviderConfig>;
  RemoveProviderConfig(id: string): Promise<void>;
  GetDiscoveredProviders(): Promise<DiscoveredProvider[]>;
  TriggerScan(): Promise<void>;
  CreateDraft(task: Partial<Task>): Promise<string>;
  GetBacklog(projectPath: string): Promise<Task[]>;
  PromoteTask(id: string): Promise<PromoteResult>;
  UpdateTask(id: string, updates: Partial<Task>): Promise<Task>;
  ListAISessions(): Promise<AISession[]>;
  RegisterAISession(session: AISession): Promise<AISession>;
  DeregisterAISession(id: string): Promise<void>;
  PurgeDisconnectedSessions(): Promise<number>;
  GetServerAddr(): Promise<string>;
  HeartbeatAISession(id: string): Promise<void>;
  ClaimTask(taskID: string, sessionID: string): Promise<Task>;
  UpdateTaskStatus(
    taskID: string,
    sessionID: string,
    status: TaskStatus,
    logs: string,
  ): Promise<Task>;
  GetRuntimeConfig(): Promise<RuntimeConfig>;
  UpdateRuntimeConfig(update: RuntimeConfigUpdate): Promise<RuntimeConfig>;
  IngestKnowledge(projectPath: string, filePath: string): Promise<number>;
  IngestContent(projectPath: string, name: string, content: string): Promise<number>;
  GetBrainStatus(projectPath: string): Promise<BrainStatus>;
  GetProjectContext(projectPath: string, maxTokens: number): Promise<ContextResponse>;
  GetFocusedContext(
    projectPath: string,
    question: string,
    maxTokens: number,
  ): Promise<ContextResponse>;
  SearchKnowledge(projectPath: string, query: string, limit: number): Promise<ContextSection[]>;
  InitProject(projectPath: string, claudeMDPath: string): Promise<BrainStatus>;
  ListKnowledge(projectPath: string, kind: string): Promise<ProjectKnowledge[]>;
  DeleteKnowledge(id: string): Promise<void>;
  GetFileMap(projectPath: string, focusArea: string): Promise<string[]>;
  ExportKnowledge(projectPath: string): Promise<KnowledgeExport>;
  PurgeKnowledge(purge: KnowledgePurge): Promise<KnowledgePurgeResult>;
  RefreshKnowledge(projectPath: string, dryRun: boolean): Promise<KnowledgeRefresh>;
}
