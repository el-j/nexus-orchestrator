import { onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import type { DiscoveredProvider } from '../types/discovery';
import type { ProviderConfig } from '../types/domain';
import { addProviderConfig, listProviderConfigs, updateProviderConfig } from '../types/wails';

/** The command line that runs a discovered coding CLI non-interactively. */
function defaultCliCommand(cliPath: string): string {
  const base = cliPath
    .replace(/^.*[\\/]/, '')
    .toLowerCase()
    .replace(/\.exe$/, '');
  if (base === 'claude') return `${cliPath} -p --output-format stream-json`;
  if (base === 'copilot') return `${cliPath} -s --no-ask-user`;
  if (base === 'agy') return cliPath; // the prompt goes on stdin; agy's -p wants the text as a value
  return `${cliPath} -p`;
}

/** A form pre-filled for a provider that is not saved yet: no id and no timestamps. */
function draftConfig(fields: Partial<ProviderConfig>): ProviderConfig {
  return {
    id: '',
    name: '',
    kind: 'openaicompat',
    baseUrl: '',
    apiKey: '',
    model: '',
    enabled: true,
    createdAt: '',
    updatedAt: '',
    ...fields,
  };
}

/**
 * The saved provider configurations and the form that adds or edits one. The form opens by itself,
 * pre-filled, when the page is reached with `?action=add` or `?name=…` (a deep link from discovery).
 */
export function useProviderConfigs() {
  const route = useRoute();
  const configs = ref<ProviderConfig[]>([]);
  const showForm = ref(false);
  const editingConfig = ref<ProviderConfig | null>(null);
  const configExpanded = ref(false);

  /** Reads the saved configurations again. A failure keeps the list. */
  async function loadConfigs(): Promise<void> {
    try {
      configs.value = (await listProviderConfigs()) ?? [];
    } catch {
      /* silent fail */
    }
  }

  onMounted(async () => {
    await loadConfigs();
    if (route?.query?.action === 'add' || route?.query?.name) {
      editingConfig.value = draftConfig({
        name: (route.query.name as string) || '',
        kind: (route.query.kind as string as ProviderConfig['kind']) || 'openaicompat',
        baseUrl: (route.query.baseURL as string) || (route.query.baseUrl as string) || '',
        model: (route.query.model as string) || '',
      });
      configExpanded.value = true;
      showForm.value = true;
    }
  });

  /** Opens an empty form. */
  function openAdd(): void {
    editingConfig.value = null;
    showForm.value = true;
  }

  /** Opens the form on a saved configuration. */
  function openEdit(cfg: ProviderConfig): void {
    editingConfig.value = cfg;
    showForm.value = true;
  }

  /** Closes the form and forgets what it was editing. */
  function closeForm(): void {
    showForm.value = false;
    editingConfig.value = null;
  }

  /** Saves the form: a configuration that has an id is updated, anything else is created. */
  async function handleSave(cfg: Partial<ProviderConfig>): Promise<void> {
    // A pre-filled form for a not-yet-saved provider (promote / deep link) has id ''
    // and must be created, not updated.
    if (editingConfig.value?.id) {
      await updateProviderConfig({ ...editingConfig.value, ...cfg } as ProviderConfig);
    } else {
      // The pre-filled form carries an empty id and empty timestamps; the daemon assigns all three, and
      // cannot parse "" as a time.
      const { id: _id, createdAt: _created, updatedAt: _updated, ...fresh } = cfg;
      await addProviderConfig(fresh);
    }
    closeForm();
    await loadConfigs();
  }

  /** Opens the form pre-filled from a provider the scanner found. */
  function handlePromote(provider: DiscoveredProvider): void {
    const baseUrl =
      provider.baseUrl ||
      (provider.kind === 'cli' && provider.cliPath ? defaultCliCommand(provider.cliPath) : '');
    editingConfig.value = draftConfig({
      name: provider.name,
      kind: (provider.kind as ProviderConfig['kind']) || 'openaicompat',
      baseUrl,
    });
    showForm.value = true;
  }

  return {
    configs,
    showForm,
    editingConfig,
    configExpanded,
    loadConfigs,
    openAdd,
    openEdit,
    closeForm,
    handleSave,
    handlePromote,
  };
}
