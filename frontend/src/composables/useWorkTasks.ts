import { computed, ref, type ComputedRef, type Ref } from 'vue';
import { STATUS_PRIORITY } from '../utils/taskStatus';
import type { Task } from '../types/domain';

/** The views of the Active Work list. */
export type WorkFilterValue = 'all' | 'active' | 'drafts';

/** The buttons above the Active Work list. */
export const WORK_FILTERS: { label: string; value: WorkFilterValue }[] = [
  { label: 'All', value: 'all' },
  { label: 'Active', value: 'active' },
  { label: 'Drafts/Backlog', value: 'drafts' },
];

/** What `useWorkTasks` hands to the page. */
export interface WorkTasks {
  /** The filter chosen above the list. */
  workFilter: Ref<WorkFilterValue>;
  /** Queue tasks and recent history in status order, narrowed by the filter. */
  filteredWorkTasks: ComputedRef<Task[]>;
  /** Tasks that are queued or waiting for a quota reset. */
  queuedCount: ComputedRef<number>;
  /** Tasks that a provider is working on now. */
  processingCount: ComputedRef<number>;
}

/**
 * The Active Work list of Mission Control: the queue plus what finished recently, ordered by status
 * priority (a queued task is never listed twice), and the counts of the status bar.
 */
export function useWorkTasks(tasks: Ref<Task[]>, recent: ComputedRef<Task[]>): WorkTasks {
  const workFilter = ref<WorkFilterValue>('all');

  const sortedTasks = computed(() => {
    const queued = new Set(tasks.value.map((t) => t.id));
    const merged = [...tasks.value, ...recent.value.filter((t) => !queued.has(t.id))];
    return merged.sort(
      (a, b) => (STATUS_PRIORITY[a.status] ?? 99) - (STATUS_PRIORITY[b.status] ?? 99),
    );
  });

  const filteredWorkTasks = computed(() => {
    if (workFilter.value === 'active') {
      return sortedTasks.value.filter(
        (t) => t.status === 'PROCESSING' || t.status === 'QUEUED' || t.status === 'WAITING',
      );
    }
    if (workFilter.value === 'drafts') {
      return sortedTasks.value.filter((t) => t.status === 'DRAFT' || t.status === 'BACKLOG');
    }
    return sortedTasks.value;
  });

  const queuedCount = computed(
    () => tasks.value.filter((t) => t.status === 'QUEUED' || t.status === 'WAITING').length,
  );
  const processingCount = computed(
    () => tasks.value.filter((t) => t.status === 'PROCESSING').length,
  );

  return { workFilter, filteredWorkTasks, queuedCount, processingCount };
}
