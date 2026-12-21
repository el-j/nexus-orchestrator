import { computed, onMounted, onUnmounted, ref, type ComputedRef, type Ref } from 'vue';
import { HISTORY_FILTERS, HISTORY_STATUSES, type HistoryFilterValue } from '../utils/taskStatus';
import { getAllTasks } from '../types/wails';
import type { Task } from '../types/domain';

/** How often Mission Control reloads finished tasks. */
const REFRESH_MS = 30_000;

/** What `useMissionHistory` hands to the page. */
export interface MissionHistory {
  /** Tasks that completed or failed within the last hour. */
  recentHistory: Ref<Task[]>;
  /** Every finished task of every project (completed, failed, cancelled, too large, no provider). */
  finished: Ref<Task[]>;
  /** The status filters offered when the history is expanded. */
  historyFilters: typeof HISTORY_FILTERS;
  /** The status filter that is applied to the expanded history. */
  historyFilter: Ref<HistoryFilterValue>;
  /** Whether the full history is shown instead of the last ten recent tasks. */
  showAllHistory: Ref<boolean>;
  /** The tasks to list: the ten most recent, or the whole history narrowed by the filter. */
  displayedHistory: ComputedRef<Task[]>;
  /** Loads the finished tasks again. A failed load keeps what is shown. */
  refreshHistory: () => Promise<void>;
}

/**
 * Finished tasks for Mission Control, reloaded every 30 seconds while the page is mounted.
 * `inProject` narrows a list to the project chosen in the sidebar.
 */
export function useMissionHistory(
  inProject: <T extends { projectPath?: string }>(list: T[]) => T[],
): MissionHistory {
  const recentHistory = ref<Task[]>([]);
  const allHistory = ref<Task[]>([]);
  const showAllHistory = ref(false);
  const historyFilter = ref<HistoryFilterValue>('ALL');

  async function refreshHistory(): Promise<void> {
    try {
      const all = (await getAllTasks()) ?? [];
      allHistory.value = all.filter((t) => HISTORY_STATUSES.has(t.status));
      const oneHourAgo = Date.now() - 3_600_000;
      recentHistory.value = all.filter(
        (t) =>
          (t.status === 'COMPLETED' || t.status === 'FAILED') &&
          new Date(t.updatedAt).getTime() > oneHourAgo,
      );
    } catch {
      // silently ignore — queue tasks are the primary source
    }
  }

  let timer: ReturnType<typeof setInterval> | undefined;
  onMounted(() => {
    void refreshHistory();
    timer = setInterval(refreshHistory, REFRESH_MS);
  });
  onUnmounted(() => clearInterval(timer));

  const displayedHistory = computed(() => {
    if (!showAllHistory.value) return inProject(recentHistory.value).slice(0, 10);
    const history = inProject(allHistory.value);
    if (historyFilter.value === 'ALL') return history;
    return history.filter((t) => t.status === historyFilter.value);
  });

  return {
    recentHistory,
    finished: allHistory,
    historyFilters: HISTORY_FILTERS,
    historyFilter,
    showAllHistory,
    displayedHistory,
    refreshHistory,
  };
}
