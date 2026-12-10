import type {
  KnowledgeExport,
  KnowledgePurge,
  KnowledgePurgeResult,
  KnowledgeRefresh,
} from './domain';
import { isWails, q, request } from './wailsCore';

/** Exports every knowledge entry of a project with its source and a content hash. */
export async function exportKnowledge(projectPath: string): Promise<KnowledgeExport> {
  if (isWails()) return window.go!.main!.App!.ExportKnowledge(projectPath);
  return request<KnowledgeExport>('GET', `/api/brain/export?projectPath=${q(projectPath)}`);
}

/** Deletes the knowledge entries a filter selects (or all of a project with `all`). */
export async function purgeKnowledge(purge: KnowledgePurge): Promise<KnowledgePurgeResult> {
  if (isWails()) return window.go!.main!.App!.PurgeKnowledge(purge);
  return request<KnowledgePurgeResult>('POST', '/api/brain/knowledge/purge', purge);
}

/** Re-reads the files a project's knowledge came from; with `dryRun` it only reports. */
export async function refreshKnowledge(
  projectPath: string,
  dryRun = false,
): Promise<KnowledgeRefresh> {
  if (isWails()) return window.go!.main!.App!.RefreshKnowledge(projectPath, dryRun);
  return request<KnowledgeRefresh>('POST', '/api/brain/refresh', { projectPath, dryRun });
}
