import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import OperatorRouterTab from './OperatorRouterTab.vue';
import * as wails from '../../types/wails';
import { currentProject } from '../../composables/useProjectState';

vi.mock('../../types/wails', () => ({
  getProviders: vi.fn(),
  getRouting: vi.fn(),
  getUsage: vi.fn(),
}));

const usage = {
  since: 'x',
  totals: { provider: '', calls: 4, inputTokens: 100, outputTokens: 20 },
  usage: [],
};

describe('OperatorRouterTab', () => {
  beforeEach(() => {
    vi.mocked(wails.getProviders)
      .mockReset()
      .mockResolvedValue([
        { name: 'Ollama', active: true, activeModel: 'llama', models: [] },
        { name: 'Cloud', active: false, activeModel: '', models: [] },
      ]);
    vi.mocked(wails.getUsage)
      .mockReset()
      .mockResolvedValue(usage as never);
    vi.mocked(wails.getRouting).mockReset();
    currentProject.value = null;
  });

  it('lists providers and usage; without a project there is no routing order', async () => {
    const w = mount(OperatorRouterTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-providers]').text()).toContain('up · Ollama · llama');
    expect(w.get('[data-testid=operator-providers]').text()).toContain('down · Cloud · —');
    expect(w.get('[data-testid=operator-usage]').text()).toContain('4 calls');
    expect(w.get('[data-testid=operator-usage]').text()).toContain('120 tokens');
    expect(w.find('[data-testid=operator-order]').exists()).toBe(false);
    expect(wails.getRouting).not.toHaveBeenCalled();
  });

  it('reads the routing of the project that is typed in', async () => {
    vi.mocked(wails.getRouting).mockResolvedValue({
      role: '',
      ladder: [],
      quotaThreshold: 0.8,
      order: [],
    } as never);
    const w = mount(OperatorRouterTab);
    await flushPromises();
    await w.get('[data-testid=operator-project]').setValue('/typed');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(wails.getRouting).toHaveBeenCalledWith('/typed');
  });

  it('shows the routing order with a cooldown for the selected project', async () => {
    currentProject.value = '/p';
    vi.mocked(wails.getRouting).mockResolvedValue({
      role: '',
      ladder: [],
      quotaThreshold: 0.8,
      order: [
        { position: 1, provider: 'Ollama', model: 'llama', rung: 0 },
        { position: 2, provider: 'Cloud', rung: -1, coolingUntil: '12:00' },
      ],
    } as never);
    const w = mount(OperatorRouterTab);
    await flushPromises();
    const order = w.get('[data-testid=operator-order]').text();
    expect(order).toContain('1. Ollama llama');
    expect(order).toContain('cooling until 12:00');
    expect(wails.getRouting).toHaveBeenCalledWith('/p');
  });

  it('shows why it failed, with a generic message for a non-Error, and refreshes', async () => {
    vi.mocked(wails.getProviders)
      .mockRejectedValueOnce(new Error('boom'))
      .mockRejectedValueOnce('x');
    const w = mount(OperatorRouterTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-router-error]').text()).toBe('boom');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-router-error]').text()).toBe(
      'The router state could not be read',
    );
  });
});
