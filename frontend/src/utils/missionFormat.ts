import type { AISession } from '../types/domain';

/** Age of a timestamp for the task lists: "just now", "5m ago", "3h ago", or the date after a day. */
export function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  if (diff < 60_000) return 'just now';
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)}m ago`;
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)}h ago`;
  return new Date(iso).toLocaleDateString();
}

/** A run time in milliseconds as "340ms" or "1.5s"; nothing when it is unknown. */
export function formatDuration(ms?: number): string {
  if (!ms) return '';
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}

/** A context window in tokens as "8k ctx". */
export function formatContextLimit(limit: number): string {
  return `${Math.round(limit / 1024)}k ctx`;
}

/** The session state for a badge: "active", "disconnected", or how long an idle one has been quiet. */
export function formatSessionStatus(session: AISession): string {
  if (session.status === 'active') return 'active';
  if (session.status === 'disconnected') return 'disconnected';
  // idle — show how long
  const diff = Date.now() - new Date(session.lastActivity).getTime();
  if (diff < 60_000) return 'active';
  return `idle ${Math.floor(diff / 60_000)}m`;
}
