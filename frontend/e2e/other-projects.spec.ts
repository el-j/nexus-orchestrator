import { test, expect } from '@playwright/test';

const task = (id: string, projectPath: string, provider: string) => ({
  id,
  projectPath,
  instruction: `work of ${id}`,
  status: 'PROCESSING',
  providerName: provider,
  createdAt: new Date().toISOString(),
  updatedAt: new Date().toISOString(),
});

// A task that runs under another project path (a git worktree, another checkout) used to be invisible
// while one project was selected: the page said "0 Processing" and "No active tasks" (now: 0 running).
test('Mission Control shows work that runs in another project', async ({ page }) => {
  const queue = [
    task('task-a', '/work/app', 'vscode-copilot-claude-sonnet-5.5'),
    task('task-b', '/work/app-worktree', 'LM Studio'),
  ];
  await page.route('**/api/**', (route) => {
    const url = route.request().url();
    if (url.endsWith('/api/tasks')) return route.fulfill({ json: queue });
    if (url.endsWith('/api/tasks/all')) return route.fulfill({ json: queue });
    if (url.includes('/api/policy')) return route.fulfill({ json: { found: false, policy: {} } });
    return route.fulfill({ json: [] });
  });
  await page.goto('/');

  await page.locator('aside select').selectOption('/work/app');

  // The pulse counts both running tasks although the sidebar shows one project.
  await expect(page.getByTestId('pulse-running')).toContainText('2');
  const other = page.getByTestId('other-projects-work');
  await expect(other).toContainText('Running in other projects');
  await expect(other).toContainText('app-worktree');
  await expect(other).toContainText('work of task-b');
  await expect(other).not.toContainText('work of task-a');

  await other.getByRole('button', { name: /show all projects/i }).click();
  await expect(other).toHaveCount(0);
});
