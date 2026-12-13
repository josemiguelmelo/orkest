import './costs.css';
import { useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useApp } from '../../app/context';
import type {
  TaskCostAmount,
  TaskCostRun,
  TaskCostStage,
} from '../../shared/api/generated/types.gen';
import {
  taskCostsQuery,
  taskCostVisitsQuery,
  taskCostRunsQuery,
  taskCostObservationsQuery,
} from '../../shared/api/queries';
import { ErrorState, Loading } from '../../shared/ui/common';
import { Button } from '../../shared/ui/button';

// Keep the exact decimal string, including small and large amounts, through display.
export function formatCostAmount(value: TaskCostAmount): string {
  return `${value.unit} ${value.amount}`;
}
function Amounts({ amounts }: { amounts: TaskCostAmount[] }) {
  if (!amounts.length) return <span className="muted cost-unavailable">Cost unavailable</span>;
  return (
    <ul>
      {amounts.map((amount) => (
        <li key={`${amount.source}:${amount.unit}`}>
          {formatCostAmount(amount)} ·{' '}
          {amount.source === 'estimated' ? 'API-equivalent estimate' : 'Runtime reported'}
        </li>
      ))}
    </ul>
  );
}
function Coverage({ value, provisional = false }: { value: string; provisional?: boolean }) {
  const coverage =
    value === 'complete'
      ? 'Complete usage coverage'
      : value === 'partial'
        ? 'Partial coverage'
        : 'Usage unavailable';
  return (
    <span className="muted cost-coverage">
      {provisional ? `In progress · provisional · ${coverage}` : coverage}
    </span>
  );
}
function usageReason(reason: string): string {
  const descriptions: Record<string, string> = {
    api_equivalent_not_invoice: 'API-equivalent estimate; this is not an invoice amount.',
    unknown_baseline:
      'Earlier session usage is unknown, so this amount cannot be allocated reliably.',
    baseline_unknown:
      'Earlier session usage is unknown, so this amount cannot be allocated reliably.',
    missing_baseline:
      'Earlier session usage is unknown, so this amount cannot be allocated reliably.',
    unsupported_model: 'No verified pricing is available for this model.',
    missing_rates: 'No verified pricing is available for this model.',
    unsupported_runtime: 'This runtime does not expose supported usage details.',
    unsupported_token_semantics: 'The available token counts do not establish billable usage.',
    incomplete_token_categories: 'Some token categories needed for pricing are unavailable.',
    cumulative_source_order_unknown:
      'The runtime did not provide an order for these session readings.',
    invalid_usage:
      'This reading could not be accounted for because required usage data was missing or invalid.',
    projection_timeout: 'Accounting for this reading timed out after repeated attempts.',
    projection_retry_exhausted: 'Accounting for this reading failed after repeated attempts.',
    unknown_pricing_tier: 'The pricing tier could not be established.',
  };
  return descriptions[reason] ?? 'Some usage details could not be established reliably.';
}
export function TaskCosts({ taskID, runState }: { taskID: string; runState: string }) {
  const { scope } = useApp();
  const client = useQueryClient();
  const options = taskCostsQuery(scope, taskID);
  const query = useQuery(options);
  const previous = useRef({ runState, dataUpdatedAt: query.dataUpdatedAt });
  useEffect(() => {
    // Keep a run change pending if the initial summary request is still in flight.
    if (query.isFetched && runState !== previous.current.runState) {
      previous.current.runState = runState;
      void client.invalidateQueries({ queryKey: options.queryKey, exact: true });
    }
    if (query.dataUpdatedAt > 0 && query.dataUpdatedAt !== previous.current.dataUpdatedAt) {
      previous.current.dataUpdatedAt = query.dataUpdatedAt;
      void client.invalidateQueries({ queryKey: [...options.queryKey, 'runs'] });
      void client.invalidateQueries({ queryKey: [...options.queryKey, 'visits'] });
    }
  }, [runState, client, options.queryKey, query.dataUpdatedAt, query.isFetched]);
  const [details, setDetails] = useState(false);
  return (
    <section className="panel task-costs" aria-label="Runtime usage and cost">
      <h3>Runtime usage and cost</h3>
      {query.isPending ? (
        <Loading />
      ) : query.isError ? (
        <ErrorState error={query.error} />
      ) : (
        <>
          <Coverage value={query.data.coverage} provisional={query.data.provisional} />
          <Amounts amounts={query.data.totals} />
          <p className="muted">
            Reported amounts and API-equivalent estimates are alternative valuations. Estimates do
            not represent subscription charges or a provider invoice. Currencies and credits are
            shown separately.
          </p>
          {query.data.truncated && (
            <p role="status">
              Visit breakdown is limited to 1,000 visits. Task and stage totals include all known
              runs; run details include all work.
            </p>
          )}
          {query.data.runCount === 0 && <p>No run usage has been recorded.</p>}
          {query.data.stages.length > 0 && (
            <div
              className="table-wrap"
              role="region"
              aria-label="Stage cost breakdown"
              tabIndex={0}
            >
              <table>
                <caption>Costs by starting workflow stage</caption>
                <thead>
                  <tr>
                    <th scope="col">Stage</th>
                    <th scope="col">Known amounts</th>
                    <th scope="col">Coverage</th>
                  </tr>
                </thead>
                <tbody>
                  {query.data.stages.map((stage) => (
                    <tr key={`${stage.workflowId}:${stage.stageId}`}>
                      <th scope="row">
                        <StageVisits taskID={taskID} stage={stage} />
                      </th>
                      <td>
                        <Amounts amounts={stage.totals} />
                      </td>
                      <td>
                        <Coverage value={stage.coverage} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {query.data.unattributed.length > 0 && (
            <div>
              <h4>Unattributed usage</h4>
              <p className="muted">
                The historical stage or run could not be established reliably.
              </p>
              <Amounts amounts={query.data.unattributed} />
            </div>
          )}
          <Button variant="ghost" onClick={() => setDetails(!details)} aria-expanded={details}>
            Run details
          </Button>
          {details && <CostRuns taskID={taskID} />}
        </>
      )}
    </section>
  );
}
function StageVisits({ taskID, stage }: { taskID: string; stage: TaskCostStage }) {
  const [open, setOpen] = useState(false);
  const count = stage.visitCount ?? stage.visits.length;
  return (
    <details onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary>
        {stage.name || 'Historical stage'} · {count} {count === 1 ? 'visit' : 'visits'}
      </summary>
      {open && <VisitPage taskID={taskID} stage={stage} />}
    </details>
  );
}

function VisitPage({ taskID, stage }: { taskID: string; stage: TaskCostStage }) {
  const { scope } = useApp();
  const [cursor, setCursor] = useState('');
  const query = useQuery(
    taskCostVisitsQuery(scope, taskID, stage.workflowId, stage.stageId, cursor),
  );
  if (query.isPending) return <Loading />;
  if (query.isError) return <ErrorState error={query.error} />;
  return (
    <>
      {query.data.visits.length === 0 && <p>No visits recorded.</p>}
      <ul>
        {query.data.visits.map((visit) => (
          <li key={visit.stageVersion}>
            Visit {visit.stageVersion} · {visit.name || stage.name} · {visit.runCount}{' '}
            {visit.runCount === 1 ? 'run' : 'runs'}
            <Amounts amounts={visit.totals} />
            <Coverage value={visit.coverage} />
          </li>
        ))}
      </ul>
      {cursor && (
        <Button variant="ghost" onClick={() => setCursor('')}>
          First visits
        </Button>
      )}
      {query.data.nextCursor && (
        <Button variant="ghost" onClick={() => setCursor(query.data.nextCursor ?? '')}>
          Next visits
        </Button>
      )}
    </>
  );
}

function CostRuns({ taskID }: { taskID: string }) {
  const { scope } = useApp();
  const [cursor, setCursor] = useState('');
  const query = useQuery(taskCostRunsQuery(scope, taskID, cursor));
  if (query.isPending) return <Loading />;
  if (query.isError) return <ErrorState error={query.error} />;
  return (
    <div>
      {query.data.runs.length === 0 && <p>No run details available.</p>}
      {query.data.runs.map((run) => (
        <RunCost key={run.runId} taskID={taskID} run={run} />
      ))}
      {cursor && (
        <Button variant="ghost" onClick={() => setCursor('')}>
          First run page
        </Button>
      )}
      {query.data.nextCursor && (
        <Button variant="ghost" onClick={() => setCursor(query.data.nextCursor ?? '')}>
          Next runs
        </Button>
      )}
    </div>
  );
}
function RunCost({ taskID, run }: { taskID: string; run: TaskCostRun }) {
  const [evidence, setEvidence] = useState(false);
  return (
    <details onToggle={(event) => setEvidence(event.currentTarget.open)}>
      <summary>
        Run {run.runId} · {run.stageName || 'Historical stage unknown'} · visit{' '}
        {run.stageVersion || 'unknown'}
      </summary>
      <p>
        {run.runtime || 'Runtime unknown'} · {run.provider || 'Provider unknown'} ·{' '}
        {run.model || 'Model unknown'}
      </p>
      <Coverage value={run.coverage} provisional={run.provisional} />
      <Amounts amounts={run.totals} />
      {run.tokens && (
        <dl>
          {Object.entries(run.tokens).map(([category, count]) => (
            <div key={category}>
              <dt>
                {{
                  input: 'Input',
                  output: 'Output',
                  cacheRead: 'Cache read',
                  cacheWrite: 'Cache write',
                  reasoning: 'Reasoning',
                }[category] ?? category}{' '}
                tokens
              </dt>
              <dd>{count}</dd>
            </div>
          ))}
        </dl>
      )}
      {evidence && <CostEvidence taskID={taskID} runID={run.runId} />}
    </details>
  );
}
function reportedSessionAmount(payload: unknown): string | undefined {
  if (
    typeof payload === 'object' &&
    payload !== null &&
    'scope' in payload &&
    payload.scope === 'session' &&
    'semantics' in payload &&
    payload.semantics === 'cumulative' &&
    !('sourceSequence' in payload) &&
    'amount' in payload &&
    typeof payload.amount === 'string' &&
    'unit' in payload &&
    typeof payload.unit === 'string'
  ) {
    return `${payload.unit} ${payload.amount}`;
  }
  return undefined;
}

function CostEvidence({ taskID, runID }: { taskID: string; runID: string }) {
  const { scope } = useApp();
  const [cursor, setCursor] = useState('');
  const query = useQuery(taskCostObservationsQuery(scope, taskID, runID, cursor));
  if (query.isPending) return <Loading />;
  if (query.isError) return <ErrorState error={query.error} />;
  return (
    <div>
      <h4>Usage evidence</h4>
      {query.data.observations.length === 0 && <p>No structured usage evidence available.</p>}
      {query.data.observations.map((observation) => {
        const sessionAmount = reportedSessionAmount(observation.payload);
        return (
          <div key={observation.id}>
            <p>
              {observation.source} · {observation.observationId} · revision {observation.revision}
            </p>
            <Coverage value={observation.coverage} />
            {sessionAmount && (
              <p>
                Session total reported by the runtime · {sessionAmount}. The runtime did not provide
                enough information to calculate a cost for each run.
              </p>
            )}
            {observation.reason && <p>{usageReason(observation.reason)}</p>}
            {observation.valuations.map((valuation, index) => (
              <p key={`${valuation.source}:${index}`}>
                {valuation.source} ·{' '}
                {valuation.amount !== undefined && valuation.unit
                  ? `${valuation.unit} ${valuation.amount}`
                  : 'Cost unavailable'}
                {valuation.rateVersion ? ` · rate ${valuation.rateVersion}` : ''}
                {valuation.effectiveDate ? ` · effective ${valuation.effectiveDate}` : ''}
                {valuation.reason ? ` · ${usageReason(valuation.reason)}` : ''}
              </p>
            ))}
          </div>
        );
      })}
      {cursor && (
        <Button variant="ghost" onClick={() => setCursor('')}>
          First evidence page
        </Button>
      )}
      {query.data.nextCursor && (
        <Button variant="ghost" onClick={() => setCursor(query.data.nextCursor ?? '')}>
          Next evidence
        </Button>
      )}
    </div>
  );
}
