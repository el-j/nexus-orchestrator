import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { defineComponent } from 'vue';
import { mount, flushPromises } from '@vue/test-utils';
import { useMissionHistory } from './useMissionHistory';
import * as api from '../types/wails';
import type { Task } from '../types/domain';

vi.mock('../types/wails', () => ({ getAllTasks: vi.fn() }));

const iso = (minAgo: number) => new Date(Date.now() - minAgo * 60_000).toISOString();
const task = (id: string, status: Task['status'], minAgo: number, projectPath = '/a'): Task =>
  ({ id, status, updatedAt: iso(minAgo), projectPath }) as Task;

function host(inProject = <T>(l: T[]) => l) {
  let h!: ReturnType<typeof useMissionHistory>;
  const w = mount(
    defineComponent({
      setup() {
        h = useMissionHistory(inProject);
        return () => null;
      },
    }),
  );
  return { w, h: () => h };
}

describe('useMissionHistory', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.mocked(api.getAllTasks)
      .mockReset()
      .mockResolvedValue([
        task('c1', 'COMPLETED', 5),
        task('f1', 'FAILED', 10),
        task('x1', 'CANCELLED', 20),
        task('c2', 'COMPLETED', 600),
        task('q1', 'QUEUED', 1),
      ]);
  });
  afterEach(() => vi.useRealTimers());

  it('loads finished tasks and the recent ones of the last hour', async () => {
    const { h } = host();
    await flushPromises();
    expect(h().finished.value.map((t) => t.id)).toEqual(['c1', 'f1', 'x1', 'c2']);
    expect(h().recentHistory.value.map((t) => t.id)).toEqual(['c1', 'f1']);
    expect(h().displayedHistory.value.map((t) => t.id)).toEqual(['c1', 'f1']);
  });

  it('shows everything finished with a filter once expanded', async () => {
    const { h } = host();
    await flushPromises();
    h().showAllHistory.value = true;
    expect(h().displayedHistory.value).toHaveLength(4);
    h().historyFilter.value = 'CANCELLED';
    expect(h().displayedHistory.value.map((t) => t.id)).toEqual(['x1']);
  });

  it('narrows to a project, treats an empty answer as none, keeps the list when a load fails, and reloads every 30 s', async () => {
    const { h, w } = host((l) => l.filter((t) => (t as Task).projectPath === '/b'));
    await flushPromises();
    expect(h().displayedHistory.value).toEqual([]);
    vi.mocked(api.getAllTasks).mockResolvedValueOnce(null as never);
    await h().refreshHistory();
    expect(h().finished.value).toEqual([]);
    vi.mocked(api.getAllTasks).mockResolvedValueOnce([task('c1', 'COMPLETED', 5)]);
    await h().refreshHistory();
    vi.mocked(api.getAllTasks).mockRejectedValueOnce(new Error('down'));
    await h().refreshHistory();
    expect(h().finished.value).toHaveLength(1);
    const calls = vi.mocked(api.getAllTasks).mock.calls.length;
    await vi.advanceTimersByTimeAsync(30_000);
    expect(vi.mocked(api.getAllTasks).mock.calls.length).toBe(calls + 1);
    w.unmount();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(vi.mocked(api.getAllTasks).mock.calls.length).toBe(calls + 1);
  });
});
