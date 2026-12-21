import type { ProviderInfo, Task } from '../types/domain';
import { clockTime, formatSpan } from './missionTime';

/** A task in the "Next up" lane and why it is not running yet. */
export interface NextUpItem {
  task: Task;
  /** 1 for the task that starts first. */
  position: number;
  reason: string;
  /** `waiting` and `blocked` get the amber colour, `ready` the muted one. */
  tone: 'ready' | 'waiting' | 'blocked';
}

/** A task in the "Needs you" lane. */
export interface NeedsYouItem {
  task: Task;
  label: string;
  /** The last line of the task log, shortened. */
  detail: string;
}

const NEEDS_YOU_LABEL: Record<string, string> = {
  FAILED: 'FAILED',
  NO_PROVIDER: 'NO PROVIDER',
  TOO_LARGE: 'TOO LARGE',
};
const DAY_MS = 24 * 3600 * 1000;
const DETAIL_CHARS = 140;

function byQueueOrder(a: Task, b: Task): number {
  return (b.priority ?? 0) - (a.priority ?? 0) || a.createdAt.localeCompare(b.createdAt);
}

function titleOf(task: Task): string {
  return task.instruction.split('\n')[0].slice(0, 80);
}

/** The reason a queued or waiting task is not running now, and how to read it. */
function explain(
  task: Task,
  position: number,
  all: Task[],
  providers: ProviderInfo[],
  now: number,
): Pick<NextUpItem, 'reason' | 'tone'> {
  const open = (task.dependsOn ?? [])
    .map((id) => all.find((t) => t.id === id))
    .find((dep) => dep && dep.status !== 'COMPLETED');
  if (open)
    return {
      reason: `Blocked: waits for "${titleOf(open)}" (${open.status.toLowerCase()})`,
      tone: 'blocked',
    };
  if (task.waitUntil && new Date(task.waitUntil).getTime() > now) {
    const left = formatSpan(new Date(task.waitUntil).getTime() - now);
    return {
      reason: `Waits for the providers to recover until ${clockTime(task.waitUntil)} (in ${left})`,
      tone: 'waiting',
    };
  }
  const pinned = providers.find((p) => p.name === task.providerName && p.rateLimited);
  if (pinned) {
    const until = pinned.rateLimitedUntil ? ` until ${clockTime(pinned.rateLimitedUntil)}` : '';
    return {
      reason: `Waits for ${pinned.name}: cooling down${until}${pinned.cooldownReason ? ` (${pinned.cooldownReason})` : ''}`,
      tone: 'waiting',
    };
  }
  return { reason: `Queue position ${position}, starts when a slot is free`, tone: 'ready' };
}

/** The queued and waiting tasks in the order they start, each with the reason it is not running. */
export function nextUp(all: Task[], providers: ProviderInfo[], now: number): NextUpItem[] {
  return all
    .filter((t) => t.status === 'QUEUED' || t.status === 'WAITING')
    .sort(byQueueOrder)
    .map((task, i) => ({ task, position: i + 1, ...explain(task, i + 1, all, providers, now) }));
}

/** Failures of the last 24 hours that wait for a decision, the newest first. */
export function needsYou(all: Task[], now: number): NeedsYouItem[] {
  return all
    .filter((t) => t.status in NEEDS_YOU_LABEL && now - new Date(t.updatedAt).getTime() <= DAY_MS)
    .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
    .map((task) => {
      const last =
        (task.logs ?? '')
          .split('\n')
          .filter((l) => l.trim())
          .pop() ?? '';
      return { task, label: NEEDS_YOU_LABEL[task.status], detail: last.slice(0, DETAIL_CHARS) };
    });
}

/** The tasks that completed most recently, the newest first. */
export function recentlyFinished(all: Task[], limit = 5): Task[] {
  return all
    .filter((t) => t.status === 'COMPLETED')
    .sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))
    .slice(0, limit);
}
