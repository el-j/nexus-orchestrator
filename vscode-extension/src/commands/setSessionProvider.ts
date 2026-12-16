/**
 * setSessionProvider.ts — Choose which provider and model do the work of an agent session.
 *
 * The choice is stored by the daemon: a task of the session that names no provider runs on it.
 */

import * as vscode from 'vscode';
import type { NexusClient, AISession } from '../nexusClient';
import { AISessionItem } from '../aiSessionsTreeProvider';
import { pickProviderModel } from './selectProvider';

/** Command: pick a provider and model for a session (the one clicked in the AI Sessions view). */
export async function setSessionProviderCommand(
  client: NexusClient,
  item?: AISessionItem | AISession,
): Promise<void> {
  const session = item instanceof AISessionItem ? item.session : item;
  if (!session) {
    vscode.window.showErrorMessage('Nexus: choose a session in the AI Sessions view first.');
    return;
  }
  const chosen = await pickProviderModel(
    client,
    `Nexus: Provider for ${session.agentName}`,
    'Select the provider / model that does this session’s work',
  );
  if (!chosen) {
    return;
  }
  try {
    await client.setSessionPreference(session.id, chosen.providerName, chosen.modelName);
  } catch (err) {
    const msg = err instanceof Error ? err.message : String(err);
    vscode.window.showErrorMessage(`Nexus: could not set the provider — ${msg}`);
    return;
  }
  const name = chosen.providerName ? `${chosen.providerName} / ${chosen.modelName}` : 'Auto';
  vscode.window.showInformationMessage(`${session.agentName} now uses: ${name}`);
  await vscode.commands.executeCommand('nexus.refreshAISessions');
}
