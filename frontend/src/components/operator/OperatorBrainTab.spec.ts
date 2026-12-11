import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import OperatorBrainTab from './OperatorBrainTab.vue';
import * as wails from '../../types/wails';
import { currentProject } from '../../composables/useProjectState';

vi.mock('../../types/wails', () => ({ getBrainStatus: vi.fn() }));

const status = {
  projectPath: '/p',
  initialized: true,
  entryCount: 5,
  kindCounts: { architecture: 3, learning: 2 },
  totalTokens: 900,
  lastUpdated: '2026-12-07T10:00:00Z',
};

describe('OperatorBrainTab', () => {
  beforeEach(() => {
    vi.mocked(wails.getBrainStatus).mockReset();
    currentProject.value = null;
  });

  it('shows nothing to read until a project is named', async () => {
    const w = mount(OperatorBrainTab);
    await flushPromises();
    expect(wails.getBrainStatus).not.toHaveBeenCalled();
    expect(w.find('[data-testid=operator-brain-facts]').exists()).toBe(false);
  });

  it('reads the project that is typed in', async () => {
    vi.mocked(wails.getBrainStatus).mockResolvedValue(status);
    const w = mount(OperatorBrainTab);
    await flushPromises();
    await w.get('[data-testid=operator-brain-project]').setValue('/typed');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(wails.getBrainStatus).toHaveBeenCalledWith('/typed');
  });

  it('shows the index state, kinds and freshness of the selected project', async () => {
    currentProject.value = '/p';
    vi.mocked(wails.getBrainStatus).mockResolvedValue(status);
    const w = mount(OperatorBrainTab);
    await flushPromises();
    const facts = w.get('[data-testid=operator-brain-facts]').text();
    expect(facts).toContain('initialised');
    expect(facts).toContain('5 (3 architecture, 2 learning)');
    expect(w.get('[data-testid=operator-brain-updated]').text()).toBe('2026-12-07T10:00:00Z');
  });

  it('says "never" and "not initialised" for an empty brain', async () => {
    currentProject.value = '/p';
    vi.mocked(wails.getBrainStatus).mockResolvedValue({
      projectPath: '/p',
      initialized: false,
      entryCount: 0,
      kindCounts: {},
      totalTokens: 0,
    });
    const w = mount(OperatorBrainTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-brain-facts]').text()).toContain('not initialised');
    expect(w.get('[data-testid=operator-brain-updated]').text()).toBe('never');
  });

  it('shows a failure and clears the facts, with a generic message for a non-Error', async () => {
    currentProject.value = '/p';
    vi.mocked(wails.getBrainStatus)
      .mockRejectedValueOnce(new Error('no brain'))
      .mockRejectedValueOnce(1);
    const w = mount(OperatorBrainTab);
    await flushPromises();
    expect(w.get('[data-testid=operator-brain-error]').text()).toBe('no brain');
    await w.get('[data-testid=operator-refresh]').trigger('click');
    await flushPromises();
    expect(w.get('[data-testid=operator-brain-error]').text()).toBe(
      'The brain status could not be read',
    );
    expect(w.find('[data-testid=operator-brain-facts]').exists()).toBe(false);
  });
});
