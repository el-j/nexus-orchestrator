import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import TimeframeSelector from './TimeframeSelector.vue';

const options = [
  { value: '24h', label: '24h' },
  { value: '7d', label: '7d' },
];

describe('TimeframeSelector', () => {
  it('marks the selected option and names its test ids from the prefix', () => {
    const w = mount(TimeframeSelector, {
      props: { modelValue: '7d', options, testIdPrefix: 'x-timeframe' },
    });
    expect(w.find('[data-testid="x-timeframe-selector"]').exists()).toBe(true);
    expect(w.find('[data-testid="x-timeframe-7d"]').classes()).toContain('text-white');
    expect(w.find('[data-testid="x-timeframe-24h"]').classes()).toContain('text-slate-400');
  });

  it('emits the clicked value', async () => {
    const w = mount(TimeframeSelector, {
      props: { modelValue: '7d', options, testIdPrefix: 'x-timeframe' },
    });
    await w.find('[data-testid="x-timeframe-24h"]').trigger('click');
    expect(w.emitted('update:modelValue')).toEqual([['24h']]);
  });
});
