import { computed, onMounted, onUnmounted, ref, type Ref } from 'vue';
import { resolveServerUrl } from './useServerUrl';
import type { DiscoveredAgent } from '../types/domain';

/** How often the scanner's agent list is read again. */
const POLL_MS = 30_000;

/** How the agent list is ordered. */
export type AgentSortMode = 'active' | 'recent' | 'name';

/**
 * The agents the system scanner found on the machine, as a tree of root agents and their sub-agents,
 * ordered by `sortMode` and narrowed by `search`. They are read on mount and every 30 seconds until unmount.
 */
export function useDiscoveredAgents(sortMode: Ref<AgentSortMode>, search: Ref<string>) {
  const agents = ref<DiscoveredAgent[]>([]);

  /** Reads the agents from the daemon. A failure keeps the list; it is not worth an error. */
  async function loadAgents(): Promise<void> {
    try {
      const base = await resolveServerUrl();
      const res = await fetch(`${base}/api/ai-sessions/discovered`);
      if (res.ok) agents.value = (await res.json()) ?? [];
    } catch {
      /* non-critical */
    }
  }

  const agentTree = computed(() => {
    const roots: DiscoveredAgent[] = [];
    const childrenOf: Record<string, DiscoveredAgent[]> = {};
    const byId: Record<string, DiscoveredAgent> = {};

    for (const agent of agents.value) {
      byId[agent.id] = agent;
    }

    for (const agent of agents.value) {
      if (agent.parentAgentId && byId[agent.parentAgentId]) {
        if (!childrenOf[agent.parentAgentId]) childrenOf[agent.parentAgentId] = [];
        childrenOf[agent.parentAgentId].push(agent);
      } else {
        roots.push(agent);
      }
    }

    return { roots, childrenOf };
  });

  const sortedAgentRoots = computed(() => {
    const list = [...agentTree.value.roots];
    switch (sortMode.value) {
      case 'active':
        return list.sort(
          (a, b) =>
            (b.isRunning ? 1 : 0) - (a.isRunning ? 1 : 0) ||
            new Date(b.lastSeen).getTime() - new Date(a.lastSeen).getTime(),
        );
      case 'recent':
        return list.sort((a, b) => new Date(b.lastSeen).getTime() - new Date(a.lastSeen).getTime());
      default:
        return list.sort((a, b) => a.name.localeCompare(b.name));
    }
  });

  const filteredAgentRoots = computed(() => {
    let list = sortedAgentRoots.value;
    if (search.value) {
      const q = search.value.toLowerCase();
      list = list.filter(
        (a) =>
          a.name.toLowerCase().includes(q) ||
          a.kind.toLowerCase().includes(q) ||
          (a.workingDir && a.workingDir.toLowerCase().includes(q)),
      );
    }
    return list;
  });

  let interval: ReturnType<typeof setInterval> | undefined;
  let disposed = false; // set on unmount so a load that finishes late starts no polling
  onMounted(async () => {
    await loadAgents();
    if (disposed) return;
    interval = setInterval(loadAgents, POLL_MS);
  });
  onUnmounted(() => {
    disposed = true;
    clearInterval(interval);
  });

  return { agents, agentTree, filteredAgentRoots, loadAgents };
}
