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
  DiscoveredProvider,
} from './domain';
import { CONTRACT_VERSION } from './domain';
import { isWails, q, request } from './wailsCore';
import type { PromoteResult } from './wailsCore';

export { getApiToken, setApiToken, authHeaders } from './apiAuth';
export { isWails, q, request, getServerAddr } from './wailsCore';
export type { PromoteResult } from './wailsCore';
export * from './wailsBrain';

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
