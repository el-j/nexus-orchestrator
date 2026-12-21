import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount } from '@vue/test-utils';
import OtherProjectsWork from './OtherProjectsWork.vue';
import type { Task } from '../types/domain';

const setProject = vi.fn();
vi.mock('../composables/useProjectState', () => ({
  setProject: (p: string | null) => setProject(p),
}));

const task = (o: Partial<Task>): Task =>
  ({
    id: 't1',
    status: 'PROCESSING',
    instruction: 'fix the bug',
    projectPath: '/work/other-app',
    ...o,
  }) as Task;

describe('OtherProjectsWork', () => {
  beforeEach(() => setProject.mockClear());

  it('renders nothing when no task runs in another project', () => {
    const w = mount(OtherProjectsWork, { props: { tasks: [] } });
    expect(w.find('[data-testid="other-projects-work"]').exists()).toBe(false);
  });

  it('names each task, its project and the provider that runs it', () => {
    const w = mount(OtherProjectsWork, {
      props: {
        tasks: [
          task({ id: 't1', ranBy: 'vscode-copilot-claude-sonnet-5.5 after 3 turn(s)' }),
          task({
            id: 't2',
            status: 'QUEUED',
            providerName: 'LM Studio',
            projectPath: '/work/tool',
          }),
          task({ id: 't3', providerHint: 'Ollama', projectPath: undefined }),
          task({ id: 't4', projectPath: '/work/none' }),
        ],
      },
    });
    const rows = w.findAll('li');
    expect(rows).toHaveLength(4);
    expect(rows[0].text()).toContain('other-app');
    expect(rows[0].text()).toContain('fix the bug');
    expect(rows[0].text()).toContain('vscode-copilot-claude-sonnet-5.5');
    expect(rows[1].text()).toContain('tool');
    expect(rows[1].text()).toContain('LM Studio');
    expect(rows[2].text()).toContain('Ollama');
    expect(rows[2].text()).toContain('—');
    expect(rows[3].text()).toContain('none');
    expect(w.text()).toContain('Running in other projects');
    expect(w.text()).toContain('4');
  });

  it('switches the sidebar to all projects from its button', async () => {
    const w = mount(OtherProjectsWork, { props: { tasks: [task({})] } });
    await w.find('button').trigger('click');
    expect(setProject).toHaveBeenCalledWith(null);
  });
});
