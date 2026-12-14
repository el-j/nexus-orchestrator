import { ref } from 'vue';
import type { AISession } from '../types/domain';
import {
  listAISessions,
  deregisterAISession,
  purgeDisconnectedSessions,
  delegateToNexus,
  terminateAISession,
  setAISessionPreference,
} from '../types/wails';
import { usePolledLoad } from './usePolledLoad';
import { useToast } from './useToast';

/** Reactive list of AI sessions with register/deregister/purge actions, refreshed on SSE events. */
export function useAISessions() {
  const toast = useToast();
  const sessions = ref<AISession[]>([]);
  const error = ref<string | null>(null);
  async function refresh() {
    try {
      sessions.value = (await listAISessions()) ?? [];
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load AI sessions';
    }
  }

  async function deregister(id: string) {
    await deregisterAISession(id);
    await refresh();
  }

  /** Marks a session as delegated to Nexus and returns the instruction its agent should follow. */
  async function delegate(id: string) {
    const res = await delegateToNexus(id);
    await refresh();
    return res;
  }

  /** Asks the daemon to stop a session's agent process (force kills it) and refreshes the list. */
  async function terminate(id: string, force = false) {
    await terminateAISession(id, force);
    await refresh();
  }

  /**
   * Chooses the provider and model that do a session's work (empty provider = Auto) and refreshes the
   * list. A refusal, for example a provider that is not registered, is shown as a toast.
   */
  async function setPreference(id: string, provider: string, model: string) {
    try {
      await setAISessionPreference(id, provider, model);
    } catch (e) {
      toast.add({
        severity: 'error',
        summary: 'Could not save the provider',
        detail: e instanceof Error ? e.message : undefined,
      });
    }
    await refresh();
  }

  async function purgeDisconnected() {
    await purgeDisconnectedSessions();
    await refresh();
  }

  const { loading } = usePolledLoad(refresh, 'ai_session_changed');

  return {
    sessions,
    loading,
    error,
    refresh,
    deregister,
    delegate,
    terminate,
    setPreference,
    purgeDisconnected,
  };
}
