import { computed, ref, type Ref } from 'vue';
import type { DiscoveredPlanFile, PlanFileKind } from '../types/domain';
import { extractParentPlan } from '../utils/plans';

/** The plan files of one project: its Nexus plan, task files grouped by plan, and everything else. */
export interface ProjectGroup {
  nexus?: DiscoveredPlanFile;
  planGroups: [string, DiscoveredPlanFile[]][];
  others: DiscoveredPlanFile[];
}

/** The order in which the kind filters are offered. */
const KIND_ORDER: PlanFileKind[] = [
  'nexus',
  'claude-task',
  'claude',
  'cursor',
  'mcp-config',
  'crewai',
  'markdown',
];

/** Counts for a project header: plans, task files, other files, and whether anything in it is active. */
export function projectStats(data: ProjectGroup) {
  const planCount = data.planGroups.length;
  const taskCount = data.planGroups.reduce((sum, [, files]) => sum + files.length, 0);
  const otherCount = data.others.length;
  const hasActive =
    data.nexus?.isActive ||
    data.planGroups.some(([, files]) => files.some((f) => f.isActive)) ||
    data.others.some((f) => f.isActive);
  return { planCount, taskCount, otherCount, hasActive };
}

/** The task number in a file name such as `TASK-12.md`, or 0. */
function taskNumber(file: DiscoveredPlanFile): number {
  return parseInt(file.path.match(/TASK-(\d+)/)?.[1] ?? '0');
}

/** Groups one project's task files by their parent plan, newest first, with "ungrouped" last. */
function groupTasks(taskFiles: DiscoveredPlanFile[]): [string, DiscoveredPlanFile[]][] {
  const groups: Record<string, DiscoveredPlanFile[]> = {};
  for (const f of taskFiles) {
    const planId = extractParentPlan(f) ?? 'ungrouped';
    if (!groups[planId]) groups[planId] = [];
    groups[planId].push(f);
  }
  for (const key of Object.keys(groups)) {
    groups[key].sort((a, b) => taskNumber(b) - taskNumber(a));
  }
  return Object.entries(groups).sort(([a], [b]) => {
    if (a === 'ungrouped') return 1;
    if (b === 'ungrouped') return -1;
    // Group keys are "PLAN-<n>" (see extractParentPlan) or "ungrouped", handled above.
    return Number(b.slice('PLAN-'.length)) - Number(a.slice('PLAN-'.length));
  });
}

/**
 * The discovered plan files by project, narrowed by the kind filters the user switched on
 * (no filter shows everything).
 */
export function usePlanGroups(plans: Ref<DiscoveredPlanFile[]>) {
  const activeFilters = ref<Set<PlanFileKind>>(new Set());

  /** Switches a kind filter on or off. */
  function toggleFilter(kind: PlanFileKind): void {
    if (activeFilters.value.has(kind)) {
      activeFilters.value.delete(kind);
    } else {
      activeFilters.value.add(kind);
    }
    // Trigger Vue reactivity on Set change
    activeFilters.value = new Set(activeFilters.value);
  }

  const availableKinds = computed<PlanFileKind[]>(() => {
    const present = new Set(plans.value.map((p) => p.kind));
    return KIND_ORDER.filter((k) => present.has(k));
  });

  const projectGroups = computed(() => {
    const map: Record<string, ProjectGroup> = {};
    const allProjectPaths = [...new Set(plans.value.map((p) => p.projectPath || '(unknown)'))];
    for (const proj of allProjectPaths) {
      const projectPlans = plans.value.filter((p) => p.projectPath === proj);
      map[proj] = {
        nexus: projectPlans.find((p) => p.kind === 'nexus'),
        planGroups: groupTasks(projectPlans.filter((p) => p.kind === 'claude-task')),
        others: projectPlans.filter((p) => p.kind !== 'nexus' && p.kind !== 'claude-task'),
      };
    }
    return map;
  });

  const filteredProjectGroups = computed(() => {
    if (activeFilters.value.size === 0) return projectGroups.value;
    const filtered: Record<string, ProjectGroup> = {};
    for (const [proj, group] of Object.entries(projectGroups.value)) {
      const nexus = group.nexus && activeFilters.value.has('nexus') ? group.nexus : undefined;
      const planGroups = group.planGroups
        .map(
          ([planId, files]) =>
            [planId, files.filter(() => activeFilters.value.has('claude-task'))] as [
              string,
              DiscoveredPlanFile[],
            ],
        )
        .filter(([_, files]) => files.length > 0);
      const others = group.others.filter((f) => activeFilters.value.has(f.kind));
      if (nexus || planGroups.length > 0 || others.length > 0) {
        filtered[proj] = { nexus, planGroups, others };
      }
    }
    return filtered;
  });

  return { activeFilters, toggleFilter, availableKinds, projectGroups, filteredProjectGroups };
}
