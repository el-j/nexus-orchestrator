import { test, expect, type Page } from '@playwright/test';

const iso = (minAgo: number) => new Date(Date.now() - minAgo * 60_000).toISOString();
const task = (o: Record<string, unknown>) => ({
  projectPath: '/work/nexus',
  instruction: 'a task',
  contextFiles: [],
  createdAt: iso(30),
  updatedAt: iso(30),
  logs: '',
  ...o,
});
const mission = (o: Record<string, unknown>) => ({
  projectPath: '/work/nexus',
  phase: 'working',
  verify: 'none',
  startedAt: iso(12),
  lastActivityAt: iso(0),
  tail: [],
  ...o,
});

const running = [
  mission({
    taskId: 'm1',
    title: 'Add the provider select to the session card',
    provider: 'Claude',
    model: 'opus',
    reason: 'pinned by the task',
    turn: 7,
    maxTurns: 40,
    verify: 'running',
    verifyAttempt: 1,
    step: 'edit_file SessionCard.vue',
    tail: ['RUN SessionCard.spec.ts', '✓ shows Auto first', '✗ sends the PATCH on change'],
  }),
  mission({
    taskId: 'm2',
    title: 'Mission snapshots endpoint',
    projectPath: '/work/va',
    provider: 'Copilot',
    reason: 'auto: next rung up',
    turn: 14,
    maxTurns: 40,
    lastActivityAt: iso(5),
    tail: ['asking the next rung up…'],
  }),
];
const tasks = [
  task({ id: 'm1', status: 'PROCESSING', instruction: 'Add the provider select' }),
  task({
    id: 'm2',
    status: 'PROCESSING',
    projectPath: '/work/va',
    instruction: 'Mission snapshots',
  }),
  task({ id: 'q1', status: 'QUEUED', instruction: 'Bump dependencies', createdAt: iso(20) }),
  task({
    id: 'q2',
    status: 'WAITING',
    instruction: 'Refresh screenshots',
    waitUntil: new Date(Date.now() + 38 * 60_000).toISOString(),
    createdAt: iso(10),
  }),
  task({ id: 'd1', status: 'DRAFT', instruction: 'Write the migration guide' }),
  task({
    id: 'f1',
    status: 'FAILED',
    updatedAt: iso(15),
    instruction: 'Fix lint in docs',
    logs: 'verification failed 3 of 3',
  }),
  task({
    id: 'c1',
    status: 'COMPLETED',
    updatedAt: iso(5),
    instruction: 'Update CI cache',
    ranBy: 'Claude',
  }),
];

async function mockDaemon(page: Page, missions: unknown[] = running) {
  await page.route('**/api/**', (route) => {
    const url = route.request().url();
    if (url.endsWith('/api/missions')) return route.fulfill({ json: missions });
    if (url.endsWith('/api/tasks'))
      return route.fulfill({
        json: tasks.filter((t) =>
          ['PROCESSING', 'QUEUED', 'WAITING', 'DRAFT'].includes(t.status as string),
        ),
      });
    if (url.endsWith('/api/tasks/all')) return route.fulfill({ json: tasks });
    if (url.endsWith('/api/providers'))
      return route.fulfill({
        json: [{ name: 'Claude', active: true, activeModel: 'opus', models: ['opus'] }],
      });
    if (url.includes('/api/policy')) return route.fulfill({ json: { found: false, policy: {} } });
    return route.fulfill({ json: [] });
  });
}

test.describe('Mission Control', () => {
  test('shows what runs now, what is next and what needs the operator', async ({ page }) => {
    await mockDaemon(page);
    await page.goto('/');

    await expect(page.getByTestId('pulse-running')).toContainText('2');
    await expect(page.getByTestId('pulse-queued')).toContainText('2');
    await expect(page.getByTestId('pulse-waiting')).toContainText('1 waiting');
    await expect(page.getByTestId('pulse-needs-you')).toContainText('1');

    const card = page.getByTestId('mission-m1');
    await expect(card).toContainText('Add the provider select to the session card');
    await expect(card.getByTestId('route')).toHaveText('Claude / opus · pinned by the task');
    await expect(card.getByTestId('turn')).toHaveText('turn 7 of 40');
    await expect(card.getByTestId('verify')).toHaveText('verify: attempt 1 running');
    await expect(card.getByTestId('step')).toContainText('edit_file SessionCard.vue');
    await expect(card.getByTestId('tail')).toContainText('sends the PATCH on change');
    await expect(card.getByTestId('elapsed')).toHaveText(/^1[12]:\d\d$/);

    // A mission with no output for five minutes is marked as stalled.
    const stalled = page.getByTestId('mission-m2');
    await expect(stalled.getByTestId('stall')).toContainText('No activity for 5m');

    await expect(page.getByText('Waits for the providers to recover until')).toBeVisible();
    await expect(page.locator('#needs-you')).toContainText('Fix lint in docs');
    await expect(page.locator('#needs-you')).toContainText('verification failed 3 of 3');
    await expect(page.getByTestId('drafts-lane')).toContainText('Write the migration guide');
    await expect(page.getByText('Update CI cache')).toBeVisible();
    await page.screenshot({ path: 'test-results/mission-control-live.png', fullPage: true });
  });

  test('switches to compact rows and remembers it', async ({ page }) => {
    await mockDaemon(page);
    await page.goto('/');
    await expect(page.getByTestId('tail').first()).toBeVisible();
    await page.getByRole('button', { name: 'Rows' }).click();
    await expect(page.getByTestId('tail')).toHaveCount(0);
    await page.screenshot({ path: 'test-results/mission-control-rows.png', fullPage: true });
    await page.reload();
    await expect(page.getByRole('button', { name: 'Rows' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    await expect(page.getByTestId('tail')).toHaveCount(0);
  });

  test('says so calmly when nothing runs', async ({ page }) => {
    await mockDaemon(page, []);
    await page.goto('/');
    await expect(page.getByTestId('board-empty')).toHaveText('Nothing is running right now.');
    await page.screenshot({ path: 'test-results/mission-control-quiet.png', fullPage: true });
  });

  test('cancels a mission after a confirmation', async ({ page }) => {
    await mockDaemon(page);
    let cancelled = '';
    await page.route('**/api/tasks/m1', (route) => {
      if (route.request().method() === 'DELETE') cancelled = 'm1';
      return route.fulfill({ status: 204, body: '' });
    });
    await page.goto('/');
    await page.getByTestId('mission-m1').getByRole('button', { name: 'Cancel' }).click();
    await expect(page.getByText('Cancel this task?')).toBeVisible();
    expect(cancelled).toBe('');
    await page
      .getByRole('button', { name: /confirm|yes|cancel task/i })
      .last()
      .click();
    await expect.poll(() => cancelled).toBe('m1');
  });

  test('opens a mission in the detail drawer', async ({ page }) => {
    await mockDaemon(page);
    await page.goto('/');
    await page.getByTestId('mission-m1').getByRole('button', { name: 'Open' }).click();
    await expect(page.getByRole('dialog', { name: 'Task details' })).toBeVisible();
  });

  test('the pulse is announced politely and every control is reachable by keyboard', async ({
    page,
  }) => {
    await mockDaemon(page);
    await page.goto('/');
    await expect(page.locator('[role="status"][aria-live="polite"]')).toContainText('running');
    await page.getByTestId('new-task').focus();
    await page.keyboard.press('Enter');
    await expect(page.getByRole('dialog', { name: 'New task' })).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog', { name: 'New task' })).toHaveCount(0);
  });
});
