import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { AISession, NexusClient, Provider, Task } from './nexusClient';

const statusBarItem = {
  text: '',
  tooltip: '',
  command: undefined as string | undefined,
  show: vi.fn(),
  dispose: vi.fn(),
};

vi.mock('vscode', () => ({
  StatusBarAlignment: { Left: 1 },
  window: {
    createStatusBarItem: vi.fn(() => statusBarItem),
  },
}));

vi.mock('./activityLog', () => ({
  getActivitySnapshot: vi.fn(() => ({ lastQueuedTaskId: 'task-12345678' })),
}));

describe('NexusStatusBar', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    statusBarItem.text = '';
    statusBarItem.tooltip = '';
  });

  it('renders route-aware queue and session counts', async () => {
    const { NexusStatusBar } = await import('./statusBar');

    const client = {
      health: vi.fn().mockResolvedValue(true),
      getProviders: vi
        .fn<() => Promise<Provider[]>>()
        .mockResolvedValue([{ name: 'Mock', active: true }]),
      getTasks: vi.fn<() => Promise<Task[]>>().mockResolvedValue([
        {
          id: 'task-12345678',
          projectPath: '/workspace',
          targetFile: 'file.ts',
          instruction: 'Queued task',
          contextFiles: [],
          status: 'QUEUED',
          createdAt: '2026-03-13T01:00:00.000Z',
          updatedAt: '2026-03-13T01:00:01.000Z',
        },
      ]),
      getAISessions: vi.fn<() => Promise<AISession[]>>().mockResolvedValue([
        {
          id: 'v1',
          agentName: 'GitHub Copilot',
          source: 'vscode',
          status: 'active',
          lastActivity: '2026-03-13T01:00:00.000Z',
        },
        {
          id: 'm1',
          agentName: 'Claude',
          source: 'mcp',
          status: 'active',
          lastActivity: '2026-03-13T01:00:00.000Z',
        },
      ]),
      getActivities: vi.fn().mockResolvedValue([]),
    } as unknown as NexusClient;

    const bar = new NexusStatusBar(client);
    await bar.update();

    expect(statusBarItem.text).toContain('Q1');
    expect(statusBarItem.text).toContain('M1');
    expect(statusBarItem.text).toContain('V1');
    expect(String(statusBarItem.tooltip)).toContain('MCP sessions: 1');
    expect(String(statusBarItem.tooltip)).toContain('Copilot direct sessions: 1');
  });

  it('puts the pulse counts of Mission Control in the tooltip', async () => {
    const { NexusStatusBar } = await import('./statusBar');
    const at = (minAgo: number) => new Date(Date.now() - minAgo * 60_000).toISOString();
    const task = (id: string, status: Task['status'], minAgo: number): Task => ({
      id,
      projectPath: '/w',
      targetFile: 'f.ts',
      instruction: id,
      contextFiles: [],
      status,
      createdAt: at(minAgo),
      updatedAt: at(minAgo),
    });
    const client = {
      health: vi.fn().mockResolvedValue(true),
      getProviders: vi.fn().mockResolvedValue([{ name: 'Mock', active: true }]),
      getTasks: vi
        .fn()
        .mockResolvedValue([
          task('r', 'PROCESSING', 1),
          task('q', 'QUEUED', 1),
          task('w', 'WAITING', 1),
          task('f', 'FAILED', 120),
          task('n', 'NO_PROVIDER', 30),
          task('t', 'TOO_LARGE', 10),
          task('old', 'FAILED', 3000),
          task('done', 'COMPLETED', 1),
        ]),
      getAISessions: vi.fn().mockResolvedValue([]),
      getActivities: vi.fn().mockResolvedValue([]),
      getUsage: vi.fn().mockRejectedValue(new Error('none')),
    } as unknown as NexusClient;
    const bar = new NexusStatusBar(client);
    await bar.update();
    expect(String(statusBarItem.tooltip).split('\n')[0]).toBe(
      '1 running · 2 queued · 1 waiting · 3 need you',
    );
  });
});
