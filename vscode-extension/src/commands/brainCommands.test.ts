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
import { registerBrainCommands } from './brainCommands';

const call = (id: string, ...args: unknown[]) => h.commands.get(id)!(...args);

const client = {
  ingestKnowledge: vi.fn(),
  getBrainStatus: vi.fn(),
  initProject: vi.fn(),
  searchKnowledge: vi.fn(),
};
const onChanged = vi.fn();

function register(): void {
  registerBrainCommands(
    { subscriptions: [] } as never,
    () => client as unknown as NexusClient,
    onChanged,
  );
}

beforeEach(() => {
  h.commands.clear();
  h.folders = [{ uri: { fsPath: '/workspace' } }];
  Object.values(h.ui).forEach((f) => f.mockReset());
  h.ui.executeCommand.mockResolvedValue(undefined);
});
beforeEach(() => {
  onChanged.mockReset();
  client.ingestKnowledge.mockReset().mockResolvedValue(3);
  client.getBrainStatus.mockReset().mockResolvedValue({ entryCount: 5, totalTokens: 99 });
  client.initProject.mockReset().mockResolvedValue({ entryCount: 7 });
  client.searchKnowledge.mockReset().mockResolvedValue([]);
});

describe('brain commands', () => {
  it('ingest asks for a file inside the project and reports the count', async () => {
    register();
    h.ui.showOpenDialog.mockResolvedValue([{ fsPath: '/workspace/CLAUDE.md' }]);
    await call('nexus.brain.ingest');
    expect(client.ingestKnowledge).toHaveBeenCalledWith('/workspace', '/workspace/CLAUDE.md');
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith(
      'Nexus Brain: Ingested 3 sections from /workspace/CLAUDE.md',
    );
    expect(onChanged).toHaveBeenCalled();
    await call('nexus.brain.ingest', '/explicit');
    expect(client.ingestKnowledge).toHaveBeenLastCalledWith('/explicit', '/workspace/CLAUDE.md');
  });

  it('ingest needs a folder, a chosen file, and reports failures', async () => {
    register();
    h.folders = undefined;
    await call('nexus.brain.ingest');
    expect(h.ui.showErrorMessage).toHaveBeenCalledWith('Nexus Brain: No workspace folder found.');
    h.folders = [{ uri: { fsPath: '/workspace' } }];
    h.ui.showOpenDialog.mockResolvedValueOnce(undefined).mockResolvedValueOnce([]);
    await call('nexus.brain.ingest');
    await call('nexus.brain.ingest');
    expect(client.ingestKnowledge).not.toHaveBeenCalled();
    h.ui.showOpenDialog.mockResolvedValue([{ fsPath: '/f.md' }]);
    client.ingestKnowledge.mockRejectedValueOnce(new Error('bad')).mockRejectedValueOnce('weird');
    await call('nexus.brain.ingest');
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Nexus Brain: Ingest failed — bad');
    await call('nexus.brain.ingest');
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Nexus Brain: Ingest failed — weird');
  });

  it('status prompts for a path (defaulting to the workspace) and shows the counts', async () => {
    register();
    h.ui.showInputBox.mockResolvedValue('/p');
    await call('nexus.brain.status');
    expect(h.ui.showInputBox).toHaveBeenCalledWith({ prompt: 'Project path', value: '/workspace' });
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith('Brain: 5 entries, 99 tokens');
    await call('nexus.brain.status', '/given');
    expect(client.getBrainStatus).toHaveBeenLastCalledWith('/given');
    h.folders = undefined;
    await call('nexus.brain.status');
    expect(h.ui.showInputBox).toHaveBeenLastCalledWith({ prompt: 'Project path', value: '' });
  });

  it('status does nothing without a path and reports failures', async () => {
    register();
    h.ui.showInputBox.mockResolvedValue(undefined);
    await call('nexus.brain.status');
    expect(client.getBrainStatus).not.toHaveBeenCalled();
    client.getBrainStatus.mockRejectedValue(new Error('down'));
    await call('nexus.brain.status', '/p');
    expect(h.ui.showErrorMessage).toHaveBeenCalledWith('Brain status failed: down');
  });

  it('init prompts for a path, initialises and reports, or fails cleanly', async () => {
    register();
    h.ui.showInputBox.mockResolvedValue('/p');
    await call('nexus.brain.init');
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith(
      'Brain initialized: 7 entries ingested',
    );
    await call('nexus.brain.init', '/given');
    expect(client.initProject).toHaveBeenLastCalledWith('/given');
    h.ui.showInputBox.mockResolvedValue(undefined);
    client.initProject.mockClear();
    await call('nexus.brain.init');
    expect(client.initProject).not.toHaveBeenCalled();
    client.initProject.mockRejectedValue(new Error('nope'));
    await call('nexus.brain.init', '/p');
    expect(h.ui.showErrorMessage).toHaveBeenCalledWith('Brain init failed: nope');
  });

  it('search needs a folder and a query, then lists the results', async () => {
    register();
    h.folders = undefined;
    await call('nexus.brain.search');
    expect(h.ui.showErrorMessage).toHaveBeenCalledWith('No workspace folder open');
    h.folders = [{ uri: { fsPath: '/workspace' } }];
    h.ui.showInputBox.mockResolvedValue(undefined);
    await call('nexus.brain.search');
    expect(client.searchKnowledge).not.toHaveBeenCalled();

    h.ui.showInputBox.mockResolvedValue('auth');
    await call('nexus.brain.search');
    expect(h.ui.showInformationMessage).toHaveBeenCalledWith('No results found');
    client.searchKnowledge.mockResolvedValue([{ topic: 'Auth', content: 'c'.repeat(100) }]);
    await call('nexus.brain.search');
    expect(client.searchKnowledge).toHaveBeenLastCalledWith('/workspace', 'auth', 10);
    expect(h.ui.showQuickPick).toHaveBeenCalledWith(
      [{ label: 'Auth', description: 'c'.repeat(80) }],
      { placeHolder: '1 results for "auth"' },
    );
    client.searchKnowledge.mockRejectedValue(new Error('down'));
    await call('nexus.brain.search');
    expect(h.ui.showErrorMessage).toHaveBeenLastCalledWith('Brain search failed: down');
  });
});
