import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { defineComponent } from 'vue';
import { mount, flushPromises } from '@vue/test-utils';
import type { Mission } from '../types/domain';

type Handler = (e: { type: string }) => void;
const sse = vi.hoisted(() => ({ handlers: new Set<Handler>() }));
vi.mock('./useGlobalSSE', () => ({
  useGlobalSSE: () => ({
    on: (_t: string, h: Handler) => sse.handlers.add(h),
    off: (_t: string, h: Handler) => sse.handlers.delete(h),
  }),
}));
vi.mock('../types/wails', () => ({ getMissions: vi.fn() }));

import { STALL_MS, useMissions } from './useMissions';
import * as wails from '../types/wails';

const START = new Date('2026-12-15T12:00:00Z');
const mission = (over: Partial<Mission> = {}): Mission => ({
  taskId: 't1',
  title: 'Do it',
  projectPath: '/p',
  phase: 'working',
  verify: 'none',
  startedAt: START.toISOString(),
  lastActivityAt: START.toISOString(),
  tail: ['a'],
  ...over,
});
const send = (type: string) => sse.handlers.forEach((h) => h({ type }));

function host(stall?: number) {
  let api!: ReturnType<typeof useMissions>;
  const w = mount(
    defineComponent({
      setup() {
        api = useMissions(stall);
        return () => null;
      },
    }),
  );
  return { w, api: () => api };
}

describe('useMissions', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(START);
    sse.handlers.clear();
    vi.mocked(wails.getMissions).mockReset().mockResolvedValue([mission()]);
  });
  afterEach(() => vi.useRealTimers());

  it('loads on mount and works out elapsed time against a clock that ticks every second', async () => {
    const { api } = host();
    await flushPromises();
    expect(api().loading.value).toBe(false);
    expect(api().missions.value[0]).toMatchObject({
      taskId: 't1',
      elapsedMs: 0,
      idleMs: 0,
      stalled: false,
    });
    await vi.advanceTimersByTimeAsync(4000);
    expect(api().missions.value[0].elapsedMs).toBe(4000);
    expect(api().now.value).toBe(START.getTime() + 4000);
  });

  it('marks a mission as stalled after the threshold without activity', async () => {
    const { api } = host();
    await flushPromises();
    vi.mocked(wails.getMissions).mockResolvedValue([mission()]);
    await vi.advanceTimersByTimeAsync(STALL_MS - 1000);
    expect(api().missions.value[0].stalled).toBe(false);
    await vi.advanceTimersByTimeAsync(2000);
    expect(api().missions.value[0]).toMatchObject({ stalled: true });
    const custom = host(1000);
    await flushPromises();
    await vi.advanceTimersByTimeAsync(2000);
    expect(custom.api().missions.value[0].stalled).toBe(true);
  });

  it('tolerates a mission without a tail and a clock ahead of the daemon', async () => {
    vi.mocked(wails.getMissions).mockResolvedValue([
      mission({
        tail: undefined as unknown as string[],
        startedAt: new Date(START.getTime() + 9000).toISOString(),
        lastActivityAt: new Date(START.getTime() + 9000).toISOString(),
      }),
    ]);
    const { api } = host();
    await flushPromises();
    expect(api().missions.value[0]).toMatchObject({ tail: [], elapsedMs: 0, idleMs: 0 });
  });

  it('reads the list again on progress, chunk and status events, at most every 750 ms', async () => {
    host();
    await flushPromises();
    const calls = () => vi.mocked(wails.getMissions).mock.calls.length;
    expect(calls()).toBe(1);
    send('mission.progress');
    expect(calls()).toBe(2);
    send('task.chunk');
    send('task.completed');
    expect(calls()).toBe(2);
    await vi.advanceTimersByTimeAsync(750);
    expect(calls()).toBe(3);
    await vi.advanceTimersByTimeAsync(750);
    expect(calls()).toBe(3);
    send('log');
    send('activity');
    expect(calls()).toBe(3);
    send('task.queued');
    expect(calls()).toBe(4);
  });

  it('polls every five seconds as a safety net', async () => {
    host();
    await flushPromises();
    await vi.advanceTimersByTimeAsync(5000);
    expect(wails.getMissions).toHaveBeenCalledTimes(2);
  });

  it('keeps the last missions and the message when a load fails, then recovers', async () => {
    const { api } = host();
    await flushPromises();
    vi.mocked(wails.getMissions).mockRejectedValueOnce(new Error('HTTP 503'));
    await api().refresh();
    expect(api().error.value).toBe('HTTP 503');
    expect(api().missions.value).toHaveLength(1);
    vi.mocked(wails.getMissions).mockRejectedValueOnce('odd');
    await api().refresh();
    expect(api().error.value).toBe('Failed to load missions');
    await api().refresh();
    expect(api().error.value).toBeNull();
  });

  it('stops listening and ticking on unmount, and subscribes nothing if unmounted before the first load', async () => {
    const { w } = host();
    await flushPromises();
    expect(sse.handlers.size).toBe(1);
    send('mission.progress');
    w.unmount();
    expect(sse.handlers.size).toBe(0);
    await vi.advanceTimersByTimeAsync(20_000);
    expect(wails.getMissions).toHaveBeenCalledTimes(2);

    let release!: (m: Mission[]) => void;
    vi.mocked(wails.getMissions).mockReturnValueOnce(new Promise((r) => (release = r)));
    const early = host();
    early.w.unmount();
    release([]);
    await flushPromises();
    expect(sse.handlers.size).toBe(0);
  });
});
