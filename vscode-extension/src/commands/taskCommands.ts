/**
 * taskCommands.ts — the `nexus.cancelTask` and `nexus.statusBarAction` commands.
 */

import * as vscode from 'vscode';
import type { NexusClient, Task } from '../nexusClient';
import type { NexusStatusBar } from '../statusBar';
import { TaskItem } from '../taskQueueProvider';

/**
 * Registers `nexus.cancelTask`: cancels the task chosen in the tree, or one picked from the queue.
 * @param context - the extension context that owns the disposables
 * @param getClient - returns the shared daemon client
 * @param onCancelled - called after a cancel so the queue view refreshes
 */
export function registerCancelTaskCommand(
  context: vscode.ExtensionContext,
  getClient: () => NexusClient,
  onCancelled: () => void,
): void {
  // ── nexus.cancelTask ────────────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.cancelTask', async (item?: TaskItem) => {
      let taskId: string;
      if (item instanceof TaskItem) {
        taskId = item.task.id;
      } else {
        let tasks: Task[];
        try {
          tasks = await getClient().getTasks();
        } catch (err) {
          const msg = err instanceof Error ? err.message : String(err);
          vscode.window.showErrorMessage(`Nexus: Failed to fetch tasks — ${msg}`);
          return;
        }
        const cancellable = tasks.filter((t) => t.status === 'QUEUED' || t.status === 'PROCESSING');
        if (cancellable.length === 0) {
          vscode.window.showInformationMessage('Nexus: No cancellable tasks');
          return;
        }
        const picked = await vscode.window.showQuickPick(
          cancellable.map((t) => ({
            label: `#${t.id.replace(/-/g, '').slice(0, 8)} — ${t.instruction.length > 40 ? t.instruction.slice(0, 40) + '…' : t.instruction}`,
            description: t.status,
            taskId: t.id,
          })),
          { placeHolder: 'Select task to cancel' },
        );
        if (!picked) {
          return;
        }
        taskId = picked.taskId;
      }
      try {
        await getClient().cancelTask(taskId);
        onCancelled();
        vscode.window.showInformationMessage(`Nexus: Task ${taskId.slice(0, 8)}… cancelled`);
      } catch (err) {
        const msg = err instanceof Error ? err.message : String(err);
        vscode.window.showErrorMessage(`Nexus: Failed to cancel task — ${msg}`);
      }
    }),
  );
}

/**
 * Registers `nexus.statusBarAction`: the quick-pick menu behind the status bar item.
 * @param context - the extension context that owns the disposables
 * @param getStatusBar - returns the status bar so its "refresh" entry can update it
 */
export function registerStatusBarActionCommand(
  context: vscode.ExtensionContext,
  getStatusBar: () => NexusStatusBar,
): void {
  // ── nexus.statusBarAction ───────────────────────────────────────────────────
  context.subscriptions.push(
    vscode.commands.registerCommand('nexus.statusBarAction', async () => {
      interface ActionItem extends vscode.QuickPickItem {
        action: string;
      }
      const items: ActionItem[] = [
        { label: '$(arrow-up) Send Current Context to Queue', action: 'nexus.sendCurrentContext' },
        { label: '$(edit) Compose Manual Task', action: 'nexus.submitTask' },
        { label: '$(list-unordered) View Queue', action: 'nexus.viewQueue' },
        { label: '$(output) Show Activity Log', action: 'nexus.showActivityLog' },
        { label: '$(server) Select Provider / Model', action: 'nexus.selectProvider' },
        { label: '$(database) Get Brain Status', action: 'nexus.brain.status' },
        { label: '$(search) Search Project Brain', action: 'nexus.brain.search' },
        { label: '$(cloud-upload) Ingest Knowledge into Brain', action: 'nexus.brain.ingest' },
        { label: '$(rocket) Initialize Project Brain', action: 'nexus.brain.init' },
        { label: '$(refresh) Refresh Providers', action: 'nexus.statusBarRefresh' },
      ];
      const chosen = await vscode.window.showQuickPick(items, {
        placeHolder: 'Nexus actions',
        title: 'Nexus Orchestrator',
      });
      if (!chosen) {
        return;
      }
      if (chosen.action === 'nexus.statusBarRefresh') {
        await getStatusBar().update();
      } else {
        await vscode.commands.executeCommand(chosen.action);
      }
    }),
  );
}
