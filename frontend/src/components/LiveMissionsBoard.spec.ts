import { describe, it, expect, beforeEach, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import LiveMissionsBoard from './LiveMissionsBoard.vue';
import type { LiveMission } from '../composables/useMissions';

const m = (id: string): LiveMission => ({
  taskId: id,
  title: `Task ${id}`,
  projectPath: '/p',
  phase: 'working',
  verify: 'none',
  startedAt: '2026-12-15T12:00:00Z',
  lastActivityAt: '2026-12-15T12:00:00Z',
  tail: [],
  elapsedMs: 0,
  idleMs: 0,
  stalled: false,
});
const board = (missions: LiveMission[], over: Record<string, unknown> = {}) =>
  mount(LiveMissionsBoard, { props: { missions, loading: false, error: null, ...over } });

describe('LiveMissionsBoard', () => {
  beforeEach(() => localStorage.clear());

  it('shows a card per mission and counts them', () => {
    const w = board([m('a'), m('b')]);
    expect(w.findAll('article')).toHaveLength(2);
    expect(w.get('[data-testid="live-count"]').text()).toBe('2');
  });

  it('shows placeholders during the first load and a calm line when nothing runs', () => {
    expect(board([], { loading: true }).find('[data-testid="board-loading"]').exists()).toBe(true);
    const idle = board([]);
    expect(idle.get('[data-testid="board-empty"]').text()).toBe('Nothing is running right now.');
    expect(idle.find('[data-testid="board-loading"]').exists()).toBe(false);
    // a reload with missions on show keeps them instead of the placeholders
    const reload = board([m('a')], { loading: true });
    expect(reload.find('[data-testid="board-loading"]').exists()).toBe(false);
    expect(reload.findAll('article')).toHaveLength(1);
  });

  it('says so when a refresh failed and keeps the last missions', () => {
    const w = board([m('a')], { error: 'HTTP 503' });
    expect(w.get('[data-testid="board-error"]').text()).toContain('HTTP 503');
    expect(w.findAll('article')).toHaveLength(1);
  });

  it('switches density and remembers it', async () => {
    const w = board([m('a')]);
    const [cards, rows] = w.findAll('button[aria-pressed]');
    expect(cards.attributes('aria-pressed')).toBe('true');
    await rows.trigger('click');
    expect(rows.attributes('aria-pressed')).toBe('true');
    expect(w.find('[role="progressbar"]').exists()).toBe(false);
    expect(localStorage.getItem('nexus.missions.density')).toBe('rows');
    expect(
      board([m('a')])
        .find('[role="progressbar"]')
        .exists(),
    ).toBe(false);
    await cards.trigger('click');
    expect(w.find('[role="progressbar"]').exists()).toBe(true);
  });

  it('works without storage', async () => {
    const get = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    const set = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked');
    });
    const w = board([m('a')]);
    await w.findAll('button[aria-pressed]')[1].trigger('click');
    expect(w.findAll('button[aria-pressed]')[1].attributes('aria-pressed')).toBe('true');
    get.mockRestore();
    set.mockRestore();
  });

  it('shows 30 missions and the rest on request', async () => {
    const many = Array.from({ length: 70 }, (_, i) => m(`t${i}`));
    const w = board(many);
    expect(w.findAll('article')).toHaveLength(30);
    expect(w.get('[data-testid="show-more"]').text()).toBe('Show 30 more (40 hidden)');
    await w.get('[data-testid="show-more"]').trigger('click');
    expect(w.findAll('article')).toHaveLength(60);
    await w.get('[data-testid="show-more"]').trigger('click');
    expect(w.findAll('article')).toHaveLength(70);
    expect(w.find('[data-testid="show-more"]').exists()).toBe(false);
  });

  it('passes open and cancel of a card on', async () => {
    const w = board([m('a')]);
    const [open, cancel] = w.findAll('article button');
    await open.trigger('click');
    await cancel.trigger('click');
    expect(w.emitted('open')).toEqual([['a']]);
    expect(w.emitted('cancel')).toEqual([['a']]);
  });
});
