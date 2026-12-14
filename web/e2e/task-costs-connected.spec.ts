import { expect, test } from '@playwright/test';

test('renders recovered PostgreSQL costs through authenticated production routes', async ({
  page,
  context,
}, info) => {
  test.skip(!process.env.ORKEST_COST_TEST_URL, 'Run make test-task-cost-accounting-browser');
  const origin = process.env.ORKEST_COST_TEST_URL!;
  const org = process.env.ORKEST_COST_ORG!;
  const workspace = process.env.ORKEST_COST_WORKSPACE!;
  const task = process.env.ORKEST_COST_TASK!;
  const prefix = `/api/organizations/${org}/workspaces/${workspace}`;
  await context.addCookies([
    { name: 'orkest_session', value: process.env.ORKEST_COST_TOKEN!, url: origin },
  ]);
  let costRequests = 0;
  let mutations = 0;
  await page.route('**/api/**', async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (request.method() !== 'GET') mutations++;
    if (path.includes('/costs')) {
      costRequests++;
      return route.continue();
    }
    if (
      [
        '/api/me',
        '/api/organizations',
        `/api/organizations/${org}`,
        `/api/organizations/${org}/workspaces`,
        prefix,
        `${prefix}/tasks/${task}`,
      ].includes(path)
    )
      return route.continue();
    // Unrelated task/editor/activity resources are outside this cost fixture.
    return route.fulfill({ json: [] });
  });
  await page.goto(`${origin}/organizations/${org}/workspaces/${workspace}/tasks/${task}`);
  const panel = page.getByRole('region', { name: 'Runtime usage and cost' });
  await expect(
    panel.getByText('USD 0.00114 · API-equivalent estimate', { exact: true }),
  ).toBeVisible();
  await expect(
    panel.getByText('USD 0.01 · Runtime reported', { exact: true }).first(),
  ).toBeVisible();
  await expect(panel.getByText('Partial coverage', { exact: true }).first()).toBeVisible();
  await panel.locator('summary').filter({ hasText: 'Development · 2 visits' }).click();
  await expect(panel.getByText(/Visit 1 · Development/)).toBeVisible();
  await expect(panel.getByText(/Visit 4 · Development/)).toBeVisible();
  await panel.getByRole('button', { name: 'Run details' }).click();
  const run = panel
    .locator('details')
    .filter({ has: page.locator('summary', { hasText: /^Run / }) })
    .first();
  await run.locator('summary').click();
  await expect(run.getByText('codex · openai · gpt-4.1')).toBeVisible();
  await expect(run.getByRole('heading', { name: 'Usage evidence' })).toBeVisible();
  await expect(run.getByText(/rate 2026-12-05.1/).first()).toBeVisible();
  expect(costRequests).toBeGreaterThanOrEqual(3);
  expect(mutations).toBe(0);
  await expect(page.getByRole('button', { name: 'Start work', exact: true })).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath('connected-task-costs.png'), fullPage: true });
});
