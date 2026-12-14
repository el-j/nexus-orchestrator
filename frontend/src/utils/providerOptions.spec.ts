import { describe, it, expect } from 'vitest';
import { autoLabel, providerOptions, modelOptions } from './providerOptions';
import type { ProviderInfo } from '../types/domain';

const p = (o: Partial<ProviderInfo>): ProviderInfo =>
  ({ name: 'X', active: true, activeModel: '', models: [], ...o }) as ProviderInfo;

describe('providerOptions', () => {
  it('names the provider that Auto would pick now: the first one that is active and not cooling down', () => {
    const list = [
      p({ name: 'Down', active: false }),
      p({ name: 'Cooling', rateLimited: true }),
      p({ name: 'Ollama' }),
    ];
    expect(autoLabel(list)).toBe('Auto (best available: Ollama)');
    expect(providerOptions(list)[0]).toEqual({ label: 'Auto (best available: Ollama)', value: '' });
    expect(providerOptions(list).map((o) => o.value)).toEqual(['', 'Down', 'Cooling', 'Ollama']);
  });

  it('does not name a provider when none can be picked', () => {
    expect(autoLabel([])).toBe('Auto (best available)');
    expect(autoLabel([p({ active: false })])).toBe('Auto (best available)');
  });

  it('lists the models of the chosen provider after Default model', () => {
    const list = [p({ name: 'Ollama', models: ['llama3', 'qwen'] })];
    expect(modelOptions(list, 'Ollama')).toEqual([
      { label: 'Default model', value: '' },
      { label: 'llama3', value: 'llama3' },
      { label: 'qwen', value: 'qwen' },
    ]);
    expect(modelOptions(list, '')).toEqual([{ label: 'Default model', value: '' }]);
    expect(modelOptions(list, 'Unknown')).toEqual([{ label: 'Default model', value: '' }]);
  });
});
