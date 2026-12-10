import { ref } from 'vue';
import type { DiscoveredProvider } from '../types/discovery';
import { getDiscoveredProviders, triggerScan } from '../types/wails';
import { usePolledLoad } from './usePolledLoad';

/** Providers and agents discovered on the machine, with a rescan action. */
export function useDiscovery() {
  const discovered = ref<DiscoveredProvider[]>([]);
  const scanning = ref(false);
  const error = ref<string | null>(null);
  async function refresh() {
    try {
      discovered.value = (await getDiscoveredProviders()) ?? [];
      error.value = null;
    } catch (e) {
      error.value = String(e);
    }
  }

  async function scanNow() {
    scanning.value = true;
    try {
      await triggerScan();
      // Give the scanner a moment, then refresh
      await new Promise((r) => setTimeout(r, 1500));
      await refresh();
    } catch (e) {
      error.value = String(e);
    } finally {
      scanning.value = false;
    }
  }

  const { loading } = usePolledLoad(refresh, 'provider_discovered');

  return { discovered, loading, scanning, error, refresh, scanNow };
}
