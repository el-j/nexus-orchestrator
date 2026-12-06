/**
 * brainCommands.ts — the `nexus.brain.*` commands: ingest, status, init and search of the project brain.
 */

import * as vscode from 'vscode';
import type { NexusClient } from '../nexusClient';
import { errorText } from '../errorText';

/**
 * Registers the four brain commands.
 * @param context - the extension context that owns the disposables
 * @param getClient - returns the shared daemon client
 * @param onChanged - called after an ingest so the views refresh
 */
export function registerBrainCommands(
  context: vscode.ExtensionContext,
  getClient: () => NexusClient,
  onChanged: () => void,
): void {
  // ── nexus.brain.ingest ───────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.brain.ingest', async (projectPath?: string) => {
      const path = projectPath ?? vscode.workspace.workspaceFolders?.[0]?.uri.fsPath;
      if (!path) {
        vscode.window.showErrorMessage('Nexus Brain: No workspace folder found.');
        return;
      }
      const fileUris = await vscode.window.showOpenDialog({
        canSelectMany: false,
        canSelectFiles: true,
        canSelectFolders: false,
        filters: { Markdown: ['md'], 'All Files': ['*'] },
        openLabel: 'Ingest into Nexus Brain',
        defaultUri: vscode.Uri.file(path),
      });
      if (!fileUris || fileUris.length === 0) return;
      const filePath = fileUris[0].fsPath;
      try {
        const count = await getClient().ingestKnowledge(path, filePath);
        vscode.window.showInformationMessage(
          `Nexus Brain: Ingested ${count} sections from ${filePath}`,
        );
        onChanged();
      } catch (err) {
        const msg = err instanceof Error ? err.message : String(err);
        vscode.window.showErrorMessage(`Nexus Brain: Ingest failed — ${msg}`);
      }
    }),
  );

  // ── nexus.brain.status ───────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.brain.status', async (projectPath?: string) => {
      const path =
        projectPath ??
        (await vscode.window.showInputBox({
          prompt: 'Project path',
          value: vscode.workspace.workspaceFolders?.[0]?.uri.fsPath ?? '',
        }));
      if (!path) return;
      try {
        const status = await getClient().getBrainStatus(path);
        vscode.window.showInformationMessage(
          `Brain: ${status.entryCount} entries, ${status.totalTokens} tokens`,
        );
      } catch (e) {
        vscode.window.showErrorMessage(`Brain status failed: ${errorText(e)}`);
      }
    }),
  );

  // ── nexus.brain.init ─────────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.brain.init', async (projectPath?: string) => {
      const path =
        projectPath ?? (await vscode.window.showInputBox({ prompt: 'Project path to initialize' }));
      if (!path) return;
      try {
        const status = await getClient().initProject(path);
        vscode.window.showInformationMessage(
          `Brain initialized: ${status.entryCount} entries ingested`,
        );
      } catch (e) {
        vscode.window.showErrorMessage(`Brain init failed: ${errorText(e)}`);
      }
    }),
  );

  // ── nexus.brain.search ───────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.brain.search', async () => {
      const projectPath = vscode.workspace.workspaceFolders?.[0]?.uri.fsPath;
      if (!projectPath) {
        vscode.window.showErrorMessage('No workspace folder open');
        return;
      }
      const query = await vscode.window.showInputBox({ prompt: 'Search query' });
      if (!query) return;
      try {
        const results = await getClient().searchKnowledge(projectPath, query, 10);
        if (results.length === 0) {
          vscode.window.showInformationMessage('No results found');
          return;
        }
        const items = results.map((r) => ({
          label: r.topic,
          description: r.content.substring(0, 80),
        }));
        await vscode.window.showQuickPick(items, {
          placeHolder: `${results.length} results for "${query}"`,
        });
      } catch (e) {
        vscode.window.showErrorMessage(`Brain search failed: ${errorText(e)}`);
      }
    }),
  );
}
