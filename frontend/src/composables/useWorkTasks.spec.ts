import { describe, it, expect } from 'vitest';
import { ref } from 'vue';
import { useWorkTasks } from './useWorkTasks';
import type { Task } from '../types/domain';

const task = (id: string, status: string, projectPath = '/a'): Task =>
  ({ id, status, projectPath, instruction: id }) as Task;

describe('useWorkTasks', () => {
  it('counts queued and processing tasks of every project, not only the selected one', () => {
    const inProject = ref([task('t1', 'QUEUED', '/a')]);
    const everything = ref([
      task('t1', 'QUEUED', '/a'),
      task('t2', 'PROCESSING', '/b'),
      task('t3', 'WAITING', '/b'),
      task('t4', 'COMPLETED', '/b'),
    ]);
    const w = useWorkTasks(inProject, everything);
    expect(w.queuedCount.value).toBe(2);
    expect(w.processingCount.value).toBe(1);
  });

  it('lists the active tasks that the selected project does not have', () => {
    const inProject = ref([task('t1', 'PROCESSING', '/a')]);
    const everything = ref([
      task('t1', 'PROCESSING', '/a'),
      task('t2', 'PROCESSING', '/b'),
      task('t3', 'QUEUED', '/c'),
      task('t4', 'FAILED', '/b'),
      task('t5', 'DRAFT', '/b'),
    ]);
    const w = useWorkTasks(inProject, everything);
    expect(w.elsewhere.value.map((t) => t.id)).toEqual(['t2', 't3']);
  });

  it('has nothing elsewhere when every project is shown', () => {
    const all = ref([task('t1', 'PROCESSING', '/a'), task('t2', 'QUEUED', '/b')]);
    const w = useWorkTasks(all, all);
    expect(w.elsewhere.value).toEqual([]);
  });
});
