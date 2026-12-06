import { computed, ref, onMounted, onUnmounted } from 'vue';
import { useTasks } from './useTasks';
import { currentProject, setProject } from './useProjectState';
import { getAllTasks } from '../types/wails';

/** Returns a canonical project path (without trailing slash) or empty string for ephemeral temp dirs. */
function normalizeProjectPath(raw: string): string {
  const clean = raw.trim().replace(/\/+$/, '');
  if (
    !clean ||
    clean.startsWith('/var/folders/') ||
    clean.startsWith('/tmp/') ||
    clean.includes('dogfood-plan-')
  ) {
    return '';
  }
  return clean;
}

/** Project filter shared across views: the selected project plus the project paths known from live tasks and history. */
export function useProjectFilter() {
  const { tasks } = useTasks();
  const allHistoryPaths = ref<string[]>([]);
  let historyInterval: ReturnType<typeof setInterval> | undefined;

  async function fetchHistoryPaths() {
    try {
      const all = await getAllTasks();
      allHistoryPaths.value = all.map((t) => t.projectPath).filter(Boolean) as string[];
    } catch {
      // non-fatal: live tasks still populate the list
    }
  }

  onMounted(() => {
    fetchHistoryPaths();
    historyInterval = setInterval(fetchHistoryPaths, 60_000);
  });

  onUnmounted(() => {
    clearInterval(historyInterval);
  });

  const projectList = computed<string[]>(() => {
    const raw = [
      ...tasks.value.map((t) => t.projectPath),
      ...allHistoryPaths.value,
      ...(currentProject.value ? [currentProject.value] : []),
    ];
    const paths = new Set(raw.map((p) => normalizeProjectPath(p || '')).filter(Boolean));
    return Array.from(paths).sort();
  });

  return { currentProject, projectList, setProject };
}
