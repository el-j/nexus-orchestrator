/**
 * submitTask.ts — Implementation of the `nexus.submitTask` command (TASK-133).
 */

import * as path from 'path';
import * as vscode from 'vscode';
import { NexusClient, TaskStatus } from '../nexusClient';
import { collectSubmissionDraft, confirmDraft, shortTaskId } from './submitDraft';
import { logNexusActivity, rememberQueuedTask, showNexusActivityLog } from '../activityLog';

const TERMINAL_STATUSES: ReadonlySet<TaskStatus> = new Set<TaskStatus>([
  'COMPLETED',
  'FAILED',
  'CANCELLED',
  'TOO_LARGE',
  'NO_PROVIDER',
]);

const POLL_INTERVAL_MS = 2_000;
const POLL_TIMEOUT_MS = 5 * 60 * 1_000; // 5 minutes

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

function isDaemonUnreachable(err: unknown): boolean {
  if (err instanceof TypeError) return true;
  const msg = err instanceof Error ? err.message : String(err);
  return (
    msg.includes('ECONNREFUSED') ||
    msg.includes('fetch failed') ||
    msg.includes('Failed to fetch') ||
    msg.includes('no response from') // NexusClient request timeout
  );
}

async function runSubmissionFlow(
  client: NexusClient,
  daemonUrl: string,
  mode: 'manual' | 'current-context',
): Promise<void> {
  const draft = await collectSubmissionDraft(client, mode);
  if (!draft) {
    return;
  }

  if (!(await confirmDraft(draft))) {
    return;
  }

  logNexusActivity(
    'queue',
    `${mode === 'current-context' ? 'explicit queue' : 'manual task'} requested: target=${draft.targetFile || '—'}, context=${draft.contextFiles.length}, route=${draft.routeLabel}`,
  );

  // 6. Submit the task
  let taskId: string;
  try {
    const task = await client.submitTask({
      instruction: draft.instruction,
      projectPath: draft.projectPath,
      targetFile: draft.targetFile,
      providerHint: draft.providerHint,
      modelId: draft.modelId,
      contextFiles: draft.contextFiles,
    });
    taskId = task.id;
    rememberQueuedTask(taskId);
    logNexusActivity('queue', `submitted from vscode command: #${shortTaskId(taskId)}`);
  } catch (err) {
    if (isDaemonUnreachable(err)) {
      vscode.window.showErrorMessage(
        `Nexus daemon is not running at ${daemonUrl}. Start it with 'nexus-daemon' or the desktop app.`,
      );
      logNexusActivity('queue', `submission failed: daemon unreachable at ${daemonUrl}`);
    } else {
      const msg = err instanceof Error ? err.message : String(err);
      vscode.window.showErrorMessage(`Nexus: failed to submit task — ${msg}`);
      logNexusActivity('queue', `submission failed: ${msg}`);
    }
    return;
  }

  // 7–11. Progress notification with polling loop
  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Nexus: Task submitted…',
      cancellable: true,
    },
    async (progress, token) => {
      let userCancelled = false;
      let lastStatus: TaskStatus | undefined;

      token.onCancellationRequested(async () => {
        userCancelled = true;
        try {
          await client.cancelTask(taskId);
          logNexusActivity('queue', `task #${shortTaskId(taskId)} cancelled from VS Code`);
        } catch {
          // best-effort cancel — ignore errors
        }
      });

      const start = Date.now();

      while (true) {
        // 8. Timeout guard
        if (Date.now() - start > POLL_TIMEOUT_MS) {
          vscode.window.showWarningMessage('Nexus: task polling timed out after 5 minutes');
          return;
        }

        if (userCancelled) {
          vscode.window.showInformationMessage('Nexus: Task cancelled');
          return;
        }

        await sleep(POLL_INTERVAL_MS);

        // Re-check after sleeping (cancellation may have fired during sleep)
        if (userCancelled) {
          vscode.window.showInformationMessage('Nexus: Task cancelled');
          return;
        }

        let task;
        try {
          task = await client.getTask(taskId);
        } catch {
          // transient network error — keep polling
          continue;
        }

        progress.report({ message: task.status });
        if (task.status !== lastStatus) {
          lastStatus = task.status;
          logNexusActivity('queue', `task #${shortTaskId(taskId)} -> ${task.status}`);
        }

        if (!TERMINAL_STATUSES.has(task.status)) {
          continue;
        }

        // Terminal state reached
        switch (task.status) {
          case 'COMPLETED': {
            // 9. Show info + "Open File" action
            const absTarget = path.isAbsolute(task.targetFile)
              ? task.targetFile
              : path.join(task.projectPath, task.targetFile);
            const action = await vscode.window.showInformationMessage(
              `Nexus: task #${shortTaskId(task.id)} completed`,
              'Open Queue',
              'Open File',
              'Show Activity Log',
            );
            if (action === 'Open Queue') {
              await vscode.commands.executeCommand('nexus.viewQueue');
            }
            if (action === 'Open File') {
              await vscode.window.showTextDocument(vscode.Uri.file(absTarget));
            }
            if (action === 'Show Activity Log') {
              showNexusActivityLog();
            }
            break;
          }
          case 'FAILED':
            // 10. Error notification
            vscode.window.showErrorMessage(
              `Nexus: task failed — ${task.logs ?? 'no details available'}`,
            );
            logNexusActivity(
              'queue',
              `task #${shortTaskId(task.id)} failed: ${task.logs ?? 'no details available'}`,
            );
            break;
          case 'TOO_LARGE':
            vscode.window.showErrorMessage(
              'Nexus: task rejected — input too large for the selected model',
            );
            logNexusActivity('queue', `task #${shortTaskId(task.id)} rejected as TOO_LARGE`);
            break;
          case 'NO_PROVIDER':
            vscode.window.showErrorMessage(
              'Nexus: task failed — no LLM provider is currently available',
            );
            logNexusActivity('queue', `task #${shortTaskId(task.id)} failed: no provider`);
            break;
          case 'CANCELLED':
            // 11. Cancelled externally (e.g. from daemon/CLI)
            vscode.window.showInformationMessage('Nexus: Task cancelled');
            logNexusActivity('queue', `task #${shortTaskId(task.id)} cancelled externally`);
            break;
        }
        return;
      }
    },
  );
}

/** Command: submit a task prefilled from the active editor's file and selection. */
export async function sendCurrentContextCommand(
  client: NexusClient,
  daemonUrl: string,
): Promise<void> {
  await runSubmissionFlow(client, daemonUrl, 'current-context');
}

/** Command: submit a task from an instruction typed or picked in the window. */
export async function submitTaskCommand(client: NexusClient, daemonUrl: string): Promise<void> {
  await runSubmissionFlow(client, daemonUrl, 'manual');
}
