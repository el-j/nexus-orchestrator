import { ref, onMounted, onUnmounted } from 'vue';
import { useGlobalSSE } from './useGlobalSSE';

/** How often the data is reloaded, in addition to the event that announces a change. */
const POLL_MS = 15_000;

/**
 * Loads data once when the component mounts, then keeps it current: `refresh` runs again when the daemon
 * sends the named event and every 15 seconds. Returns `loading`, true only during the first load.
 * Nothing is subscribed if the component is unmounted before the first load finishes.
 */
export function usePolledLoad(refresh: () => Promise<void>, eventName: string) {
  const loading = ref(false);
  let interval: ReturnType<typeof setInterval> | null = null;
  let disposed = false; // set on unmount so a fetch that finishes late starts nothing
  const { on, off } = useGlobalSSE();

  function sseHandler(): void {
    void refresh();
  }

  onMounted(async () => {
    loading.value = true;
    await refresh();
    loading.value = false;
    if (disposed) return;
    on(eventName, sseHandler);
    interval = setInterval(refresh, POLL_MS);
  });

  onUnmounted(() => {
    disposed = true;
    off(eventName, sseHandler);
    if (interval) clearInterval(interval);
  });

  return { loading };
}
