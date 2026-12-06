/**
 * submitDraft.ts — collects and confirms a task submission: instruction, target file, context files
 * and the route, through VS Code's quick picks and prompts (part of `nexus.submitTask`).
 */

import * as path from 'path';
import * as vscode from 'vscode';
import { NexusClient, Provider } from '../nexusClient';

interface ProviderPickItem extends vscode.QuickPickItem {
  providerHint?: string;
  modelId?: string;
}

interface ContextPickItem extends vscode.QuickPickItem {
  contextFiles: string[];
}

/** Everything the user chose for one submission, before it is queued. */
export interface SubmissionDraft {
  instruction: string;
  projectPath: string;
  targetFile?: string;
  providerHint?: string;
  modelId?: string;
  contextFiles: string[];
  routeLabel: string;
}

/** The first eight characters of a task id without dashes, as shown to the user. */
export function shortTaskId(taskId: string): string {
  return taskId.replace(/-/g, '').slice(0, 8);
}

function getWorkspaceDefaults(): { providerHint?: string; modelId?: string } {
  const cfg = vscode.workspace.getConfiguration('nexus');
  const providerHint = cfg.get<string>('defaultProvider')?.trim();
  const modelId = cfg.get<string>('defaultModel')?.trim();
  return {
    providerHint: providerHint || undefined,
    modelId: modelId || undefined,
  };
}

function buildProviderItems(
  providers: Provider[],
  defaults: { providerHint?: string; modelId?: string },
): ProviderPickItem[] {
  const items: ProviderPickItem[] = [
    defaults.providerHint || defaults.modelId
      ? {
          label: `Workspace default (${defaults.providerHint ?? 'Auto'}${defaults.modelId ? ` / ${defaults.modelId}` : ''})`,
          description: 'Use the workspace default route',
          providerHint: defaults.providerHint,
          modelId: defaults.modelId,
        }
      : {
          label: 'Auto (let Nexus choose)',
          description: 'Use the default provider and model',
        },
  ];

  if (defaults.providerHint || defaults.modelId) {
    // The first entry is the workspace default, so offer plain Auto as well.
    items.push({
      label: 'Auto (let Nexus choose)',
      description: "Use the daemon's current routing decision",
    });
  }

  for (const p of providers) {
    if (p.models && p.models.length > 0) {
      for (const m of p.models) {
        items.push({ label: `${p.name} / ${m}`, providerHint: p.name, modelId: m });
      }
    } else {
      items.push({ label: p.name, providerHint: p.name });
    }
  }

  return items;
}

/**
 * Path of filePath relative to wsRoot, or undefined when it lies outside it.
 * Uses path.relative, not a string prefix: "/work/app-other" is not inside "/work/app".
 */
function workspaceRelativePath(wsRoot: string, filePath: string): string | undefined {
  const rel = path.relative(wsRoot, filePath);
  if (rel === '' || rel === '..' || rel.startsWith('..' + path.sep) || path.isAbsolute(rel)) {
    return undefined;
  }
  return rel;
}

function collectWorkspacePaths(
  wsRoot: string,
  editor: vscode.TextEditor | undefined,
): ContextPickItem[] {
  const items: ContextPickItem[] = [];
  const activePath = editor ? workspaceRelativePath(wsRoot, editor.document.uri.fsPath) : undefined;

  if (activePath) {
    items.push({
      label: 'Active file',
      description: activePath,
      contextFiles: [activePath],
      picked: true,
    });
  }

  const modifiedPaths = Array.from(
    new Set(
      vscode.workspace.textDocuments
        .filter((doc) => doc.isDirty && doc.uri.scheme === 'file')
        .map((doc) => workspaceRelativePath(wsRoot, doc.uri.fsPath))
        .filter((value): value is string => Boolean(value)),
    ),
  ).filter((candidate) => candidate !== activePath);

  if (modifiedPaths.length > 0) {
    items.push({
      label: `Modified workspace files (${modifiedPaths.length})`,
      description: modifiedPaths.join(', '),
      contextFiles: modifiedPaths,
    });
  }

  const openEditorPaths = Array.from(
    new Set(
      vscode.workspace.textDocuments
        .filter((doc) => !doc.isUntitled && doc.uri.scheme === 'file')
        .map((doc) => workspaceRelativePath(wsRoot, doc.uri.fsPath))
        .filter((value): value is string => Boolean(value)),
    ),
  ).filter((candidate) => candidate !== activePath && !modifiedPaths.includes(candidate));

  if (openEditorPaths.length > 0) {
    items.push({
      label: `Open editors (${openEditorPaths.length})`,
      description: openEditorPaths.join(', '),
      contextFiles: openEditorPaths,
    });
  }

  return items;
}

async function pickContextFiles(
  wsRoot: string,
  editor: vscode.TextEditor | undefined,
): Promise<string[] | undefined> {
  const items = collectWorkspacePaths(wsRoot, editor);
  if (items.length === 0) {
    return [];
  }

  const picked = await vscode.window.showQuickPick(items, {
    canPickMany: true,
    ignoreFocusOut: true,
    title: 'Nexus: Choose Context To Queue',
    placeHolder: 'Select the workspace files Nexus should use as context',
  });
  if (!picked) {
    return undefined;
  }

  return Array.from(new Set(picked.flatMap((item) => item.contextFiles)));
}

async function promptForTargetFile(
  wsRoot: string,
  editor: vscode.TextEditor | undefined,
): Promise<string | undefined> {
  if (editor) {
    const relative = workspaceRelativePath(wsRoot, editor.document.uri.fsPath);
    if (relative) {
      return relative;
    }
  }

  return vscode.window.showInputBox({
    prompt: 'Target file path (relative to project root)',
    ignoreFocusOut: true,
  });
}

async function selectRoute(client: NexusClient): Promise<ProviderPickItem | undefined> {
  let providers: Provider[] = [];
  try {
    providers = await client.getProviders();
  } catch {
    // non-fatal — fall through with workspace defaults and auto route
  }

  return vscode.window.showQuickPick(buildProviderItems(providers, getWorkspaceDefaults()), {
    placeHolder: 'Select provider and model',
    ignoreFocusOut: true,
  });
}

/**
 * Asks for the instruction, target file, context files and route.
 * @returns the draft, or undefined when the user dismissed any prompt
 */
export async function collectSubmissionDraft(
  client: NexusClient,
  mode: 'manual' | 'current-context',
): Promise<SubmissionDraft | undefined> {
  const editor = vscode.window.activeTextEditor;
  const instruction = await vscode.window.showInputBox({
    prompt: 'Task instruction',
    placeHolder:
      mode === 'current-context'
        ? 'Describe what Nexus should change; context is selected next'
        : 'Describe the task to queue',
    ignoreFocusOut: true,
    validateInput: (value) => (value.trim() ? undefined : 'An instruction is required'),
  });
  if (instruction === undefined) {
    return undefined;
  }

  const workspaceFolders = vscode.workspace.workspaceFolders;
  if (!workspaceFolders || workspaceFolders.length === 0) {
    vscode.window.showErrorMessage('Open a folder to submit a task');
    return undefined;
  }

  const wsRoot = workspaceFolders[0].uri.fsPath;
  const targetFile = await promptForTargetFile(wsRoot, editor);
  if (targetFile === undefined) {
    return undefined;
  }

  const contextFiles = mode === 'current-context' ? await pickContextFiles(wsRoot, editor) : [];
  if (contextFiles === undefined) {
    return undefined;
  }

  const pickedRoute = await selectRoute(client);
  if (pickedRoute === undefined) {
    return undefined;
  }

  return {
    instruction,
    projectPath: wsRoot,
    targetFile,
    providerHint: pickedRoute.providerHint,
    modelId: pickedRoute.modelId,
    contextFiles,
    routeLabel: pickedRoute.label,
  };
}

/** Asks the user to confirm queueing the draft; true only when they chose "Queue Task". */
export async function confirmDraft(draft: SubmissionDraft): Promise<boolean> {
  const action = await vscode.window.showInformationMessage(
    `Queue in Nexus? Target: ${draft.targetFile || '—'}; Context files: ${draft.contextFiles.length}; Route: ${draft.routeLabel}`,
    { modal: true },
    'Queue Task',
  );
  return action === 'Queue Task';
}
