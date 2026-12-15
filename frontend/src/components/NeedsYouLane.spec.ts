import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import NeedsYouLane from './NeedsYouLane.vue';
import type { NeedsYouItem } from '../utils/missionLanes';
import type { Task } from '../types/domain';

const item = (id: string, detail: string): NeedsYouItem => ({
  task: { id, instruction: `Task ${id}` } as Task,
  label: 'FAILED',
  detail,
});

describe('NeedsYouLane', () => {
  it('is quiet when nothing needs the operator', () => {
    const w = mount(NeedsYouLane, { props: { items: [], retrying: null } });
    expect(w.get('[data-testid="needs-you-empty"]').text()).toBe('Nothing needs you.');
    expect(w.classes()).toContain('border-white/10');
  });

  it('lists failures with their last log line and emits retry and open', async () => {
    const w = mount(NeedsYouLane, {
      props: { items: [item('a', 'verification failed 3 of 3'), item('b', '')], retrying: null },
    });
    expect(w.classes()).toContain('border-red-400/35');
    const rows = w.findAll('li');
    expect(rows[0].text()).toContain('verification failed 3 of 3');
    expect(rows[1].text()).not.toContain('verification');
    const [retry, open] = rows[0].findAll('button');
    await retry.trigger('click');
    await open.trigger('click');
    expect(w.emitted('retry')).toEqual([['a']]);
    expect((w.emitted('open')![0][0] as Task).id).toBe('a');
  });

  it('disables Retry for the task being queued again', () => {
    const w = mount(NeedsYouLane, {
      props: { items: [item('a', ''), item('b', '')], retrying: 'a' },
    });
    const rows = w.findAll('li');
    expect(rows[0].findAll('button')[0].attributes('disabled')).toBeDefined();
    expect(rows[1].findAll('button')[0].attributes('disabled')).toBeUndefined();
  });
});
