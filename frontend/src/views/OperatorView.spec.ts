import { describe, it, expect, vi } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import OperatorView from './OperatorView.vue';

vi.mock('../types/wails', () => ({
  getAllTasks: vi.fn().mockResolvedValue([]),
  getCapabilities: vi.fn().mockRejectedValue(new Error('x')),
  request: vi.fn(),
  getProviders: vi.fn().mockResolvedValue([]),
  getUsage: vi.fn().mockResolvedValue({ totals: { calls: 0, inputTokens: 0, outputTokens: 0 } }),
  getRouting: vi.fn(),
  getBrainStatus: vi.fn(),
  cancelTask: vi.fn(),
}));

describe('OperatorView', () => {
  it('opens on the daemon tab and switches between the four tabs', async () => {
    const w = mount(OperatorView);
    await flushPromises();
    expect(w.find('[data-testid=operator-daemon]').exists()).toBe(true);
    for (const [tab, panel] of [
      ['router', 'operator-router'],
      ['brain', 'operator-brain'],
      ['runner', 'operator-runner'],
      ['daemon', 'operator-daemon'],
    ] as const) {
      await w.get(`[data-testid=operator-tab-${tab}]`).trigger('click');
      await flushPromises();
      expect(w.find(`[data-testid=${panel}]`).exists()).toBe(true);
      expect(w.get(`[data-testid=operator-tab-${tab}]`).attributes('aria-selected')).toBe('true');
    }
  });
});
