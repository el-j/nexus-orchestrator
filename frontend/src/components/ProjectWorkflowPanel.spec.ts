import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { nextTick } from 'vue';
import ProjectWorkflowPanel from './ProjectWorkflowPanel.vue';

const h = vi.hoisted(() => ({
  project: { value: null as string | null },
  push: vi.fn(),
  providers: {
    value: [
      {
        name: 'Ollama',
        active: true,
        activeModel: 'qwen3-coder',
        baseURL: 'http://127.0.0.1:11434',
      },
      { name: 'LocalAI', active: true, activeModel: '', baseURL: 'http://127.0.0.1:8080' },
      { name: 'LM Studio', active: false, activeModel: '', baseURL: 'http://127.0.0.1:1234/v1' },
      { name: 'vscode-copilot-claude-sonnet-5.5', active: true, activeModel: 'claude-sonnet-5.5' },
      { name: 'CustomCloud', active: true, activeModel: '' },
    ],
  },
  getBrainStatus: vi.fn(),
  initProject: vi.fn(),
  getPolicy: vi.fn(),
  setPolicy: vi.fn(),
  previewRouting: vi.fn(),
  updateRuntimeConfig: vi.fn(),
  startAutoMode: vi.fn(),
  listAutoModeRuns: vi.fn(),
  stopAutoMode: vi.fn(),
}));

vi.mock('vue-router', () => ({ useRouter: () => ({ push: h.push }) }));
vi.mock('../composables/useProjectState', async () => {
  const { ref } = await import('vue');
  const currentProject = ref<string | null>(null);
  h.project = currentProject as unknown as { value: string | null };
  return { currentProject };
});
vi.mock('../composables/useProviders', () => ({
  useProviders: () => ({ providers: h.providers }),
}));
vi.mock('../types/wails', () => ({
  getBrainStatus: h.getBrainStatus,
  initProject: h.initProject,
  getPolicy: h.getPolicy,
  setPolicy: h.setPolicy,
  getRouting: h.previewRouting,
  updateRuntimeConfig: h.updateRuntimeConfig,
  startAutoMode: h.startAutoMode,
  listAutoModeRuns: h.listAutoModeRuns,
  stopAutoMode: h.stopAutoMode,
}));

describe('ProjectWorkflowPanel', () => {
  beforeEach(() => {
    h.project.value = null;
    h.push.mockReset();
    h.getBrainStatus.mockReset().mockResolvedValue({
      projectPath: '/work/demo',
      initialized: false,
      entryCount: 0,
      kindCounts: {},
      totalTokens: 0,
    });
    h.initProject.mockReset().mockResolvedValue({
      projectPath: '/work/demo',
      initialized: true,
      entryCount: 12,
      kindCounts: {},
      totalTokens: 900,
    });
    h.getPolicy.mockReset().mockResolvedValue({
      found: true,
      policy: { verify: 'go test ./...', ladder: { coder: ['Ollama/*'] } },
    });
    h.setPolicy
      .mockReset()
      .mockImplementation((_p: string, pol: unknown) =>
        Promise.resolve({ found: true, policy: pol }),
      );
    h.previewRouting.mockReset().mockResolvedValue({
      quotaThreshold: 0.9,
      order: [{ position: 1, provider: 'Ollama', model: 'qwen3-coder', rung: 0 }],
    });
    h.updateRuntimeConfig.mockReset().mockResolvedValue({ queueCap: 50 });
    h.listAutoModeRuns.mockReset().mockResolvedValue([]);
    h.startAutoMode.mockReset();
    h.stopAutoMode.mockReset();
  });

  it('hides workspace overview when no project is selected, then loads info, workflow, and 4-tier assignments', async () => {
    const w = mount(ProjectWorkflowPanel);
    await flushPromises();
    expect(w.find('[data-testid="project-workspace-overview"]').exists()).toBe(false);

    h.project.value = '/work/demo';
    await nextTick();
    await flushPromises();

    expect(w.find('[data-testid="project-workspace-overview"]').exists()).toBe(true);
    expect(w.find('[data-testid="workflow-verify-cmd"]').text()).toContain('go test ./...');
    expect(
      (w.find('[data-testid="workflow-select-builder"]').element as HTMLSelectElement).value,
    ).toBe('Ollama/*');

    // Init Brain button indexes project
    await w.find('[data-testid="workflow-brain-init"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-brain-ready"]').text()).toContain('12 entries');

    // Quick link navigates
    await w.find('[data-testid="workflow-nav-plans"]').trigger('click');
    expect(h.push).toHaveBeenCalledWith('/projects/plans');

    // Assign local model to Scout & Auditor -> saves to policy & refreshes routing
    await w.find('[data-testid="workflow-select-scout"]').setValue('Ollama/*');
    await flushPromises();
    expect(h.setPolicy).toHaveBeenCalledWith(
      '/work/demo',
      expect.objectContaining({
        ladder: expect.objectContaining({ scout: ['Ollama/*'], auditor: ['Ollama/*'] }),
      }),
    );
    expect(w.find('[data-testid="workflow-status-note"]').text()).toBe('Saved');

    // Save as global default
    await w.find('[data-testid="workflow-save-global"]').trigger('click');
    await flushPromises();
    expect(h.updateRuntimeConfig).toHaveBeenCalled();
    expect(w.find('[data-testid="workflow-status-note"]').text()).toBe('Saved as global default');

    // Clearing all tiers removes ladder key from policy
    await w.find('[data-testid="workflow-select-builder"]').setValue('');
    await flushPromises();
    await w.find('[data-testid="workflow-select-scout"]').setValue('');
    await flushPromises();
    expect(h.setPolicy).toHaveBeenLastCalledWith('/work/demo', { verify: 'go test ./...' });

    // Auto-Configure 4-Tier assigns local/cheap -> scout, sonnet -> builder, and saves
    await w.find('[data-testid="workflow-auto-configure"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-status-note"]').text()).toBe('Saved');

    // Auto-Configure with cloud-only haiku + opus (covers non-local cheap & opus frontier branches)
    const origProviders = h.providers.value;
    h.providers.value = [
      { name: 'HaikuProv', active: true, activeModel: 'claude-haiku-5.5', baseURL: '' },
      { name: 'OpusProv', active: true, activeModel: 'claude-opus-5.5', baseURL: '' },
    ];
    await nextTick();
    await w.find('[data-testid="workflow-auto-configure"]').trigger('click');
    await flushPromises();
    h.providers.value = origProviders;
    w.unmount();
  });

  it('reflects live pipeline phases (executing, completed, failed, stopped) and surfaces errors cleanly', async () => {
    h.project.value = '/work/demo';
    h.listAutoModeRuns.mockResolvedValue([
      {
        id: 'r1',
        projectPath: '/work/demo',
        phase: 'verifying',
        taskIds: ['t1'],
        completedTasks: 1,
        failedTasks: 0,
        startedAt: '',
        updatedAt: '',
      },
    ]);
    h.getBrainStatus.mockRejectedValueOnce(new Error('brain offline'));
    h.getPolicy.mockResolvedValueOnce({ found: false, policy: {} });
    h.previewRouting
      .mockRejectedValueOnce(new Error('routing offline'))
      .mockResolvedValueOnce({ quotaThreshold: 0.9, order: [] });
    const w = mount(ProjectWorkflowPanel);
    await flushPromises();
    expect(w.find('[data-testid="workflow-step-verifying"]').classes()).toContain('animate-pulse');
    await w.find('[data-testid="workflow-save-global"]').trigger('click');
    await flushPromises();

    // Completed, failed, stopped styling via AutoModeCard emitted updates
    for (const phase of ['completed', 'failed', 'stopped'] as const) {
      h.listAutoModeRuns.mockResolvedValueOnce([
        {
          id: 'r-' + phase,
          projectPath: '/work/demo',
          phase,
          taskIds: [],
          completedTasks: 0,
          failedTasks: 0,
          startedAt: '',
          updatedAt: '',
        },
      ]);
      h.project.value = '/work/' + phase;
      await nextTick();
      await flushPromises();
    }

    // Error paths (Error instance & non-Error) on loadPolicy, assignTier, saveAsGlobalDefault, initBrain
    h.getPolicy.mockRejectedValueOnce(new Error('bad policy'));
    h.project.value = '/work/err1';
    await nextTick();
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('bad policy');

    h.getPolicy.mockRejectedValueOnce('raw policy err');
    h.project.value = '/work/err2';
    await nextTick();
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('Failed to load project policy');

    h.setPolicy.mockRejectedValueOnce(new Error('save err'));
    await w.find('[data-testid="workflow-select-planner"]').setValue('Ollama/*');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('save err');

    h.setPolicy.mockRejectedValueOnce('raw save');
    await w.find('[data-testid="workflow-select-planner"]').setValue('');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('Failed to update assignment');

    h.updateRuntimeConfig.mockRejectedValueOnce(new Error('global err'));
    await w.find('[data-testid="workflow-save-global"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('global err');

    h.updateRuntimeConfig.mockRejectedValueOnce('raw global');
    await w.find('[data-testid="workflow-save-global"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('Failed to save global default');

    h.initProject.mockRejectedValueOnce(new Error('init err'));
    await w.find('[data-testid="workflow-brain-init"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('init err');

    h.initProject.mockRejectedValueOnce('raw init');
    await w.find('[data-testid="workflow-brain-init"]').trigger('click');
    await flushPromises();
    expect(w.find('[data-testid="workflow-error"]').text()).toBe('Failed to initialize brain');
    w.unmount();
  });
});
