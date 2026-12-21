import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import ProvidersRail from './ProvidersRail.vue';
import type { ProviderInfo } from '../types/domain';

const p = (o: Partial<ProviderInfo>): ProviderInfo => ({
  name: 'Claude',
  active: true,
  activeModel: 'opus',
  models: [],
  ...o,
});

describe('ProvidersRail', () => {
  it('shows placeholders while loading and a line when there are none', () => {
    expect(
      mount(ProvidersRail, { props: { providers: [], loading: true } }).findAll('.ui-skeleton'),
    ).toHaveLength(2);
    expect(
      mount(ProvidersRail, { props: { providers: [], loading: false } })
        .get('[data-testid="providers-empty"]')
        .text(),
    ).toBe('No providers available');
  });

  it('shows state, model and failures of each provider', () => {
    const w = mount(ProvidersRail, {
      props: {
        loading: false,
        providers: [
          p({}),
          p({ name: 'LM Studio', active: false, activeModel: '', consecutiveFails: 1 }),
          p({ name: 'Ollama', consecutiveFails: 3 }),
          p({ name: 'Zero', consecutiveFails: 0 }),
        ],
      },
    });
    const rows = w.findAll('li');
    expect(rows[0].text()).toContain('ready');
    expect(rows[0].text()).toContain('opus');
    expect(rows[1].text()).toContain('down');
    expect(rows[1].text()).toContain('no model');
    expect(rows[1].text()).toContain('1 fail');
    expect(rows[1].text()).not.toContain('1 fails');
    expect(rows[2].text()).toContain('3 fails');
    expect(rows[3].text()).not.toContain('fail');
  });
});
