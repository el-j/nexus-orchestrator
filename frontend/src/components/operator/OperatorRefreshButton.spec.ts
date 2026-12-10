import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import OperatorRefreshButton from './OperatorRefreshButton.vue';

describe('OperatorRefreshButton', () => {
  it('emits refresh when clicked', async () => {
    const w = mount(OperatorRefreshButton);
    await w.get('[data-testid="operator-refresh"]').trigger('click');
    expect(w.emitted('refresh')).toHaveLength(1);
  });
});
