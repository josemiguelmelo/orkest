import { afterEach, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AppContext } from '../../app/context';
import { capabilities } from '../../app/permissions';
import type { TaskCostSummary } from '../../shared/api/generated/types.gen';
const api = vi.hoisted(() => ({
  getTaskCosts: vi.fn(),
  listTaskCostRuns: vi.fn(),
  listTaskCostObservations: vi.fn(),
}));
vi.mock('../../shared/api/generated/sdk.gen', () => api);
import { TaskCosts, formatCostAmount } from './costs';
afterEach(() => vi.clearAllMocks());
const summary: TaskCostSummary = {
  totals: [
    { amount: '0.000000001', unit: 'USD', source: 'reported' },
    { amount: '2', unit: 'credits', source: 'reported' },
    { amount: '0.5', unit: 'USD', source: 'estimated' },
  ],
  stages: [
    {
      workflowId: 'w',
      stageId: 'dev',
      name: 'Development',
      totals: [{ amount: '0.3', unit: 'USD', source: 'reported' }],
      coverage: 'partial',
      visits: [
        { stageVersion: 1, name: 'Development', totals: [], runCount: 1, coverage: 'unavailable' },
        { stageVersion: 3, name: 'Development', totals: [], runCount: 1, coverage: 'partial' },
      ],
    },
  ],
  unattributed: [],
  coverage: 'partial',
  provisional: false,
  runCount: 3,
  truncated: false,
};
function setup(value = summary, error?: Error, pending = false) {
  if (pending) api.getTaskCosts.mockReturnValue(new Promise(() => {}));
  else if (error) api.getTaskCosts.mockRejectedValue(error);
  else api.getTaskCosts.mockResolvedValue({ data: value });
  api.listTaskCostRuns.mockResolvedValue({
    data: {
      runs: [
        {
          runId: 'run-1',
          taskSessionId: 's',
          stageVersion: 1,
          attribution: 'snapshot',
          runtime: 'opencode',
          provider: 'provider',
          model: 'model',
          totals: [],
          coverage: 'unavailable',
          provisional: false,
          createdAt: '2026-01-01T00:00:00Z',
        },
      ],
      nextCursor: 'older',
    },
  });
  api.listTaskCostObservations.mockResolvedValue({ data: { observations: [] } });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <AppContext.Provider
        value={{
          scope: { userID: 'viewer', orgID: 'org', workspaceID: 'ws' },
          permissions: capabilities('member', 'viewer', false),
          session: {} as never,
          organization: undefined,
          workspace: undefined,
        }}
      >
        <TaskCosts taskID="task" />
      </AppContext.Provider>
    </QueryClientProvider>,
  );
  return client;
}
it('preserves tiny and large exact decimals', () => {
  expect(
    formatCostAmount({ amount: '9007199254740993.000000001', unit: 'USD', source: 'reported' }),
  ).toBe('USD 9007199254740993.000000001');
});
it('shows units and alternative estimates separately for viewers with repeat visits', async () => {
  setup();
  await screen.findByText('USD 0.000000001 · Runtime reported');
  expect(screen.getByText('credits 2 · Runtime reported')).toBeInTheDocument();
  expect(screen.getByText('USD 0.5 · API-equivalent estimate')).toBeInTheDocument();
  expect(screen.getByText(/Visit 1 · Development/)).toBeInTheDocument();
  expect(screen.getByText(/Visit 3 · Development/)).toBeInTheDocument();
  expect(
    screen.queryByRole('button', { name: /start|estimate|recalculate/i }),
  ).not.toBeInTheDocument();
  expect(api.listTaskCostRuns).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole('button', { name: 'Run details' }));
  await screen.findByText('opencode · provider · model');
  fireEvent.click(screen.getByRole('button', { name: 'Next runs' }));
  await vi.waitFor(() =>
    expect(api.listTaskCostRuns).toHaveBeenLastCalledWith(
      expect.objectContaining({ query: { after: 'older', limit: 25 } }),
    ),
  );
});
it('does not replace unavailable pre-feature history with zero', async () => {
  setup({ ...summary, totals: [], stages: [], coverage: 'unavailable', runCount: 1 });
  await screen.findByText('Cost unavailable');
  expect(screen.queryByText(/USD 0|\$0/)).not.toBeInTheDocument();
});
it('labels provisional and truncated totals explicitly', async () => {
  setup({ ...summary, provisional: true, truncated: true });
  await screen.findByText('In progress · provisional · Partial coverage');
  expect(screen.getByRole('status')).toHaveTextContent(
    'Visit breakdown is limited to 1,000 visits',
  );
});
it('shows a real zero when reported and keeps unavailable units unknown', async () => {
  setup({
    ...summary,
    totals: [{ amount: '0', unit: 'USD', source: 'reported' }],
    stages: [],
    coverage: 'partial',
  });
  await screen.findByText('USD 0 · Runtime reported');
});
it('shows query errors independently of task execution', async () => {
  setup(summary, new Error('Usage could not be loaded'));
  await screen.findByText('Usage could not be loaded');
});

it('keeps queries scoped to the viewer and workspace', async () => {
  const client = setup();
  await screen.findByText('USD 0.000000001 · Runtime reported');
  expect(
    client
      .getQueryCache()
      .getAll()
      .map((query) => query.queryKey),
  ).toEqual([
    ['user', 'viewer', 'organization', 'org', 'workspace', 'ws', 'tasks', 'task', 'costs'],
  ]);
});
it('loads evidence lazily and translates unsupported telemetry reasons', async () => {
  setup();
  api.listTaskCostObservations.mockResolvedValue({
    data: {
      observations: [
        {
          id: 1,
          source: 'acp',
          observationId: 'evidence',
          revision: 1,
          payload: {},
          valuations: [],
          coverage: 'partial',
          reason: 'unsupported_token_semantics',
        },
      ],
    },
  });
  await screen.findByText('USD 0.000000001 · Runtime reported');
  fireEvent.click(screen.getByRole('button', { name: 'Run details' }));
  await screen.findByText('opencode · provider · model');
  const details = screen.getByText(/Run run-1/).closest('details');
  expect(api.listTaskCostObservations).not.toHaveBeenCalled();
  if (!details) throw new Error('Run disclosure missing');
  details.open = true;
  fireEvent(details, new Event('toggle'));
  await screen.findByText('The available token counts do not establish billable usage.');
  expect(screen.queryByText('unsupported_token_semantics')).not.toBeInTheDocument();
});

it('shows loading while the authorized summary is pending', () => {
  setup(summary, undefined, true);
  expect(screen.getByRole('status')).toHaveTextContent('Loading');
  expect(screen.queryByText(/USD 0 ·/)).not.toBeInTheDocument();
});

it('shows an empty task without manufacturing usage', async () => {
  setup({ ...summary, totals: [], stages: [], runCount: 0, coverage: 'unavailable' });
  await screen.findByText('No run usage has been recorded.');
  expect(screen.getByText('Cost unavailable')).toBeInTheDocument();
  expect(screen.queryByRole('table')).not.toBeInTheDocument();
});

it('keeps unattributed amounts visible and separate from stage allocations', async () => {
  setup({
    ...summary,
    totals: [{ amount: '0.7', unit: 'USD', source: 'reported' }],
    unattributed: [{ amount: '0.4', unit: 'USD', source: 'reported' }],
  });
  await screen.findByRole('heading', { name: 'Unattributed usage' });
  expect(screen.getByText('USD 0.4 · Runtime reported')).toBeInTheDocument();
  expect(screen.getByText('USD 0.7 · Runtime reported')).toBeInTheDocument();
  expect(screen.getByText(/historical stage or run could not be established/i)).toBeInTheDocument();
});
