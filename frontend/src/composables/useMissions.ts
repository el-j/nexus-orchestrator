import { computed, onMounted, onUnmounted, ref, type ComputedRef, type Ref } from 'vue';
import { getMissions } from '../types/wails';
import type { Mission } from '../types/domain';
import { useGlobalSSE } from './useGlobalSSE';

/** A mission with the time-dependent fields worked out against the clock. */
export interface LiveMission extends Mission {
  /** Milliseconds since the task was claimed. */
  elapsedMs: number;
  /** Milliseconds since the last output, step or state change. */
  idleMs: number;
  /** True when nothing happened for longer than the stall threshold. */
  stalled: boolean;
}

/** What `useMissions` hands to the page. */
export interface Missions {
  /** The running missions, the oldest first, with elapsed and idle time against `now`. */
  missions: ComputedRef<LiveMission[]>;
  /** The clock of the page in ms, ticking once a second; lanes use it for countdowns. */
  now: Ref<number>;
  loading: Ref<boolean>;
  /** The message of the last failed load; the missions of the load before stay on show. */
  error: Ref<string | null>;
  refresh: () => Promise<void>;
}

/** No activity for this long marks a mission as stalled. */
export const STALL_MS = 3 * 60 * 1000;
/** Output events arrive many times a second; the list is read at most this often. */
const THROTTLE_MS = 750;
/** A safety net for a missed event. */
const POLL_MS = 5000;

/**
 * The live missions of the daemon: loaded on mount, read again when the event stream reports progress, a
 * chunk of output or a change of status (at most every 750 ms) and every five seconds regardless. A clock
 * ticks once a second so the timers run without any request.
 */
export function useMissions(stallMs: number = STALL_MS): Missions {
  const raw = ref<Mission[]>([]);
  const loading = ref(false);
  const error = ref<string | null>(null);
  const now = ref(Date.now());
  const { on, off } = useGlobalSSE();
  let clock: ReturnType<typeof setInterval> | null = null;
  let poll: ReturnType<typeof setInterval> | null = null;
  let hold: ReturnType<typeof setTimeout> | null = null;
  let dirty = false;
  let disposed = false;

  async function refresh(): Promise<void> {
    try {
      raw.value = await getMissions();
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load missions';
    }
  }

  function throttled(): void {
    if (hold) {
      dirty = true;
      return;
    }
    void refresh();
    hold = setTimeout(() => {
      hold = null;
      if (dirty) {
        dirty = false;
        throttled();
      }
    }, THROTTLE_MS);
  }

  function onEvent(data: { type: string }): void {
    if (
      data.type === 'mission.progress' ||
      data.type === 'task.chunk' ||
      data.type.startsWith('task.')
    ) {
      throttled();
    }
  }

  const missions = computed<LiveMission[]>(() =>
    raw.value.map((m) => {
      const idleMs = Math.max(0, now.value - new Date(m.lastActivityAt).getTime());
      return {
        ...m,
        tail: m.tail ?? [],
        elapsedMs: Math.max(0, now.value - new Date(m.startedAt).getTime()),
        idleMs,
        stalled: idleMs > stallMs,
      };
    }),
  );

  onMounted(async () => {
    loading.value = true;
    await refresh();
    loading.value = false;
    if (disposed) return;
    on('*', onEvent);
    clock = setInterval(() => (now.value = Date.now()), 1000);
    poll = setInterval(() => void refresh(), POLL_MS);
  });

  onUnmounted(() => {
    disposed = true;
    off('*', onEvent);
    if (clock) clearInterval(clock);
    if (poll) clearInterval(poll);
    if (hold) clearTimeout(hold);
  });

  return { missions, now, loading, error, refresh };
}
