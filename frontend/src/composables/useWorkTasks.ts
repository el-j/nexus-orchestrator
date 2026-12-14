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
  /** Tasks of every project that are queued or waiting for a quota reset. */
  queuedCount: ComputedRef<number>;
  /** Tasks of every project that a provider is working on now. */
  processingCount: ComputedRef<number>;
  /** Active tasks (queued, waiting or processing) of the projects that the sidebar filter hides. */
  elsewhere: ComputedRef<Task[]>;
}

/** The statuses of a task that is waiting for or getting work done. */
const ACTIVE = new Set(['QUEUED', 'WAITING', 'PROCESSING']);

/**
 * The Active Work list of Mission Control: the queue plus what finished recently, ordered by status
 * priority (a queued task is never listed twice), and the counts of the status bar. `tasks` and `recent`
 * belong to the project chosen in the sidebar; `everything` holds the tasks of every project, so the
 * counts are daemon-wide and `elsewhere` lists the active work that the filter hides.
 */
export function useWorkTasks(
  tasks: Ref<Task[]>,
  recent: ComputedRef<Task[]>,
  everything: Ref<Task[]>,
): WorkTasks {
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
    () => everything.value.filter((t) => t.status === 'QUEUED' || t.status === 'WAITING').length,
  );
  const processingCount = computed(
    () => everything.value.filter((t) => t.status === 'PROCESSING').length,
  );
  const elsewhere = computed(() => {
    const shown = new Set(tasks.value.map((t) => t.id));
    return everything.value.filter((t) => ACTIVE.has(t.status) && !shown.has(t.id));
  });

  return { workFilter, filteredWorkTasks, queuedCount, processingCount, elsewhere };
}
