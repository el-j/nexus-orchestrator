import { computed, type ComputedRef, type Ref } from 'vue';
import type { Task } from '../types/domain';

/** What `useWorkTasks` hands to the page. */
export interface WorkTasks {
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
 * The counts of Mission Control's pulse and the active work that the sidebar filter hides. `tasks` belongs
 * to the project chosen in the sidebar; `everything` holds the tasks of every project, so the counts are
 * daemon-wide and `elsewhere` lists the active work that the filter hides.
 */
export function useWorkTasks(tasks: Ref<Task[]>, everything: Ref<Task[]>): WorkTasks {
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

  return { queuedCount, processingCount, elsewhere };
}
