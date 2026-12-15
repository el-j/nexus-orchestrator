import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import NextUpLane from './NextUpLane.vue';
import type { NextUpItem } from '../utils/missionLanes';
import type { Task } from '../types/domain';

const item = (id: string, tone: NextUpItem['tone'], position: number): NextUpItem => ({
  task: { id, instruction: `Task ${id}` } as Task,
  position,
  reason: `reason ${id}`,
  tone,
});

describe('NextUpLane', () => {
  it('says so when nothing waits', () => {
    expect(
      mount(NextUpLane, { props: { items: [] } })
        .get('[data-testid="next-up-empty"]')
        .text(),
    ).toBe('Nothing is waiting.');
  });

  it('lists the tasks in order with the reason, amber when blocked or waiting', async () => {
    const w = mount(NextUpLane, {
      props: { items: [item('a', 'blocked', 1), item('b', 'waiting', 2), item('c', 'ready', 3)] },
    });
    const rows = w.findAll('li');
    ['a', 'b', 'c'].forEach((id, k) => {
      expect(rows[k].text()).toContain(`Task ${id}`);
      expect(rows[k].text()).toContain(`reason ${id}`);
    });
    expect(rows[0].get('[data-tone]').classes()).toContain('text-amber-300');
    expect(rows[2].get('[data-tone]').classes()).toContain('text-slate-400');
    await rows[1].get('button').trigger('click');
    expect((w.emitted('open')![0][0] as Task).id).toBe('b');
  });
});
