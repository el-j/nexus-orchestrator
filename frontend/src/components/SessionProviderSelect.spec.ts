import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import SessionProviderSelect from './SessionProviderSelect.vue';
import type { AISession, ProviderInfo } from '../types/domain';

const providers = [
  { name: 'Ollama', active: true, activeModel: '', models: ['llama3', 'qwen'] },
  { name: 'Claude', active: true, activeModel: '', models: ['opus'] },
] as ProviderInfo[];
const session = (o: Partial<AISession> = {}) =>
  ({ id: 's1', agentName: 'Copilot', ...o }) as AISession;
const mountIt = (s: AISession) =>
  mount(SessionProviderSelect, { props: { session: s, providers } });
const select = (w: ReturnType<typeof mountIt>, label: string) =>
  w.find(`select[aria-label="${label}"]`);
const choose = (w: ReturnType<typeof mountIt>, label: string, option: string) => {
  const sel = select(w, label);
  const opt = sel.findAll('option').find((o) => o.text().startsWith(option))!;
  return sel.setValue((opt.element as HTMLOptionElement).value);
};

describe('SessionProviderSelect', () => {
  it('shows Auto, naming the provider Auto would pick, when the session has no preference', () => {
    const w = mountIt(session());
    expect(select(w, 'Provider').text()).toContain('Auto (best available: Ollama)');
    expect((select(w, 'Model').element as HTMLSelectElement).disabled).toBe(true);
  });

  it('shows the saved provider and model', () => {
    const w = mountIt(session({ preferredProvider: 'Claude', preferredModel: 'opus' }));
    const provider = select(w, 'Provider').element as HTMLSelectElement;
    expect(provider.options[provider.selectedIndex].text).toBe('Claude');
    const model = select(w, 'Model').element as HTMLSelectElement;
    expect(model.disabled).toBe(false);
    expect(model.options[model.selectedIndex].text).toBe('opus');
  });

  it('emits the provider with an empty model when the provider changes, and Auto clears both', async () => {
    const w = mountIt(session({ preferredProvider: 'Claude', preferredModel: 'opus' }));
    await choose(w, 'Provider', 'Ollama');
    await choose(w, 'Provider', 'Auto');
    expect(w.emitted('change')).toEqual([
      ['Ollama', ''],
      ['', ''],
    ]);
  });

  it('emits the provider and the model when the model changes', async () => {
    const w = mountIt(session({ preferredProvider: 'Ollama' }));
    await choose(w, 'Model', 'qwen');
    expect(w.emitted('change')).toEqual([['Ollama', 'qwen']]);
  });

  it('does not let a click reach the card around it', async () => {
    const outer = mount(
      {
        components: { SessionProviderSelect },
        props: ['s', 'p'],
        template:
          '<div @click="$emit(\'outer\')"><SessionProviderSelect :session="s" :providers="p" /></div>',
      },
      { props: { s: session(), p: providers } },
    );
    await outer.find('select').trigger('click');
    expect(outer.emitted('outer')).toBeUndefined();
  });
});
