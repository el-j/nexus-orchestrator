import type {
  Task,
  TaskInput,
  ProviderInfo,
  DaemonCapabilities,
  UsageReport,
  RoutingPreview,
  PolicyReply,
  ProjectPolicy,
  ProviderConfig,
  AISession,
  TaskStatus,
  RuntimeConfig,
  RuntimeConfigUpdate,
  BrainStatus,
  ContextResponse,
  ContextSection,
  ProjectKnowledge,
  AutoModeRequest,
  AutoModeRun,
} from './domain';
import type { DiscoveredProvider } from './domain';
import { CONTRACT_VERSION } from './domain';

// Wails Go bindings are injected at runtime via window.go
declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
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
          SearchKnowledge(
            projectPath: string,
            query: string,
            limit: number,
          ): Promise<ContextSection[]>;
          InitProject(projectPath: string, claudeMDPath: string): Promise<BrainStatus>;
          ListKnowledge(projectPath: string, kind: string): Promise<ProjectKnowledge[]>;
          DeleteKnowledge(id: string): Promise<void>;
          GetFileMap(projectPath: string, focusArea: string): Promise<string[]>;
        };
      };
    };
  }
}

// Safe wrappers that fall back gracefully when not in Wails (browser dev mode)
const isWails = (): boolean => !!window.go?.main?.App;

const API_TOKEN_KEY = 'nexus:apiToken';

/** Reads the saved HTTP API bearer token from localStorage. */
export function getApiToken(): string {
  return localStorage.getItem(API_TOKEN_KEY) ?? '';
}

/** Saves or clears the HTTP API bearer token in localStorage. */
export function setApiToken(token: string): void {
  const trimmed = token.trim();
  if (trimmed) localStorage.setItem(API_TOKEN_KEY, trimmed);
  else localStorage.removeItem(API_TOKEN_KEY);
}

/** Builds request headers with Authorization: Bearer <token> when an API token is stored. */
export function authHeaders(extra?: Record<string, string>): Record<string, string> {
  const token = getApiToken();
  const headers: Record<string, string> = { ...(extra ?? {}) };
  if (token) headers.Authorization = `Bearer ${token}`;
  return headers;
}

/**
 * Calls the daemon's REST API (browser dev mode) and returns the parsed JSON body.
 * A non-2xx response throws an Error carrying the server's `{"error": "..."}`
 * message (or `HTTP <status>`), so callers can never mistake a 429/422/500 for
 * success. An empty body (204) yields undefined.
 */
async function request<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  const url = isWails() && path.startsWith('/') ? `${await getServerAddr()}${path}` : path;
  const headers = authHeaders(
    body === undefined ? undefined : { 'Content-Type': 'application/json' },
  );
  const r = await fetch(url, {
    method,
    ...(Object.keys(headers).length > 0 ? { headers } : {}),
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  });
  if (!r.ok) {
    let detail = `HTTP ${r.status}`;
    try {
      const data = (await r.json()) as { error?: unknown };
      if (typeof data.error === 'string' && data.error) detail = data.error;
    } catch {
      /* body was not JSON: keep the status line */
    }
    throw new Error(detail);
  }
  const text = await r.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

const q = encodeURIComponent;

/** Queues a task and returns its id. */
export async function submitTask(task: TaskInput): Promise<string> {
  if (isWails()) return window.go!.main!.App!.SubmitTask(task);
  // The REST API answers {"task_id": "...", "status": "QUEUED"}.
  return (await request<{ task_id: string }>('POST', '/api/tasks', task)).task_id;
}

/** Fetches one task by id. */
export async function getTask(id: string): Promise<Task> {
  if (isWails()) return window.go!.main!.App!.GetTask(id);
  return request<Task>('GET', `/api/tasks/${q(id)}`);
}

/** Lists tasks that are queued or running. */
export async function getQueue(): Promise<Task[]> {
  if (isWails()) return window.go!.main!.App!.GetQueue();
  return request<Task[]>('GET', '/api/tasks');
}

/** Lists every task including finished ones. */
export async function getAllTasks(): Promise<Task[]> {
  if (isWails()) return (await window.go!.main!.App!.GetAllTasks()) ?? [];
  return request<Task[]>('GET', '/api/tasks/all');
}

/** Asks the daemon what it is and can do; `clientContract` (default: this build's) adds a compatibility verdict. */
export async function getCapabilities(
  clientContract: string = CONTRACT_VERSION,
): Promise<DaemonCapabilities> {
  if (isWails()) return window.go!.main!.App!.GetCapabilities(clientContract);
  const query = clientContract ? `?clientContract=${encodeURIComponent(clientContract)}` : '';
  return request<DaemonCapabilities>('GET', `/api/capabilities${query}`);
}

/** Lists registered providers with liveness. */
export async function getProviders(): Promise<ProviderInfo[]> {
  if (isWails()) return window.go!.main!.App!.GetProviders();
  return request<ProviderInfo[]>('GET', '/api/providers');
}

/** Reads the usage ledger: tokens and cost per provider, model and role since `since` (24h, 7d, all), optionally filtered by projectPath. */
export async function getUsage(since = '24h', projectPath?: string | null): Promise<UsageReport> {
  const p = projectPath ? `&projectPath=${q(projectPath)}` : '';
  return request<UsageReport>('GET', `/api/usage?since=${q(since)}${p}`);
}

/** Previews how routing would order candidate providers for a role in a project right now. */
export async function getRouting(projectPath: string, role = ''): Promise<RoutingPreview> {
  const query = `projectPath=${q(projectPath)}${role ? `&role=${q(role)}` : ''}`;
  return request<RoutingPreview>('GET', `/api/routing?${query}`);
}

/** Reads a project's `.nexus/policy.json`; `found` is false when the project has none. */
export async function getPolicy(projectPath: string): Promise<PolicyReply> {
  return request<PolicyReply>('GET', `/api/policy?projectPath=${q(projectPath)}`);
}

/** Validates and writes a project's `.nexus/policy.json`; it applies to the next task. */
export async function setPolicy(projectPath: string, policy: ProjectPolicy): Promise<PolicyReply> {
  return request<PolicyReply>('PUT', `/api/policy?projectPath=${q(projectPath)}`, policy);
}

/** Cancels a queued or running task. */
export async function cancelTask(id: string): Promise<void> {
  if (isWails()) return window.go!.main!.App!.CancelTask(id);
  await request('DELETE', `/api/tasks/${q(id)}`);
}

/** Saves a provider configuration and activates it. */
export async function addProviderConfig(cfg: Partial<ProviderConfig>): Promise<ProviderConfig> {
  if (isWails()) return window.go!.main!.App!.AddProviderConfig(cfg);
  return request<ProviderConfig>('POST', '/api/providers/config', cfg);
}

/** Lists saved provider configurations. */
export async function listProviderConfigs(): Promise<ProviderConfig[]> {
  if (isWails()) return window.go!.main!.App!.ListProviderConfigs();
  return request<ProviderConfig[]>('GET', '/api/providers/config');
}

/** Updates a saved provider configuration. */
export async function updateProviderConfig(cfg: ProviderConfig): Promise<ProviderConfig> {
  if (isWails()) return window.go!.main!.App!.UpdateProviderConfig(cfg);
  return request<ProviderConfig>('PUT', `/api/providers/config/${q(cfg.id)}`, cfg);
}

/** Deletes a saved provider configuration. */
export async function removeProviderConfig(id: string): Promise<void> {
  if (isWails()) return window.go!.main!.App!.RemoveProviderConfig(id);
  await request('DELETE', `/api/providers/config/${q(id)}`);
}

/** Lists providers found by the scanner. */
export async function getDiscoveredProviders(): Promise<DiscoveredProvider[]> {
  if (isWails()) return window.go!.main!.App!.GetDiscoveredProviders();
  return request<DiscoveredProvider[]>('GET', '/api/providers/discovered');
}

/** Runs a provider scan now and returns what it found. */
export async function triggerScan(): Promise<void> {
  if (isWails()) return window.go!.main!.App!.TriggerScan();
  await request('POST', '/api/providers/discovered/scan');
}

/** Creates a draft task that is not queued. */
export async function createDraft(task: Partial<Task>): Promise<string> {
  if (isWails()) return window.go!.main!.App!.CreateDraft(task);
  return (await request<{ id: string }>('POST', '/api/tasks/draft', task)).id;
}

/** Lists drafts and backlog tasks, optionally for one project. */
export async function getBacklog(projectPath: string): Promise<Task[]> {
  if (isWails()) return (await window.go!.main!.App!.GetBacklog(projectPath)) ?? [];
  const query = projectPath ? `?project=${q(projectPath)}` : '';
  return (await request<Task[] | null>('GET', `/api/tasks/backlog${query}`)) ?? [];
}

/** Outcome of promoting a draft: `promoted` is false (with a `warning`) when it stayed in the backlog. */
export interface PromoteResult {
  promoted: boolean;
  warning?: string;
}

/** Moves a draft into the execution queue. */
export async function promoteTask(id: string): Promise<PromoteResult> {
  if (isWails()) return window.go!.main!.App!.PromoteTask(id);
  return request<PromoteResult>('POST', `/api/tasks/${q(id)}/promote`);
}

/** Patches the mutable fields of a task. */
export async function updateTask(id: string, updates: Partial<Task>): Promise<Task> {
  if (isWails()) return window.go!.main!.App!.UpdateTask(id, updates);
  return request<Task>('PUT', `/api/tasks/${q(id)}`, updates);
}

/** Lists AI sessions known to the daemon. */
export async function listAISessions(): Promise<AISession[]> {
  if (isWails()) return window.go!.main!.App!.ListAISessions();
  return request<AISession[]>('GET', '/api/ai-sessions');
}

/** Registers an AI session and returns it. */
export async function registerAISession(
  session: Omit<AISession, 'id' | 'createdAt' | 'updatedAt'>,
): Promise<AISession> {
  if (isWails()) return window.go!.main!.App!.RegisterAISession(session as AISession);
  return request<AISession>('POST', '/api/ai-sessions', session);
}

/** Returns the base HTTP URL of the embedded API server (e.g. http://127.0.0.1:63987). */
export async function getServerAddr(): Promise<string> {
  if (isWails()) {
    try {
      return await window.go!.main!.App!.GetServerAddr();
    } catch {
      // Older binary or binding not yet available — fall back to the default embedded address.
      return 'http://127.0.0.1:63987';
    }
  }
  // Served by the daemon itself (it puts a <base href> into index.html): its own origin, whatever
  // host and port it was started on. Otherwise browser dev mode: VITE_SERVER_URL or the default.
  if (document.querySelector('base')) return window.location.origin;
  return import.meta.env.VITE_SERVER_URL ?? 'http://127.0.0.1:63987';
}

/** Keeps a session alive. Failures are expected while the daemon is down, so they only warn. */
export async function heartbeatAISession(id: string): Promise<void> {
  try {
    if (isWails()) await window.go!.main!.App!.HeartbeatAISession(id);
    else await request('POST', `/api/ai-sessions/${q(id)}/heartbeat`);
  } catch (e) {
    console.warn('heartbeatAISession: failed:', e);
  }
}

/** Removes an AI session. */
export async function deregisterAISession(id: string): Promise<void> {
  if (isWails()) return window.go!.main!.App!.DeregisterAISession(id);
  await request('DELETE', `/api/ai-sessions/${q(id)}`);
}

/** Marks an AI session as delegated to Nexus and returns the delegation instruction. */
export async function delegateToNexus(
  id: string,
): Promise<{ instruction: string; sessionId: string }> {
  return request<{ instruction: string; sessionId: string }>(
    'POST',
    `/api/ai-sessions/${q(id)}/delegate`,
  );
}

/** Terminates an external AI session process. */
export async function terminateAISession(id: string, force = false): Promise<void> {
  await request('POST', `/api/ai-sessions/${q(id)}/terminate`, { force });
}

/** Deletes sessions that disconnected, returning how many. */
export async function purgeDisconnectedSessions(): Promise<number> {
  if (isWails()) return window.go!.main!.App!.PurgeDisconnectedSessions();
  const data = await request<{ deleted?: number }>('DELETE', '/api/ai-sessions');
  return data?.deleted ?? 0;
}

/** Lets an external agent claim a queued task. */
export async function claimTask(taskID: string, sessionID: string): Promise<Task> {
  if (isWails()) return window.go!.main!.App!.ClaimTask(taskID, sessionID);
  return request<Task>('POST', `/api/tasks/${q(taskID)}/claim`, { sessionId: sessionID });
}

/** Lets an external agent report the outcome of a claimed task. */
export async function updateTaskStatus(
  taskID: string,
  sessionID: string,
  status: TaskStatus,
  logs: string,
): Promise<Task> {
  if (isWails()) return window.go!.main!.App!.UpdateTaskStatus(taskID, sessionID, status, logs);
  return request<Task>('PUT', `/api/tasks/${q(taskID)}/status`, {
    sessionId: sessionID,
    status,
    logs,
  });
}

/** Reads the runtime configuration. */
export async function getRuntimeConfig(): Promise<RuntimeConfig> {
  if (isWails()) return window.go!.main!.App!.GetRuntimeConfig();
  return request<RuntimeConfig>('GET', '/api/config');
}

/** Applies and persists runtime configuration changes. */
export async function updateRuntimeConfig(update: RuntimeConfigUpdate): Promise<RuntimeConfig> {
  if (isWails()) return window.go!.main!.App!.UpdateRuntimeConfig(update);
  return request<RuntimeConfig>('PUT', '/api/config', update);
}

/** Ingests a project's documentation into the Context Brain. */
export async function ingestKnowledge(projectPath: string, filePath: string): Promise<number> {
  if (isWails()) return window.go!.main!.App!.IngestKnowledge(projectPath, filePath);
  const data = await request<{ ingestedSections: number }>('POST', '/api/brain/ingest', {
    projectPath,
    filePath,
  });
  return data.ingestedSections;
}

/**
 * Ingests markdown the user picked in the UI. A browser File has no path the daemon
 * could read, so its content travels in the request instead.
 */
export async function ingestContent(
  projectPath: string,
  name: string,
  content: string,
): Promise<number> {
  if (isWails()) return window.go!.main!.App!.IngestContent(projectPath, name, content);
  const data = await request<{ ingestedSections: number }>('POST', '/api/brain/ingest-content', {
    projectPath,
    name,
    content,
  });
  return data.ingestedSections;
}

/** Reports the Context Brain state for a project. */
export async function getBrainStatus(projectPath: string): Promise<BrainStatus> {
  if (isWails()) return window.go!.main!.App!.GetBrainStatus(projectPath);
  return request<BrainStatus>('GET', `/api/brain/status?projectPath=${q(projectPath)}`);
}

/** Fetches token-budgeted context for a project. */
export async function getProjectContext(
  projectPath: string,
  maxTokens: number,
): Promise<ContextResponse> {
  if (isWails()) return window.go!.main!.App!.GetProjectContext(projectPath, maxTokens);
  return request<ContextResponse>('POST', '/api/brain/context', { projectPath, maxTokens });
}

/** Fetches context focused on a query or file. */
export async function getFocusedContext(
  projectPath: string,
  question: string,
  maxTokens: number,
): Promise<ContextResponse> {
  if (isWails()) return window.go!.main!.App!.GetFocusedContext(projectPath, question, maxTokens);
  return request<ContextResponse>('POST', '/api/brain/focused-context', {
    projectPath,
    question,
    maxTokens,
  });
}

/** Full-text searches a project's knowledge. */
export async function searchKnowledge(
  projectPath: string,
  query: string,
  limit: number,
): Promise<ContextSection[]> {
  if (isWails()) return window.go!.main!.App!.SearchKnowledge(projectPath, query, limit);
  // The REST API wraps the hits: {"results": [...]}.
  const data = await request<{ results?: ContextSection[] | null }>(
    'GET',
    `/api/brain/search?projectPath=${q(projectPath)}&q=${q(query)}&limit=${limit}`,
  );
  return data.results ?? [];
}

/** Initialises the knowledge base for a project. */
export async function initProject(projectPath: string, claudeMDPath = ''): Promise<BrainStatus> {
  if (isWails()) return window.go!.main!.App!.InitProject(projectPath, claudeMDPath);
  return request<BrainStatus>('POST', '/api/brain/init', { projectPath, claudeMDPath });
}

/** Lists stored knowledge entries. */
export async function listKnowledge(projectPath: string, kind = ''): Promise<ProjectKnowledge[]> {
  if (isWails()) return window.go!.main!.App!.ListKnowledge(projectPath, kind);
  const query = `projectPath=${q(projectPath)}${kind ? `&kind=${q(kind)}` : ''}`;
  return (await request<ProjectKnowledge[] | null>('GET', `/api/brain/knowledge?${query}`)) ?? [];
}

/** Deletes a knowledge entry. */
export async function deleteKnowledge(id: string): Promise<void> {
  if (isWails()) return window.go!.main!.App!.DeleteKnowledge(id);
  await request('DELETE', `/api/brain/knowledge/${q(id)}`);
}

/** Returns the project file map. */
export async function getFileMap(projectPath: string, focusArea = ''): Promise<string[]> {
  if (isWails()) return window.go!.main!.App!.GetFileMap(projectPath, focusArea);
  const query = `projectPath=${q(projectPath)}${focusArea ? `&focusArea=${q(focusArea)}` : ''}`;
  const data = await request<{ filePaths?: string[] | null }>(
    'GET',
    `/api/brain/file-map?${query}`,
  );
  return data.filePaths ?? [];
}

/** Starts a Project Auto-Mode run via the daemon REST API. */
export async function startAutoMode(req: AutoModeRequest): Promise<AutoModeRun> {
  return request<AutoModeRun>('POST', '/api/auto/start', req);
}

/** Lists Auto-Mode runs, optionally filtered to one project. */
export async function listAutoModeRuns(projectPath?: string | null): Promise<AutoModeRun[]> {
  const qs = projectPath ? `?projectPath=${q(projectPath)}` : '';
  return (await request<AutoModeRun[] | null>('GET', `/api/auto${qs}`)) ?? [];
}

/** Stops an active Project Auto-Mode run. */
export async function stopAutoMode(id: string): Promise<void> {
  await request('POST', `/api/auto/${q(id)}/stop`);
}
