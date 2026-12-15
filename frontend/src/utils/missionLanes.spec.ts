import { describe, it, expect } from 'vitest';
import { needsYou, nextUp, recentlyFinished } from './missionLanes';
import type { ProviderInfo, Task } from '../types/domain';

const NOW = new Date('2026-12-15T12:00:00Z').getTime();
const iso = (minAgo: number) => new Date(NOW - minAgo * 60_000).toISOString();

function task(over: Partial<Task>): Task {
  return {
    id: 't',
    projectPath: '/p',
    targetFile: '',
    instruction: 'do it',
    contextFiles: [],
    modelId: '',
    providerHint: '',
    command: 'auto',
    status: 'QUEUED',
    createdAt: iso(60),
    updatedAt: iso(60),
    logs: '',
    ...over,
  };
}
const provider = (over: Partial<ProviderInfo>): ProviderInfo => ({
  name: 'Claude',
  active: true,
  activeModel: 'opus',
  models: [],
  ...over,
});

describe('nextUp', () => {
  it('lists queued and waiting tasks by priority, then age, with a position', () => {
    const items = nextUp(
      [
        task({ id: 'old', createdAt: iso(50) }),
        task({ id: 'new', createdAt: iso(10) }),
        task({ id: 'urgent', createdAt: iso(5), priority: 5 }),
        task({ id: 'done', status: 'COMPLETED' }),
        task({ id: 'wait', status: 'WAITING', createdAt: iso(1) }),
      ],
      [],
      NOW,
    );
    expect(items.map((i) => [i.task.id, i.position])).toEqual([
      ['urgent', 1],
      ['old', 2],
      ['new', 3],
      ['wait', 4],
    ]);
    expect(items[1]).toMatchObject({
      tone: 'ready',
      reason: 'Queue position 2, starts when a slot is free',
    });
  });

  it('says a task is blocked by an unfinished dependency, but not by a finished one', () => {
    const run = task({ id: 'run', status: 'PROCESSING', instruction: 'Build the API\nmore' });
    const blocked = task({ id: 'b', dependsOn: ['run'] });
    const free = task({ id: 'f', dependsOn: ['ok', 'ghost'], createdAt: iso(1) });
    const ok = task({ id: 'ok', status: 'COMPLETED' });
    const items = nextUp([run, blocked, free, ok], [], NOW);
    expect(items[0]).toMatchObject({
      tone: 'blocked',
      reason: 'Blocked: waits for "Build the API" (processing)',
    });
    expect(items[1].tone).toBe('ready');
  });

  it('shows the time a waiting task resumes, and ignores a time that has passed', () => {
    const future = new Date(NOW + 38 * 60_000).toISOString();
    const [w] = nextUp([task({ status: 'WAITING', waitUntil: future })], [], NOW);
    expect(w.tone).toBe('waiting');
    expect(w.reason).toMatch(/^Waits for the providers to recover until \d\d:\d\d \(in 38m\)$/);
    const [past] = nextUp([task({ waitUntil: iso(5) })], [], NOW);
    expect(past.tone).toBe('ready');
  });

  it('says a task waits for its pinned provider while that one cools down', () => {
    const until = new Date(NOW + 20 * 60_000).toISOString();
    const [a] = nextUp(
      [task({ providerName: 'Claude' })],
      [
        provider({
          rateLimited: true,
          rateLimitedUntil: until,
          cooldownReason: 'rate limited (429)',
        }),
      ],
      NOW,
    );
    expect(a.tone).toBe('waiting');
    expect(a.reason).toMatch(
      /^Waits for Claude: cooling down until \d\d:\d\d \(rate limited \(429\)\)$/,
    );
    const [b] = nextUp([task({ providerName: 'Claude' })], [provider({ rateLimited: true })], NOW);
    expect(b.reason).toBe('Waits for Claude: cooling down');
    const [c] = nextUp([task({ providerName: 'Claude' })], [provider({})], NOW);
    expect(c.tone).toBe('ready');
  });
});

describe('needsYou', () => {
  it('lists failures of the last day, newest first, with the last log line', () => {
    const items = needsYou(
      [
        task({
          id: 'a',
          status: 'FAILED',
          updatedAt: iso(30),
          logs: 'start\n\nverification failed 3 of 3\n',
        }),
        task({
          id: 'b',
          status: 'NO_PROVIDER',
          updatedAt: iso(10),
          logs: undefined as unknown as string,
        }),
        task({ id: 'c', status: 'TOO_LARGE', updatedAt: iso(20), logs: 'x'.repeat(300) }),
        task({ id: 'old', status: 'FAILED', updatedAt: iso(25 * 60) }),
        task({ id: 'ok', status: 'COMPLETED', updatedAt: iso(1) }),
        task({ id: 'cancelled', status: 'CANCELLED', updatedAt: iso(1) }),
      ],
      NOW,
    );
    expect(items.map((i) => [i.task.id, i.label])).toEqual([
      ['b', 'NO PROVIDER'],
      ['c', 'TOO LARGE'],
      ['a', 'FAILED'],
    ]);
    expect(items[0].detail).toBe('');
    expect(items[1].detail).toHaveLength(140);
    expect(items[2].detail).toBe('verification failed 3 of 3');
  });
});

describe('recentlyFinished', () => {
  it('returns the newest completed tasks up to the limit', () => {
    const all = Array.from({ length: 7 }, (_, i) =>
      task({ id: `c${i}`, status: 'COMPLETED', updatedAt: iso(i) }),
    );
    all.push(task({ id: 'f', status: 'FAILED', updatedAt: iso(0) }));
    expect(recentlyFinished(all).map((t) => t.id)).toEqual(['c0', 'c1', 'c2', 'c3', 'c4']);
    expect(recentlyFinished(all, 2)).toHaveLength(2);
  });
});
