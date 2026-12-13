import { test, expect } from '@playwright/test';
import { agent, organization, session, task, workspace } from '../src/test/fixtures';
import type { TaskCostSummary } from '../src/shared/api/generated/types.gen';

const base = '/api/organizations/org-1/workspaces/ws-1';
const amount = (value: string) => ({ amount: value, unit: 'USD', source: 'reported' as const });
const summary: TaskCostSummary = {
  totals: [
    amount('0.60'),
    { amount: '2', unit: 'credits', source: 'reported' },
    { amount: '0.80', unit: 'USD', source: 'estimated' },
  ],
  stages: [
    {
      workflowId: 'w',
      stageId: 'development',
      name: 'Development',
      totals: [amount('0.40')],
      coverage: 'partial',
      visits: [
        {
          stageVersion: 1,
          name: 'Development',
          totals: [amount('0.10')],
          runCount: 1,
          coverage: 'complete',
        },
        {
          stageVersion: 3,
          name: 'Development',
          totals: [amount('0.30')],
          runCount: 1,
          coverage: 'partial',
        },
      ],
    },
    {
      workflowId: 'w',
      stageId: 'review',
      name: 'Review',
      totals: [amount('0.20')],
      coverage: 'complete',
      visits: [
        {
          stageVersion: 2,
          name: 'Review',
          totals: [amount('0.20')],
          runCount: 1,
          coverage: 'complete',
        },
      ],
    },
  ],
  unattributed: [],
  coverage: 'partial',
  provisional: false,
  runCount: 3,
  truncated: false,
};
test('task costs retain stage visits, show unknown usage and refresh without starting work', async ({
  page,
}, info) => {
  let current = structuredClone(summary);
  let mutations = 0;
  await page.route(
    (url) => url.pathname.startsWith('/api/'),
    async (route) => {
      const request = route.request();
      const pathname = new URL(request.url()).pathname;
      if (request.method() !== 'GET') mutations++;
      if (pathname === '/api/me') return route.fulfill({ json: session });
      if (pathname === '/api/organizations') return route.fulfill({ json: [organization] });
      if (pathname === '/api/organizations/org-1') return route.fulfill({ json: organization });
      if (pathname === '/api/organizations/org-1/workspaces')
        return route.fulfill({ json: [workspace] });
      if (pathname === base) return route.fulfill({ json: workspace });
      if (pathname === base + '/agents') return route.fulfill({ json: [agent] });
      if (pathname === base + '/tasks/task-1') return route.fulfill({ json: task });
      if (pathname === base + '/tasks/task-1/costs') return route.fulfill({ json: current });
      if (pathname === base + '/tasks/task-1/costs/visits') {
        const { searchParams } = new URL(request.url());
        const stage = current.stages.find((item) => item.stageId === searchParams.get('stageId'));
        return route.fulfill({ json: { visits: stage?.visits ?? [] } });
      }
      if (pathname === base + '/tasks/task-1/costs/runs')
        return route.fulfill({
          json: {
            runs: [
              {
                runId: 'cancelled-run',
                taskSessionId: 's',
                stageVersion: 3,
                stageName: 'Development',
                attribution: 'snapshot',
                runtime: 'opencode',
                totals: [],
                coverage: 'unavailable',
                provisional: false,
                createdAt: task.createdAt,
              },
            ],
          },
        });
      if (pathname.endsWith('/observations')) return route.fulfill({ json: { observations: [] } });
      return route.fulfill({ json: [] });
    },
  );
  await page.goto('/organizations/org-1/workspaces/ws-1/tasks/task-1');
  const panel = page.getByRole('region', { name: 'Runtime usage and cost' });
  await expect(panel.getByText('USD 0.60 · Runtime reported', { exact: true })).toBeVisible();
  await expect(panel.getByText('credits 2 · Runtime reported', { exact: true })).toBeVisible();
  await expect(
    panel.getByText('USD 0.80 · API-equivalent estimate', { exact: true }),
  ).toBeVisible();
  await panel.locator('summary').filter({ hasText: 'Development · 2 visits' }).click();
  await expect(panel.getByText(/Visit 1 · Development/)).toBeVisible();
  await expect(panel.getByText(/Visit 3 · Development/)).toBeVisible();
  await panel.getByRole('button', { name: 'Run details' }).click();
  await panel.locator('summary').filter({ hasText: 'Run cancelled-run' }).click();
  await expect(panel.getByText('Cost unavailable', { exact: true })).toBeVisible();
  current = { ...summary, totals: [amount('0.70')], provisional: true };
  await expect(panel.getByText('USD 0.70 · Runtime reported', { exact: true })).toBeVisible();
  await expect(
    panel.getByText('In progress · provisional · Partial coverage', { exact: true }),
  ).toBeVisible();
  expect(mutations).toBe(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
    true,
  );
  await page.screenshot({ path: info.outputPath('task-costs.png'), fullPage: true });
});
