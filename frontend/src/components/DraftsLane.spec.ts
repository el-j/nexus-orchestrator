import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import DraftsLane from './DraftsLane.vue';
import type { Task } from '../types/domain';

const t = (id: string, status: Task['status']) =>
  ({ id, status, instruction: `Task ${id}` }) as Task;

describe('DraftsLane', () => {
  it('renders nothing without drafts', () => {
    expect(
      mount(DraftsLane, { props: { tasks: [], promoting: null } })
        .find('[data-testid="drafts-lane"]')
        .exists(),
    ).toBe(false);
  });

  it('lists drafts, promotes and opens them, and shows which one is being promoted', async () => {
    const w = mount(DraftsLane, {
      props: { tasks: [t('a', 'DRAFT'), t('b', 'BACKLOG')], promoting: null },
    });
    const rows = w.findAll('li');
    expect(rows).toHaveLength(2);
    const [open, promote] = rows[0].findAll('button');
    await promote.trigger('click');
    await open.trigger('click');
    expect(w.emitted('promote')).toEqual([['a']]);
    expect((w.emitted('open')![0][0] as Task).id).toBe('a');
    await w.setProps({ promoting: 'a' });
    const busy = w.findAll('li')[0].findAll('button')[1];
    expect(busy.text()).toBe('…');
    expect(busy.attributes('disabled')).toBeDefined();
    expect(w.findAll('li')[1].findAll('button')[1].text()).toBe('Promote ↑');
  });
});
