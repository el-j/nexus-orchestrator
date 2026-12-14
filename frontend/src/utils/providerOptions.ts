import type { ProviderInfo } from '../types/domain';
import type { SelectOption } from '../ui/UiSelect.vue';

/** The label of the "no choice" provider entry; it names the provider that Auto would pick right now. */
export function autoLabel(providers: ProviderInfo[]): string {
  const best = providers.find((p) => p.active && !p.rateLimited);
  return best ? `Auto (best available: ${best.name})` : 'Auto (best available)';
}

/** Provider choices for a select: Auto first (empty value), then every registered provider. */
export function providerOptions(providers: ProviderInfo[]): SelectOption[] {
  return [
    { label: autoLabel(providers), value: '' },
    ...providers.map((p) => ({ label: p.name, value: p.name })),
  ];
}

/** Model choices for a select: the default model, then the models of the chosen provider. */
export function modelOptions(providers: ProviderInfo[], provider: string): SelectOption[] {
  const chosen = providers.find((x) => x.name === provider);
  return [
    { label: 'Default model', value: '' },
    ...(chosen?.models ?? []).map((m) => ({ label: m, value: m })),
  ];
}
