/**
 * commands/capabilities.ts — "Nexus: Show Daemon Capabilities": which daemon this is, whether this
 * extension can use it, and what it can and cannot do.
 */

import * as vscode from 'vscode';
import type { NexusClient } from '../nexusClient';

/** Command: report the daemon's version, auth mode and capabilities, and warn when it does not fit. */
export async function showCapabilitiesCommand(client: NexusClient): Promise<void> {
  try {
    const c = await client.getCapabilities();
    if (c.compatibility && !c.compatibility.compatible) {
      vscode.window.showWarningMessage(
        `Nexus: this extension cannot use this daemon — ${c.compatibility.reason ?? 'incompatible contract version'}`,
      );
    }
    const lines = [
      `Nexus ${c.build.version} (contract ${c.apiVersion}, ${c.auth.active === 'bearer' ? 'token required' : 'no token'})`,
      ...c.capabilities.map((x) => `${x.supported ? '✓' : '✗'} ${x.name} — ${x.detail}`),
    ];
    vscode.window.showInformationMessage(lines.join('\n'));
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err);
    vscode.window.showErrorMessage(`Nexus: Failed to read the daemon's capabilities — ${msg}`);
  }
}
