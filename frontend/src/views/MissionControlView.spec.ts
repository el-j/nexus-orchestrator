import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { shallowMount, flushPromises, type VueWrapper } from '@vue/test-utils';
import MissionControlView from './MissionControlView.vue';
import * as api from '../types/wails';
import type { Task } from '../types/domain';

const added = vi.hoisted(() => vi.fn());
const confirm = vi.hoisted(() => ({ run: null as null | (() => void) }));

vi.mock('../types/wails', () => ({
  getQueue: vi.fn(),
  getAllTasks: vi.fn(),
  getProviders: vi.fn(),
  listAISessions: vi.fn(),
  getMissions: vi.fn(),
  cancelTask: vi.fn(),
  promoteTask: vi.fn(),
  createDraft: vi.fn(),
  updateTask: vi.fn(),
  deregisterAISession: vi.fn(),
  purgeDisconnectedSessions: vi.fn(),
  submitTask: vi.fn(),
  setAISessionPreference: vi.fn(),
}));
vi.mock('../composables/useToast', () => ({ useToast: () => ({ add: added }) }));
vi.mock('../composables/useServerUrl', () => ({
  resolveServerUrl: vi.fn().mockResolvedValue('http://localhost:63987'),
}));
vi.mock('../composables/useProjectState', () => ({ currentProject: { value: null } }));
vi.mock('../composables/useConfirmDialog', () => ({
  useConfirmDialog: () => ({
    showConfirm: (_t: string, _m: string, run: () => void) => (confirm.run = run),
    confirmProps: { open: false },
    confirmListeners: {},
  }),
}));

const iso = (minAgo: number) => new Date(Date.now() - minAgo * 60_000).toISOString();
const task = (o: Partial<Task>): Task => ({
  id: 'T',
  instruction: 'do it',
  status: 'QUEUED',
  createdAt: iso(10),
  updatedAt: iso(10),
  projectPath: '/test',
  targetFile: '',
  contextFiles: [],
  modelId: '',
  providerHint: '',
  command: 'auto',
  logs: '',
  ...o,
});
const mission = (id: string, project = '/test') => ({
  taskId: id,
  title: `Mission ${id}`,
  projectPath: project,
  phase: 'working',
  verify: 'none',
  startedAt: iso(2),
  lastActivityAt: iso(1),
  tail: [],
});

let wrappers: VueWrapper[] = [];
async function mountView(queue: Task[] = [], history: Task[] = [], missions: unknown[] = []) {
  vi.mocked(api.getQueue).mockResolvedValue(queue);
  vi.mocked(api.getAllTasks).mockResolvedValue([...queue, ...history]);
  vi.mocked(api.getMissions).mockResolvedValue(missions as never);
  const w = shallowMount(MissionControlView);
  wrappers.push(w);
  await flushPromises();
  return w;
}
const child = (w: VueWrapper, name: string) => w.findComponent({ name });
const state = async () =>
  (await import('../composables/useProjectState')).currentProject as { value: string | null };

describe('MissionControlView', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    confirm.run = null;
    vi.mocked(api.getProviders).mockResolvedValue([
      { name: 'Claude', active: true, activeModel: 'opus', models: [] },
    ]);
    vi.mocked(api.listAISessions).mockResolvedValue([
      {
        id: 's1',
        agentName: 'copilot',
        status: 'active',
        projectPath: '/test',
        lastActivity: iso(0),
        source: 'mcp',
        createdAt: iso(0),
        updatedAt: iso(0),
      },
      {
        id: 's2',
        agentName: 'gone',
        status: 'disconnected',
        lastActivity: iso(0),
        source: 'mcp',
        createdAt: iso(0),
        updatedAt: iso(0),
      },
    ] as never);
    vi.mocked(api.promoteTask).mockResolvedValue({} as never);
    vi.mocked(api.cancelTask).mockResolvedValue(undefined);
  });
  afterEach(() => {
    wrappers.forEach((w) => w.unmount());
    wrappers = [];
  });

  it('composes the pulse, the live board, the lanes, the rail and the drawers', async () => {
    const w = await mountView([task({ id: 'q1' })], [], [mission('m1')]);
    for (const name of [
      'MissionPulse',
      'LiveMissionsBoard',
      'AgentsWorkingLane',
      'NextUpLane',
      'NeedsYouLane',
      'DraftsLane',
      'ProvidersRail',
      'UsageCard',
      'NewTaskDrawer',
      'TaskDetailDrawer',
    ]) {
      expect(child(w, name).exists(), name).toBe(true);
    }
    expect(child(w, 'LiveMissionsBoard').props('missions')).toHaveLength(1);
    expect(child(w, 'AgentsWorkingLane').props('sessions')).toHaveLength(1);
    expect(child(w, 'NextUpLane').props('items')).toHaveLength(1);
    expect(child(w, 'ProvidersRail').props('providers')).toHaveLength(1);
    expect(child(w, 'MissionPulse').props()).toMatchObject({
      queued: 1,
      running: 0,
      waiting: 0,
      needsYou: 0,
      waitingUntil: null,
    });
  });

  it('counts waiting work and the time it resumes', async () => {
    const early = new Date(Date.now() + 600_000).toISOString();
    const late = new Date(Date.now() + 1_200_000).toISOString();
    const w = await mountView([
      task({ id: 'a', status: 'WAITING', waitUntil: late }),
      task({ id: 'b', status: 'WAITING', waitUntil: early }),
      task({ id: 'c', status: 'WAITING' }),
    ]);
    expect(child(w, 'MissionPulse').props()).toMatchObject({ waiting: 3, waitingUntil: early });
  });

  it('shows failures of the last day in Needs you and queues a task again from there', async () => {
    const w = await mountView(
      [],
      [task({ id: 'f1', status: 'FAILED', updatedAt: iso(5), logs: 'boom' })],
    );
    expect(child(w, 'MissionPulse').props('needsYou')).toBe(1);
    expect(child(w, 'NeedsYouLane').props('items')[0].detail).toBe('boom');
    child(w, 'NeedsYouLane').vm.$emit('retry', 'f1');
    await flushPromises();
    expect(api.promoteTask).toHaveBeenCalledWith('f1');
    expect(added).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'success', summary: 'Task queued again' }),
    );
    vi.mocked(api.promoteTask).mockResolvedValueOnce({ warning: 'busy' } as never);
    child(w, 'NeedsYouLane').vm.$emit('retry', 'f1');
    await flushPromises();
    expect(added).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'warn', detail: 'busy' }),
    );
    vi.mocked(api.promoteTask).mockRejectedValueOnce(new Error('nope'));
    child(w, 'NeedsYouLane').vm.$emit('retry', 'f1');
    await flushPromises();
    expect(added).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', summary: 'Retry Failed' }),
    );
    expect(child(w, 'NeedsYouLane').props('retrying')).toBeNull();
  });

  it('scrolls to Needs you when the pulse asks for it', async () => {
    const w = await mountView();
    const el = document.createElement('div');
    el.id = 'needs-you';
    el.scrollIntoView = vi.fn();
    document.body.appendChild(el);
    child(w, 'MissionPulse').vm.$emit('review');
    expect(el.scrollIntoView).toHaveBeenCalled();
    el.remove();
    expect(() => child(w, 'MissionPulse').vm.$emit('review')).not.toThrow();
  });

  it('promotes a draft and says why when it is not promoted or fails', async () => {
    const w = await mountView([task({ id: 'd1', status: 'DRAFT' })]);
    expect(child(w, 'DraftsLane').props('tasks')).toHaveLength(1);
    child(w, 'DraftsLane').vm.$emit('promote', 'd1');
    await flushPromises();
    expect(api.promoteTask).toHaveBeenCalledWith('d1');
    vi.mocked(api.promoteTask).mockResolvedValueOnce({ warning: 'not now' } as never);
    child(w, 'DraftsLane').vm.$emit('promote', 'd1');
    await flushPromises();
    expect(added).toHaveBeenCalledWith(
      expect.objectContaining({ summary: 'Not Promoted', detail: 'not now' }),
    );
    vi.mocked(api.promoteTask).mockRejectedValueOnce(new Error('x'));
    child(w, 'DraftsLane').vm.$emit('promote', 'd1');
    await flushPromises();
    expect(added).toHaveBeenCalledWith(expect.objectContaining({ summary: 'Promote Failed' }));
  });

  it('ignores a second promote while one is running', async () => {
    const w = await mountView([task({ id: 'd1', status: 'DRAFT' })]);
    let release!: () => void;
    vi.mocked(api.promoteTask).mockReturnValueOnce(
      new Promise((r) => (release = () => r({} as never))),
    );
    child(w, 'DraftsLane').vm.$emit('promote', 'd1');
    child(w, 'DraftsLane').vm.$emit('promote', 'd1');
    release();
    await flushPromises();
    expect(api.promoteTask).toHaveBeenCalledTimes(1);
  });

  it('opens a mission or a lane task in the detail drawer', async () => {
    const q = task({ id: 'q1' });
    const w = await mountView([q], [], [mission('q1')]);
    child(w, 'LiveMissionsBoard').vm.$emit('open', 'q1');
    await flushPromises();
    expect(child(w, 'TaskDetailDrawer').props()).toMatchObject({ modelValue: true });
    expect((child(w, 'TaskDetailDrawer').props('task') as Task).id).toBe('q1');
    child(w, 'LiveMissionsBoard').vm.$emit('open', 'unknown');
    child(w, 'NextUpLane').vm.$emit('open', q);
    await flushPromises();
    expect((child(w, 'TaskDetailDrawer').props('task') as Task).id).toBe('q1');
    child(w, 'TaskDetailDrawer').vm.$emit('update:modelValue', false);
    await flushPromises();
    expect(child(w, 'TaskDetailDrawer').props('modelValue')).toBe(false);
    const before = vi.mocked(api.getMissions).mock.calls.length;
    child(w, 'TaskDetailDrawer').vm.$emit('cancelled', 'q1');
    child(w, 'TaskDetailDrawer').vm.$emit('retried', 'q1');
    await flushPromises();
    expect(vi.mocked(api.getMissions).mock.calls.length).toBeGreaterThan(before);
  });

  it('asks before it cancels a mission, then cancels and refreshes', async () => {
    const w = await mountView([], [], [mission('m1')]);
    child(w, 'LiveMissionsBoard').vm.$emit('cancel', 'm1');
    expect(confirm.run).not.toBeNull();
    expect(api.cancelTask).not.toHaveBeenCalled();
    const before = vi.mocked(api.getMissions).mock.calls.length;
    confirm.run!();
    await flushPromises();
    expect(api.cancelTask).toHaveBeenCalledWith('m1');
    expect(vi.mocked(api.getMissions).mock.calls.length).toBeGreaterThan(before);
    vi.mocked(api.cancelTask).mockRejectedValueOnce(new Error('late'));
    child(w, 'LiveMissionsBoard').vm.$emit('cancel', 'unknown-id');
    confirm.run!();
    await flushPromises();
    expect(added).toHaveBeenCalledWith(expect.objectContaining({ summary: 'Cancel Failed' }));
  });

  it('opens the new task drawer from the button and the n key, but not while typing', async () => {
    const w = await mountView();
    const open = () => child(w, 'NewTaskDrawer').props('modelValue');
    expect(open()).toBe(false);
    child(w, 'MissionPulse').vm.$emit('new');
    await flushPromises();
    expect(open()).toBe(true);
    child(w, 'NewTaskDrawer').vm.$emit('update:modelValue', false);
    await flushPromises();
    const press = (init: KeyboardEventInit, target: HTMLElement = document.body) => {
      target.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, ...init }));
      return flushPromises();
    };
    const input = document.createElement('input');
    document.body.appendChild(input);
    await press({ key: 'n' }, input);
    expect(open()).toBe(false);
    const editable = document.createElement('div');
    Object.defineProperty(editable, 'isContentEditable', { value: true });
    document.body.appendChild(editable);
    await press({ key: 'n' }, editable);
    expect(open()).toBe(false);
    await press({ key: 'n', ctrlKey: true });
    await press({ key: 'x' });
    expect(open()).toBe(false);
    await press({ key: 'n' });
    expect(open()).toBe(true);
    await press({ key: 'n' });
    input.remove();
    editable.remove();
  });

  it('refreshes tasks and missions when the drawer submitted a task', async () => {
    const w = await mountView();
    const before = vi.mocked(api.getQueue).mock.calls.length;
    child(w, 'NewTaskDrawer').vm.$emit('submitted', 'x');
    await flushPromises();
    expect(vi.mocked(api.getQueue).mock.calls.length).toBeGreaterThan(before);
  });

  it('reads history again when a mission ends', async () => {
    const w = await mountView([], [], [mission('m1')]);
    const before = vi.mocked(api.getAllTasks).mock.calls.length;
    vi.mocked(api.getMissions).mockResolvedValue([]);
    child(w, 'LiveMissionsBoard').vm.$emit('cancel', 'm1');
    confirm.run!();
    await flushPromises();
    expect(vi.mocked(api.getAllTasks).mock.calls.length).toBeGreaterThan(before);
  });

  it('keeps recent history reachable: toggles all history and its filters', async () => {
    const done = task({
      id: 'h1',
      status: 'COMPLETED',
      updatedAt: iso(5),
      ranBy: 'Claude',
      durationMs: 1500,
      instruction: 'finished work',
    });
    const old = task({
      id: 'h2',
      status: 'FAILED',
      updatedAt: iso(300),
      providerName: 'Ollama',
      instruction: 'older failure',
    });
    const w = await mountView([], [done, old]);
    expect(w.text()).toContain('finished work');
    expect(w.text()).not.toContain('older failure');
    const toggle = w.findAll('button').find((b) => b.text() === 'All history')!;
    await toggle.trigger('click');
    expect(w.text()).toContain('older failure');
    const failed = w.findAll('button[aria-pressed]').find((b) => b.text() === 'Failed')!;
    await failed.trigger('click');
    expect(w.text()).not.toContain('finished work');
    expect(failed.attributes('aria-pressed')).toBe('true');
    await w
      .findAll('button')
      .find((b) => b.text() === 'Show recent')!
      .trigger('click');
    await w
      .findAll('li button')
      .find((b) => b.text().includes('finished work'))!
      .trigger('click');
    expect((child(w, 'TaskDetailDrawer').props('task') as Task).id).toBe('h1');
  });

  it('says so when there is no history yet', async () => {
    expect((await mountView()).text()).toContain('No completed tasks yet');
  });

  it('narrows the board, the lanes and the sessions to the chosen project and names the rest', async () => {
    const project = await state();
    project.value = '/somewhere-else';
    try {
      const w = await mountView([task({ id: 'q1', status: 'PROCESSING' })], [], [mission('m1')]);
      expect(child(w, 'LiveMissionsBoard').props('missions')).toHaveLength(0);
      expect(child(w, 'NextUpLane').props('items')).toHaveLength(0);
      expect(child(w, 'AgentsWorkingLane').props('sessions')).toHaveLength(0);
      expect(child(w, 'MissionPulse').props('running')).toBe(1);
      expect((child(w, 'OtherProjectsWork').props('tasks') as Task[]).map((t) => t.id)).toEqual([
        'q1',
      ]);
    } finally {
      project.value = null;
    }
  });
});
