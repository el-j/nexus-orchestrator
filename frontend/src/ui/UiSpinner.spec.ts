import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import UiSpinner from './UiSpinner.vue';
import UiErrorNotice from './UiErrorNotice.vue';

describe('UiSpinner', () => {
  it('is a 24px spinner with generous padding by default', () => {
    const w = mount(UiSpinner);
    expect(w.attributes('role')).toBe('status');
    expect(w.classes()).toContain('py-16');
    expect(w.find('.animate-spin').classes()).toContain('w-6');
  });

  it('takes a small size and its own padding', () => {
    const w = mount(UiSpinner, { props: { size: 'sm', padding: 'py-12' } });
    expect(w.classes()).toContain('py-12');
    expect(w.find('.animate-spin').classes()).toContain('w-5');
  });
});

describe('UiErrorNotice', () => {
  it('shows its message in a red box', () => {
    const w = mount(UiErrorNotice, { slots: { default: 'boom' } });
    expect(w.text()).toBe('boom');
    expect(w.classes()).toContain('text-red-400');
  });
});
