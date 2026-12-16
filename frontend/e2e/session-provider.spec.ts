import { test, expect } from '@playwright/test';

const now = new Date().toISOString();
const providers = [
  { name: 'Ollama', active: true, activeModel: '', models: ['qwen'], lastChecked: now },
  { name: 'Claude', active: true, activeModel: '', models: ['opus'], lastChecked: now },
];

// The operator picks which provider does an agent session's work on the Agents page; the choice is sent
// to the daemon and the card shows it afterwards.
test('a session provider is chosen on the Agents page and saved', async ({ page }) => {
  let session: Record<string, unknown> = {
    id: 's1',
    agentName: 'Copilot',
    source: 'vscode',
    status: 'active',
    lastActivity: now,
    createdAt: now,
    updatedAt: now,
  };
  const patches: unknown[] = [];
  await page.route('**/api/**', async (route) => {
    const request = route.request();
    const url = request.url();
    if (url.endsWith('/api/providers')) return route.fulfill({ json: providers });
    if (url.endsWith('/api/ai-sessions/s1') && request.method() === 'PATCH') {
      const body = request.postDataJSON();
      patches.push(body);
      session = { ...session, ...body };
      return route.fulfill({ json: session });
    }
    if (url.endsWith('/api/ai-sessions')) return route.fulfill({ json: [session] });
    return route.fulfill({ json: [] });
  });
  await page.goto('/');
  await page
    .locator('aside nav')
    .getByRole('button', { name: /agents/i })
    .click();

  const card = page.locator('.border-l-4').first();
  await expect(card).toContainText('Copilot');
  await card.getByLabel('Provider').selectOption('Claude');
  await expect.poll(() => patches).toEqual([{ preferredProvider: 'Claude', preferredModel: '' }]);

  await expect(card.getByLabel('Provider')).toHaveValue('2');
  await card.getByLabel('Model').selectOption('opus');
  await expect.poll(() => patches.length).toBe(2);
  expect(patches[1]).toEqual({ preferredProvider: 'Claude', preferredModel: 'opus' });
});
