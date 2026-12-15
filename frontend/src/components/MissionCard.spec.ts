import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import MissionCard from './MissionCard.vue';
import type { LiveMission } from '../composables/useMissions';

const mission = (o: Partial<LiveMission> = {}): LiveMission => ({
  taskId: 't1',
  title: 'Add the select',
  projectPath: '/work/nexus',
  provider: 'Claude',
  model: 'opus',
  reason: 'pinned by the task',
  phase: 'working',
  turn: 7,
  maxTurns: 40,
  verify: 'running',
  verifyAttempt: 1,
  step: 'edit_file a.go',
  startedAt: '2026-12-15T12:00:00Z',
  lastActivityAt: '2026-12-15T12:00:00Z',
  tail: ['one', 'two'],
  elapsedMs: 760_000,
  idleMs: 1000,
  stalled: false,
  ...o,
});
const card = (m: LiveMission, density: 'cards' | 'rows' = 'cards') =>
  mount(MissionCard, { props: { mission: m, density } });

describe('MissionCard', () => {
  it('shows the project, timer, route, progress, step, verification and output', () => {
    const w = card(mission());
    const t = w.text();
    expect(t).toContain('PROCESSING');
    expect(t).toContain('nexus');
    expect(w.get('[data-testid="elapsed"]').text()).toBe('12:40');
    expect(w.get('[data-testid="route"]').text()).toBe('Claude / opus · pinned by the task');
    expect(w.get('[data-testid="turn"]').text()).toBe('turn 7 of 40');
    expect(w.get('[data-testid="verify"]').text()).toBe('verify: attempt 1 running');
    expect(w.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('18');
    expect(w.get('[data-testid="step"]').text()).toBe('› edit_file a.go');
    expect(w.get('[data-testid="tail"]').text()).toBe('one\ntwo');
    expect(w.find('[data-testid="stall"]').exists()).toBe(false);
  });

  it('words every verification state', () => {
    const verify = (v: LiveMission['verify'], attempt?: number) =>
      card(mission({ verify: v, verifyAttempt: attempt }))
        .get('[data-testid="verify"]')
        .text();
    expect(verify('none')).toBe('verify: not yet');
    expect(verify('passed')).toBe('verify: passed');
    expect(verify('failed', 2)).toBe('verify: attempt 2 failed');
    expect(verify('running')).toBe('verify: attempt 0 running');
  });

  it('copes with a mission that has no provider, model, reason, step, turn or project yet', () => {
    const w = card(
      mission({
        phase: 'routing',
        provider: undefined,
        model: undefined,
        reason: undefined,
        step: undefined,
        turn: undefined,
        maxTurns: undefined,
        projectPath: '',
      }),
    );
    expect(w.text()).toContain('ROUTING');
    expect(w.text()).toContain('—');
    expect(w.get('[data-testid="route"]').text()).toBe('Choosing a provider…');
    expect(w.get('[data-testid="turn"]').text()).toBe('working');
    expect(w.get('[role="progressbar"]').attributes('aria-valuenow')).toBeUndefined();
    expect(w.find('[data-testid="step"]').exists()).toBe(false);
    expect(
      card(mission({ model: undefined, reason: undefined }))
        .get('[data-testid="route"]')
        .text(),
    ).toBe('Claude');
    expect(
      card(mission({ turn: undefined }))
        .get('[data-testid="turn"]')
        .text(),
    ).toBe('turn 0 of 40');
    expect(
      card(mission({ turn: 99 }))
        .get('[role="progressbar"]')
        .attributes('aria-valuenow'),
    ).toBe('100');
  });

  it('turns amber with a warning when the mission is stalled', () => {
    const w = card(mission({ stalled: true, idleMs: 252_000 }));
    expect(w.text()).toContain('NO ACTIVITY');
    expect(w.get('[data-testid="stall"]').text()).toBe(
      'No activity for 4m 12s. The provider may be stuck.',
    );
    expect(w.classes().join(' ')).toContain('border-amber-400/40');
  });

  it('emits open and cancel with the task id', async () => {
    const w = card(mission());
    const [open, cancel] = w.findAll('button');
    await open.trigger('click');
    await cancel.trigger('click');
    expect(w.emitted('open')).toEqual([['t1']]);
    expect(w.emitted('cancel')).toEqual([['t1']]);
  });

  describe('copy id', () => {
    beforeEach(() => vi.useRealTimers());
    it('copies the id and confirms, and stays quiet when the clipboard is unavailable', async () => {
      const writeText = vi.fn().mockResolvedValue(undefined);
      Object.assign(navigator, { clipboard: { writeText } });
      vi.useFakeTimers({ toFake: ['setTimeout'] });
      const w = card(mission());
      const copy = w.findAll('button')[2];
      await copy.trigger('click');
      await flushPromises();
      expect(writeText).toHaveBeenCalledWith('t1');
      expect(copy.text()).toBe('Copied');
      vi.advanceTimersByTime(1500);
      await flushPromises();
      expect(copy.text()).toBe('Copy id');
      vi.useRealTimers();
      writeText.mockRejectedValueOnce(new Error('denied'));
      const w2 = card(mission());
      await w2.findAll('button')[2].trigger('click');
      await flushPromises();
      expect(w2.findAll('button')[2].text()).toBe('Copy id');
    });
  });

  it('freezes the output tail while the pointer is over it', async () => {
    const w = card(mission());
    const tail = w.get('[data-testid="tail"]');
    await tail.trigger('mouseenter');
    await w.setProps({ mission: mission({ tail: ['one', 'two', 'three'] }) });
    expect(tail.text()).toBe('one\ntwo');
    await tail.trigger('mouseleave');
    expect(tail.text()).toBe('one\ntwo\nthree');
  });

  it('follows the output to the bottom unless it is paused', async () => {
    const w = mount(MissionCard, {
      props: { mission: mission(), density: 'cards' },
      attachTo: document.body,
    });
    const el = w.get('[data-testid="tail"]').element as HTMLElement;
    Object.defineProperty(el, 'scrollHeight', { value: 500, configurable: true });
    await w.setProps({ mission: mission({ tail: ['a', 'b', 'c'] }) });
    await flushPromises();
    expect(el.scrollTop).toBe(500);
    await w.get('[data-testid="tail"]').trigger('mouseenter');
    el.scrollTop = 7;
    await w.setProps({ mission: mission({ tail: ['a', 'b', 'c', 'd'] }) });
    await flushPromises();
    expect(el.scrollTop).toBe(7);
    w.unmount();
  });

  it('keeps working when the output element is gone', async () => {
    const w = card(mission(), 'rows');
    await w.setProps({ mission: mission({ tail: ['x'] }) });
    expect(w.find('[data-testid="tail"]').exists()).toBe(false);
  });

  it('shows one compact line in rows density, without progress bar, output or copy button', () => {
    const w = card(mission(), 'rows');
    expect(w.find('[role="progressbar"]').exists()).toBe(false);
    expect(w.find('[data-testid="tail"]').exists()).toBe(false);
    expect(w.findAll('button')).toHaveLength(2);
    expect(w.text()).toContain('turn 7 of 40');
    expect(w.text()).toContain('Add the select');
  });
});
