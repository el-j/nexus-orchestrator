import { beforeEach, describe, expect, it, vi } from 'vitest';

const ui = vi.hoisted(() => ({
  info: vi.fn(),
  warn: vi.fn(),
  error: vi.fn(),
}));
vi.mock('vscode', () => ({
  window: {
    showInformationMessage: ui.info,
    showWarningMessage: ui.warn,
    showErrorMessage: ui.error,
  },
}));
import type { NexusClient, DaemonCapabilities } from '../nexusClient';
import { showCapabilitiesCommand } from './capabilities';

const report = (over: Partial<DaemonCapabilities> = {}): DaemonCapabilities => ({
  service: 'nexusOrchestrator',
  build: { version: '0.16.0', commit: 'abc', buildDate: 'today' },
  apiVersion: '1.0.0',
  auth: { active: 'bearer', modes: ['none', 'bearer'] },
  capabilities: [
    { name: 'event-replay', supported: true, detail: 'replay' },
    { name: 'per-client-identity', supported: false, detail: 'not implemented' },
  ],
  ...over,
});
const clientReturning = (r: DaemonCapabilities | Error) =>
  ({
    getCapabilities: vi.fn(() => (r instanceof Error ? Promise.reject(r) : Promise.resolve(r))),
  }) as unknown as NexusClient;

beforeEach(() => {
  ui.info.mockReset();
  ui.warn.mockReset();
  ui.error.mockReset();
});

describe('showCapabilitiesCommand', () => {
  it('lists what the daemon supports and what it does not', async () => {
    await showCapabilitiesCommand(clientReturning(report()));
    const text = ui.info.mock.calls[0][0] as string;
    expect(text).toContain('Nexus 0.16.0 (contract 1.0.0, token required)');
    expect(text).toContain('✓ event-replay — replay');
    expect(text).toContain('✗ per-client-identity — not implemented');
    expect(ui.warn).not.toHaveBeenCalled();
  });

  it('says no token is needed for an open daemon', async () => {
    await showCapabilitiesCommand(
      clientReturning(report({ auth: { active: 'none', modes: ['none'] } })),
    );
    expect(ui.info.mock.calls[0][0]).toContain('no token');
  });

  it('warns when the extension cannot use the daemon', async () => {
    await showCapabilitiesCommand(
      clientReturning(
        report({
          compatibility: { clientContract: '1.0.0', compatible: false, reason: 'major 2' },
        }),
      ),
    );
    expect(ui.warn.mock.calls[0][0]).toContain('major 2');
    expect(ui.info).toHaveBeenCalled();
  });

  it('uses a generic reason when the daemon gives none', async () => {
    await showCapabilitiesCommand(
      clientReturning(report({ compatibility: { clientContract: '1.0.0', compatible: false } })),
    );
    expect(ui.warn.mock.calls[0][0]).toContain('incompatible contract version');
  });

  it('reports a failure to ask', async () => {
    await showCapabilitiesCommand(clientReturning(new Error('offline')));
    expect(ui.error.mock.calls[0][0]).toContain('offline');
    await showCapabilitiesCommand({
      getCapabilities: () => Promise.reject('plain'),
    } as unknown as NexusClient);
    expect(ui.error.mock.calls[1][0]).toContain('plain');
  });
});
