import { computed, type Ref } from 'vue';
import type { AISession } from '../types/domain';

/**
 * The provider and model that the most recently active, connected session with a choice prefers, for
 * the task form to preselect; undefined when no such session exists.
 */
export function useSessionPreference(sessions: Ref<AISession[]>) {
  return computed(() => {
    const chosen = sessions.value
      .filter((s) => s.status !== 'disconnected' && s.preferredProvider)
      .sort((a, b) => b.lastActivity.localeCompare(a.lastActivity))[0];
    return chosen
      ? { provider: chosen.preferredProvider as string, model: chosen.preferredModel ?? '' }
      : undefined;
  });
}
