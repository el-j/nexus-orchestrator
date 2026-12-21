/**
 * selectProvider.ts — Quick-pick command to choose a default provider / model.
 *
 * Saves the selection to workspace config nexus.defaultProvider / nexus.defaultModel.
 */

import * as vscode from 'vscode';
import { NexusClient } from '../nexusClient';
import { coolingNote, quotaNote } from '../providerLimits';

interface ProviderPickItem extends vscode.QuickPickItem {
  providerName: string;
  modelName: string;
}

/** A provider and model chosen in the quick pick; both empty means Auto. */
export interface ProviderChoice {
  providerName: string;
  modelName: string;
}

/**
 * Quick pick over Auto and every model of every active provider. Resolves to the choice, or undefined
 * when the daemon cannot be reached, no provider is active, or the pick is dismissed (the first two show
 * an error).
 */
export async function pickProviderModel(
  client: NexusClient,
  title: string,
  placeHolder: string,
): Promise<ProviderChoice | undefined> {
  let providers;
  try {
    providers = await client.getProviders();
  } catch {
    vscode.window.showErrorMessage('Nexus: Could not reach daemon. Check your daemon URL setting.');
    return undefined;
  }

  const active = providers.filter((p) => p.active);

  if (active.length === 0) {
    vscode.window.showErrorMessage('No active providers. Check your Nexus daemon.');
    return undefined;
  }

  const items: ProviderPickItem[] = [
    {
      label: '$(zap) Auto (let Nexus choose)',
      description: 'Use whatever provider/model is available',
      providerName: '',
      modelName: '',
    },
  ];

  for (const p of active) {
    const models = p.models && p.models.length > 0 ? p.models : [p.activeModel ?? 'default'];
    for (const m of models) {
      items.push({
        label: `${p.name} / ${m}`,
        description: p.name,
        // A provider at a limit stays selectable (a task pinned to it waits), but says why it may be skipped.
        detail: coolingNote(p) ?? quotaNote(p),
        providerName: p.name,
        modelName: m,
      });
    }
  }

  return vscode.window.showQuickPick(items, { placeHolder, title });
}

/** Command: choose the provider (and model) new tasks are routed to. */
export async function selectProviderCommand(client: NexusClient): Promise<void> {
  const chosen = await pickProviderModel(
    client,
    'Nexus: Select Provider / Model',
    'Select default provider / model',
  );
  if (!chosen) {
    return;
  }

  const cfg = vscode.workspace.getConfiguration('nexus');
  try {
    await cfg.update('defaultProvider', chosen.providerName, vscode.ConfigurationTarget.Workspace);
    await cfg.update('defaultModel', chosen.modelName, vscode.ConfigurationTarget.Workspace);
  } catch (err) {
    // Workspace settings cannot be written when no folder is open.
    const msg = err instanceof Error ? err.message : String(err);
    vscode.window.showErrorMessage(`Nexus: could not save the default provider — ${msg}`);
    return;
  }

  const displayName = chosen.providerName ? `${chosen.providerName} / ${chosen.modelName}` : 'Auto';
  vscode.window.showInformationMessage(`Default provider set to: ${displayName}`);
}
