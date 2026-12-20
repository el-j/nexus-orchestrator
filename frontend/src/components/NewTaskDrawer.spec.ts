import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import NewTaskDrawer from './NewTaskDrawer.vue';

const mountDrawer = (open: boolean) =>
  mount(NewTaskDrawer, {
    props: { modelValue: open, preferred: { provider: 'Claude', model: 'opus' } },
    global: {
      stubs: {
        TaskSubmitForm: {
          template:
            '<button data-testid="form" @click="$emit(\'submitted\', \'t1\')">form</button>',
          emits: ['submitted'],
        },
        teleport: true,
      },
    },
  });

describe('NewTaskDrawer', () => {
  it('shows the form only while open', () => {
    expect(mountDrawer(false).find('[data-testid="form"]').exists()).toBe(false);
    expect(mountDrawer(true).find('[data-testid="form"]').exists()).toBe(true);
  });

  it('passes a submitted task on and closes itself', async () => {
    const w = mountDrawer(true);
    await w.get('[data-testid="form"]').trigger('click');
    expect(w.emitted('submitted')).toEqual([['t1']]);
    expect(w.emitted('update:modelValue')).toEqual([[false]]);
  });

  it('relays a close of the drawer', async () => {
    const w = mountDrawer(true);
    await w.get('button[aria-label="Close"]').trigger('click');
    expect(w.emitted('update:modelValue')).toEqual([[false]]);
  });
});
