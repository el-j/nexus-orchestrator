import type {
  BrainStatus,
  ContextResponse,
  ContextSection,
  ProjectKnowledge,
  AutoModeRequest,
  AutoModeRun,
} from './domain';
import { isWails, q, request } from './wailsCore';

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
