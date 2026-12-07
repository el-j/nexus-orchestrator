import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import OperatorDaemonTab from './OperatorDaemonTab.vue';
import * as wails from '../../types/wails';

vi.mock('../../types/wails', () => ({
  getAllTasks: vi.fn(),
  getCapabilities: vi.fn(),
  request: vi.fn(),
}));

const caps = {
  service: 'nexus',
  build: { version: '0.16.0', commit: 'abc', buildDate: 'x' },
  apiVersion: '1.4',
  auth: { active: 'bearer', modes: ['bearer'] },
  capabilities: [],
};
const task = (id: string, status: string) => ({ id, status, instruction: `do ${id}` });

describe('OperatorDaemonTab', () => {
  beforeEach(() => {
    vi.mocked(wails.getCapabilities).mockReset();
    vi.mocked(wails.getAllTasks).mockReset();
    vi.mocked(wails.request).mockReset();
  });

  it('shows version, health, queue counts and the recent errors', async () => {
    vi.mocked(wails.getCapabilities).mockResolvedValue(caps as never);
    vi.mocked(wails.request).mockResolvedValue(undefined as never);
    vi.mocked(wails.getAllTasks).mockResolvedValue([
      task('a', 'QUEUED'),
      task('b', 'PROCESSING'),
      task('c', 'FAILED'),
      task('d', 'NO_PROVIDER'),
    ] as never);
    const w = mount(OperatorDaemonTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-version]').text()).toContain('0.16.0');
    expect(w.get('[data-testid=operator-health]').text()).toBe('answering');
    expect(w.get('[data-testid=operator-queue]').text()).toBe('1 waiting, 1 running');
    const errs = w.get('[data-testid=operator-errors]').text();
    expect(errs).toContain('NO_PROVIDER · d');
    expect(errs.indexOf('d ·')).toBeLessThan(errs.indexOf('c ·')); // newest first
  });

  it('says so when there are no errors', async () => {
    vi.mocked(wails.getCapabilities).mockResolvedValue(caps as never);
    vi.mocked(wails.request).mockResolvedValue(undefined as never);
    vi.mocked(wails.getAllTasks).mockResolvedValue([]);
    const w = mount(OperatorDaemonTab);
    await flushPromises();
    expect(w.find('[data-testid=operator-no-errors]').exists()).toBe(true);
  });

  it('reports an unreachable daemon and still tolerates a failing task list', async () => {
    vi.mocked(wails.getCapabilities).mockRejectedValue(new Error('connection refused'));
    vi.mocked(wails.getAllTasks).mockRejectedValue(new Error('down'));
    const w = mount(OperatorDaemonTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-daemon-error]').text()).toBe('connection refused');
    expect(w.find('[data-testid=operator-daemon-facts]').exists()).toBe(false);
  });

  it('falls back to a generic message for a non-Error rejection, and refreshes on click', async () => {
    vi.mocked(wails.getCapabilities).mockRejectedValue('nope');
    vi.mocked(wails.getAllTasks).mockResolvedValue([]);
    const w = mount(OperatorDaemonTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-daemon-error]').text()).toBe('The daemon did not answer');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(wails.getCapabilities).toHaveBeenCalledTimes(2);
  });
});
