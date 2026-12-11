import { beforeEach, describe, expect, it, vi } from 'vitest';

const h = vi.hoisted(() => ({
  commands: new Map<string, (...a: unknown[]) => unknown>(),
  folders: [{ uri: { fsPath: '/workspace' } }] as Array<{ uri: { fsPath: string } }> | undefined,
  ui: {
    showQuickPick: vi.fn(),
    showInformationMessage: vi.fn(),
    showErrorMessage: vi.fn(),
    showInputBox: vi.fn(),
    showOpenDialog: vi.fn(),
    executeCommand: vi.fn(),
  },
}));

vi.mock('vscode', () => ({
  commands: {
    registerCommand: (id: string, fn: (...a: unknown[]) => unknown) => {
      h.commands.set(id, fn);
      return { dispose() {} };
    },
    executeCommand: h.ui.executeCommand,
  },
  window: {
    showQuickPick: h.ui.showQuickPick,
    showInformationMessage: h.ui.showInformationMessage,
    showErrorMessage: h.ui.showErrorMessage,
    showInputBox: h.ui.showInputBox,
    showOpenDialog: h.ui.showOpenDialog,
  },
  workspace: {
    get workspaceFolders() {
      return h.folders;
    },
  },
  Uri: { file: (p: string) => ({ fsPath: p }) },
}));
import type { NexusClient } from '../nexusClient';
import type { NexusStatusBar } from '../statusBar';
import { registerCancelTaskCommand, registerStatusBarActionCommand } from './taskCommands';

vi.mock('../taskQueueProvider', () => ({
  TaskItem: class {
    constructor(public task: { id: string }) {}
  },
}));

const call = (id: string, ...args: unknown[]) => h.commands.get(id)!(...args);

const client = { getTasks: vi.fn(), cancelTask: vi.fn() };
const statusBar = { update: vi.fn() };
const onChanged = vi.fn();

function register(): void {
  const ctx = { subscriptions: [] } as never;
  registerCancelTaskCommand(ctx, () => client as unknown as NexusClient, onChanged);
  registerStatusBarActionCommand(ctx, () => statusBar as unknown as NexusStatusBar);
}

beforeEach(() => {
  h.commands.clear();
  h.folders = [{ uri: { fsPath: '/workspace' } }];
  Object.values(h.ui).forEach((f) => f.mockReset());
  h.ui.executeCommand.mockResolvedValue(undefined);
});
beforeEach(() => {
  onChanged.mockReset();
  statusBar.update.mockReset();
  client.getTasks.mockReset().mockResolvedValue([]);
  client.cancelTask.mockReset().mockResolvedValue(undefined);
});

describe('nexus.cancelTask', () => {
  it('cancels the task of a tree item directly', async () => {
    register();
    const { TaskItem } = await import('../taskQueueProvider');
    await call('nexus.cancelTask', new TaskItem({ id: 'abcdef1234' } as never));
    expect(client.cancelTask).toHaveBeenCalledWith('abcdef1234');
    expect(onChanged).toHaveBeenCalled();
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith('Nexus: Task abcdef12… cancelled');
  });

  it('reports a failed cancel', async () => {
    register();
    client.cancelTask.mockRejectedValueOnce(new Error('too late')).mockRejectedValueOnce('weird');
    const { TaskItem } = await import('../taskQueueProvider');
    await call('nexus.cancelTask', new TaskItem({ id: 'abcdef1234' } as never));
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith(
      'Nexus: Failed to cancel task — too late',
    );
    await call('nexus.cancelTask', new TaskItem({ id: 'abcdef1234' } as never));
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Nexus: Failed to cancel task — weird');
  });

  it('from the palette, offers queued and processing tasks only', async () => {
    register();
    const t = (id: string, status: string, instruction = 'do') => ({ id, status, instruction });
    client.getTasks.mockResolvedValue([
      t('aaaa-bbbb-cccc', 'QUEUED'),
      t('dddd', 'PROCESSING', 'y'.repeat(60)),
      t('eeee', 'COMPLETED'),
    ]);
    h.ui.showQuickPick.mockImplementation(async (items: Array<{ taskId: string }>) => items[1]);
    await call('nexus.cancelTask');
    const offered = h.ui.showQuickPick.mock.calls[0][0] as Array<{
      label: string;
      description: string;
    }>;
    expect(offered).toHaveLength(2);
    expect(offered[0].label).toBe('#aaaabbbb — do');
    expect(offered[1].label).toBe(`#dddd — ${'y'.repeat(40)}…`);
    expect(client.cancelTask).toHaveBeenCalledWith('dddd');
  });

  it('says so when nothing can be cancelled, when the picker is dismissed, and when the queue cannot be read', async () => {
    register();
    await call('nexus.cancelTask');
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith('Nexus: No cancellable tasks');

    client.getTasks.mockResolvedValue([{ id: 'a', status: 'QUEUED', instruction: 'x' }]);
    h.ui.showQuickPick.mockResolvedValue(undefined);
    await call('nexus.cancelTask');
    expect(client.cancelTask).not.toHaveBeenCalled();

    client.getTasks.mockRejectedValueOnce(new Error('down')).mockRejectedValueOnce('weird');
    await call('nexus.cancelTask');
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Nexus: Failed to fetch tasks — down');
    await call('nexus.cancelTask');
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Nexus: Failed to fetch tasks — weird');
  });
});

describe('nexus.statusBarAction', () => {
  it('lists the actions and runs the chosen command', async () => {
    register();
    h.ui.showQuickPick.mockImplementation(async (items: Array<{ action: string }>) =>
      items.find((i) => i.action === 'nexus.viewQueue'),
    );
    await call('nexus.statusBarAction');
    expect((h.ui.showQuickPick.mock.calls[0][0] as unknown[]).length).toBe(10);
    expect(h.ui.executeCommand).toHaveBeenCalledWith('nexus.viewQueue');
  });

  it('refreshes the status bar itself for the refresh action, and does nothing when dismissed', async () => {
    register();
    const update = statusBar.update;
    update.mockClear();
    h.ui.showQuickPick.mockImplementation(async (items: Array<{ action: string }>) =>
      items.find((i) => i.action === 'nexus.statusBarRefresh'),
    );
    await call('nexus.statusBarAction');
    expect(update).toHaveBeenCalled();
    expect(h.ui.executeCommand).not.toHaveBeenCalled();
    h.ui.showQuickPick.mockResolvedValue(undefined);
    await call('nexus.statusBarAction');
    expect(h.ui.executeCommand).not.toHaveBeenCalled();
  });
});
