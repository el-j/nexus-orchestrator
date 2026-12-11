import * as vscode from 'vscode';

/** The tree icon of each task status the daemon reports. */
const ICONS: Record<string, string> = {
  QUEUED: 'clock',
  PROCESSING: 'loading~spin',
  COMPLETED: 'pass',
  FAILED: 'error',
  CANCELLED: 'circle-slash',
  TOO_LARGE: 'file-binary',
  WAITING: 'watch',
  NO_PROVIDER: 'plug',
  DRAFT: 'edit',
  BACKLOG: 'checklist',
};

/** The icon for a task status in the queue and workspace trees; a status the daemon adds later gets a question mark. */
export function taskStatusIcon(status: string): vscode.ThemeIcon {
  return new vscode.ThemeIcon(ICONS[status] ?? 'question');
}
