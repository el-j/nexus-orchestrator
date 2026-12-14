import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { AISession, NexusClient } from '../nexusClient';

const v = vi.hoisted(() => ({
  showQuickPick: vi.fn(),
  showInformationMessage: vi.fn(),
  showErrorMessage: vi.fn(),
  executeCommand: vi.fn(),
}));
vi.mock('vscode', async () => {
  const fake = (await import('../test/fakeVscode')).createFakeVscode();
  return {
    ...fake,
    window: {
      showQuickPick: v.showQuickPick,
      showInformationMessage: v.showInformationMessage,
      showErrorMessage: v.showErrorMessage,
    },
    commands: { executeCommand: v.executeCommand },
  };
});

import { AISessionItem } from '../aiSessionsTreeProvider';
import { setSessionProviderCommand } from './setSessionProvider';

const session: AISession = {
  id: 's1',
  agentName: 'Copilot',
  source: 'vscode',
  status: 'active',
  lastActivity: 'now',
};
const client = (set = vi.fn().mockResolvedValue(session)) =>
  ({
    getProviders: vi.fn().mockResolvedValue([{ name: 'Ollama', active: true, models: ['qwen'] }]),
    setSessionPreference: set,
  }) as unknown as NexusClient & { setSessionPreference: ReturnType<typeof vi.fn> };

beforeEach(() => Object.values(v).forEach((f) => f.mockReset()));

describe('setSessionProviderCommand', () => {
  it('saves the chosen provider and model for the clicked session and refreshes the view', async () => {
    const c = client();
    v.showQuickPick.mockImplementation((items: { providerName: string }[]) => items[1]);
    await setSessionProviderCommand(c, new AISessionItem(session));
    expect(c.setSessionPreference).toHaveBeenCalledWith('s1', 'Ollama', 'qwen');
    expect(v.showInformationMessage).toHaveBeenCalledWith('Copilot now uses: Ollama / qwen');
    expect(v.executeCommand).toHaveBeenCalledWith('nexus.refreshAISessions');
  });

  it('accepts a plain session, and Auto clears the choice', async () => {
    const c = client();
    v.showQuickPick.mockImplementation((items: unknown[]) => items[0]);
    await setSessionProviderCommand(c, session);
    expect(c.setSessionPreference).toHaveBeenCalledWith('s1', '', '');
    expect(v.showInformationMessage).toHaveBeenCalledWith('Copilot now uses: Auto');
  });

  it('asks for a session when none was clicked', async () => {
    const c = client();
    await setSessionProviderCommand(c);
    expect(v.showErrorMessage).toHaveBeenCalledWith(expect.stringContaining('choose a session'));
    expect(c.setSessionPreference).not.toHaveBeenCalled();
  });

  it('changes nothing when the pick is dismissed', async () => {
    const c = client();
    v.showQuickPick.mockResolvedValue(undefined);
    await setSessionProviderCommand(c, session);
    expect(c.setSessionPreference).not.toHaveBeenCalled();
    expect(v.executeCommand).not.toHaveBeenCalled();
  });

  it('shows the daemon’s refusal and does not refresh', async () => {
    v.showQuickPick.mockImplementation((items: unknown[]) => items[1]);
    await setSessionProviderCommand(
      client(vi.fn().mockRejectedValue(new Error('HTTP 400'))),
      session,
    );
    expect(v.showErrorMessage).toHaveBeenCalledWith('Nexus: could not set the provider — HTTP 400');
    await setSessionProviderCommand(client(vi.fn().mockRejectedValue('plain')), session);
    expect(v.showErrorMessage).toHaveBeenLastCalledWith(
      'Nexus: could not set the provider — plain',
    );
    expect(v.executeCommand).not.toHaveBeenCalled();
  });
});
