import { onMounted, onUnmounted, watch } from 'vue';
import { useGlobalSSE } from './useGlobalSSE';

/** How often a list is reloaded while the event stream is down. */
const POLL_MS = 2000;

/**
 * Keeps a task list current: reloads it when the daemon announces a task event, and every two seconds
 * while the event stream is disconnected (reloading once more at the moment it drops).
 *
 * `refresh` reloads the list. `initialLoad` is what runs on mount (default: `refresh`), which lets a page
 * show its own loading state around the first load. Nothing is subscribed if the page is unmounted first.
 */
export function useLiveRefresh(
  refresh: () => Promise<void>,
  initialLoad: () => Promise<void> = refresh,
): void {
  const { on, off, connected } = useGlobalSSE();
  let interval: ReturnType<typeof setInterval> | null = null;

  function sseHandler(data: { type: string; [key: string]: unknown }): void {
    // Only task lifecycle events change a task list; logs and activity share the stream.
    if (data.type.startsWith('task.')) void refresh();
  }

  function stopPolling(): void {
    if (!interval) return;
    clearInterval(interval);
    interval = null;
  }

  function syncPolling(isConnected: boolean): void {
    stopPolling();
    if (isConnected) return;
    interval = setInterval(() => {
      void refresh();
    }, POLL_MS);
  }

  watch(connected, (isConnected) => {
    syncPolling(isConnected);
    if (!isConnected) void refresh();
  });

  let disposed = false; // set on unmount so a refresh that finishes late starts nothing
  onMounted(async () => {
    await initialLoad();
    if (disposed) return;
    on('*', sseHandler);
    syncPolling(connected.value);
  });

  onUnmounted(() => {
    disposed = true;
    off('*', sseHandler);
    stopPolling();
  });
}
