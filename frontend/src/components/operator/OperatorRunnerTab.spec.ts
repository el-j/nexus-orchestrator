import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import OperatorRunnerTab from './OperatorRunnerTab.vue';
import * as wails from '../../types/wails';

vi.mock('../../types/wails', () => ({ getAllTasks: vi.fn(), cancelTask: vi.fn() }));

const t = (id: string, status: string, updatedAt: string, logs = '') =>
  ({ id, status, updatedAt, logs, instruction: `do ${id}` }) as never;

describe('OperatorRunnerTab', () => {
  beforeEach(() => {
    vi.mocked(wails.getAllTasks).mockReset();
    vi.mocked(wails.cancelTask).mockReset();
  });

  it('says so when no task has run', async () => {
    vi.mocked(wails.getAllTasks).mockResolvedValue([]);
    const w = mount(OperatorRunnerTab);
    await flushPromises();
    expect(w.find('[data-testid=operator-idle]').exists()).toBe(true);
  });

  it('shows the running task with its log and cancels it', async () => {
    vi.mocked(wails.getAllTasks)
      .mockResolvedValueOnce([
        t('old', 'COMPLETED', '2026-01-01'),
        t('now', 'PROCESSING', '2026-01-02', 'working'),
      ])
      .mockResolvedValueOnce([t('now', 'CANCELLED', '2026-01-03')]);
    vi.mocked(wails.cancelTask).mockResolvedValue(undefined);
    const w = mount(OperatorRunnerTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-task]').text()).toContain('Running: PROCESSING · now');
    expect(w.get('[data-testid=operator-logs]').text()).toBe('working');
    await w.get('[data-testid=operator-cancel]').trigger('click');
    await flushPromises();
    expect(wails.cancelTask).toHaveBeenCalledWith('now');
    expect(w.get('[data-testid=operator-task]').text()).toContain('Last: CANCELLED');
    expect(w.find('[data-testid=operator-cancel]').exists()).toBe(false);
    expect(w.get('[data-testid=operator-logs]').text()).toBe('(no log yet)');
  });

  it('shows the most recently updated task when none is running, and a queued one is cancellable', async () => {
    vi.mocked(wails.getAllTasks).mockResolvedValue([
      t('a', 'COMPLETED', '2026-01-01'),
      t('b', 'QUEUED', '2026-01-05'),
    ]);
    const w = mount(OperatorRunnerTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-task]').text()).toContain('Last: QUEUED · b');
    expect(w.find('[data-testid=operator-cancel]').exists()).toBe(true);
  });

  it('shows a failed cancel and a failed read, with generic messages for non-Errors', async () => {
    vi.mocked(wails.getAllTasks).mockResolvedValue([t('r', 'PROCESSING', '2026-01-01')]);
    vi.mocked(wails.cancelTask)
      .mockRejectedValueOnce(new Error('too late'))
      .mockRejectedValueOnce(2);
    const w = mount(OperatorRunnerTab);
    await flushPromises();
    await w.get('[data-testid=operator-cancel]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-runner-error]').text()).toBe('too late');
    await w.get('[data-testid=operator-cancel]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-runner-error]').text()).toBe(
      'The task could not be cancelled',
    );

    vi.mocked(wails.getAllTasks)
      .mockRejectedValueOnce(new Error('list down'))
      .mockRejectedValueOnce(3);
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-runner-error]').text()).toBe('list down');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-runner-error]').text()).toBe(
      'The task list could not be read',
    );
  });
});
