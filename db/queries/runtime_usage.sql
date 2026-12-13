-- name: SnapshotTaskRunCostAttribution :exec
INSERT INTO task_run_cost_attribution(run_id,organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version,stage_name,initial_command_id)
SELECT l.run_id,l.organization_id,l.workspace_id,l.task_id,t.workflow_id,t.status,t.stage_version,s.name,sqlc.arg(command_id)::text
FROM agent_launches l JOIN tasks t ON t.workspace_id=l.workspace_id AND t.id=l.task_id
JOIN workflow_stages s ON s.workspace_id=t.workspace_id AND s.workflow_id=t.workflow_id AND s.id=t.status
WHERE l.run_id=sqlc.arg(run_id) ON CONFLICT(run_id) DO NOTHING;

-- name: LockUsageSession :one
SELECT id FROM task_agent_sessions WHERE organization_id=$1 AND workspace_id=$2 AND task_id=$3 AND id=$4 FOR UPDATE;

-- name: InsertRuntimeUsageObservation :execrows
INSERT INTO runtime_usage_observations(organization_id,workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,observation_id,revision,transport_run_id,transport_sequence,payload)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT DO NOTHING;

-- name: RuntimeUsageSourceObservations :many
SELECT DISTINCT ON(observation_id) id,payload
FROM runtime_usage_observations
WHERE workspace_id=$1 AND task_id=$2 AND task_session_id=$3 AND source=$4 AND native_session_id=$5 AND accounting_scope=$6 AND epoch=$7
ORDER BY observation_id,revision DESC;

-- name: RuntimeUsageObservationRevisions :many
SELECT id,payload FROM runtime_usage_observations
WHERE workspace_id=$1 AND task_id=$2 AND task_session_id=$3 AND source=$4 AND native_session_id=$5 AND accounting_scope=$6 AND epoch=$7 AND observation_id=$8
ORDER BY revision DESC;

-- name: RuntimeUsageProjections :many
SELECT l.observation_id,l.run_id,l.normalized,l.coverage,l.reason
FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id
WHERE o.workspace_id=$1 AND o.task_id=$2 AND o.task_session_id=$3 AND o.source=$4 AND o.native_session_id=$5 AND o.accounting_scope=$6 AND o.epoch=$7
AND o.observation_id=ANY(sqlc.arg(observation_ids)::text[]);

-- name: DeleteSupersededRuntimeUsageLedger :exec
DELETE FROM runtime_usage_ledger l USING runtime_usage_observations o
WHERE l.observation_id=o.id AND o.workspace_id=$1 AND o.task_id=$2 AND o.task_session_id=$3 AND o.source=$4 AND o.native_session_id=$5 AND o.accounting_scope=$6 AND o.epoch=$7
AND o.observation_id=sqlc.arg(native_observation_id)::text AND o.id<>sqlc.arg(keep_id)::bigint;

-- name: UpsertRuntimeUsageLedger :exec
INSERT INTO runtime_usage_ledger(observation_id,run_id,normalized,valuations,coverage,reason)
VALUES($1,sqlc.narg(run_id),$2,$3,$4,$5)
ON CONFLICT(observation_id) DO UPDATE SET run_id=EXCLUDED.run_id,normalized=EXCLUDED.normalized,valuations=EXCLUDED.valuations,coverage=EXCLUDED.coverage,reason=EXCLUDED.reason;

-- name: UpsertRuntimeUsageBaseline :exec
INSERT INTO runtime_usage_baselines(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,observation_id,payload)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch)
DO UPDATE SET observation_id=EXCLUDED.observation_id,payload=EXCLUDED.payload;

-- name: ValidateUsageOrigin :one
SELECT EXISTS(SELECT 1 FROM agent_launches x WHERE x.organization_id=$1 AND x.workspace_id=$2 AND x.task_id=$3 AND task_session_id=$4 AND run_id=$5);

-- name: RuntimeUsageOrigins :many
SELECT run_id FROM agent_launches
WHERE organization_id=$1 AND workspace_id=$2 AND task_id=$3 AND task_session_id=$4 AND run_id=ANY(sqlc.arg(run_ids)::text[]);

-- name: CostRunRows :many
SELECT l.run_id,l.task_session_id,l.status,l.created_at,a.workflow_id,a.stage_id,a.stage_version,a.stage_name,
COALESCE((SELECT jsonb_build_array(jsonb_build_object(
 'normalized',jsonb_build_object('runtime',CASE WHEN count(DISTINCT u.normalized->>'runtime')=0 THEN '' WHEN count(DISTINCT u.normalized->>'runtime')=1 THEN max(u.normalized->>'runtime') ELSE 'multiple' END,
 'provider',CASE WHEN count(DISTINCT u.normalized->>'provider')=0 THEN '' WHEN count(DISTINCT u.normalized->>'provider')=1 THEN max(u.normalized->>'provider') ELSE 'multiple' END,
 'model',CASE WHEN count(DISTINCT u.normalized->>'model')=0 THEN '' WHEN count(DISTINCT u.normalized->>'model')=1 THEN max(u.normalized->>'model') ELSE 'multiple' END,
 'tokens',jsonb_strip_nulls(jsonb_build_object('input',sum((u.normalized->'tokens'->>'input')::bigint),'output',sum((u.normalized->'tokens'->>'output')::bigint),'cacheRead',sum((u.normalized->'tokens'->>'cacheRead')::bigint),'cacheWrite',sum((u.normalized->'tokens'->>'cacheWrite')::bigint),'reasoning',sum((u.normalized->'tokens'->>'reasoning')::bigint)))),
 'valuations',COALESCE((SELECT jsonb_agg(jsonb_build_object('amount',totals.amount,'unit',totals.unit,'source',totals.source)) FROM (
 SELECT sum((v->>'amount')::numeric)::text AS amount,(v->>'unit')::text AS unit,(v->>'source')::text AS source FROM runtime_usage_ledger ul CROSS JOIN LATERAL jsonb_array_elements(ul.valuations) v WHERE ul.run_id=l.run_id AND v->>'amount' IS NOT NULL GROUP BY v->>'unit',v->>'source') totals),'[]'::jsonb),
 'coverage',CASE WHEN bool_and(u.coverage='complete') AND NOT EXISTS(
 SELECT 1 FROM runtime_usage_ledger pending JOIN runtime_usage_observations evidence ON evidence.id=pending.observation_id
 WHERE pending.run_id IS NULL AND evidence.transport_run_id=l.run_id
 ) THEN 'complete' ELSE 'partial' END))
 FROM runtime_usage_ledger u WHERE u.run_id=l.run_id HAVING count(*)>0),'[]'::jsonb)::jsonb AS usage
FROM agent_launches l LEFT JOIN task_run_cost_attribution a ON a.run_id=l.run_id
WHERE l.organization_id=$1 AND l.workspace_id=$2 AND l.task_id=$3 AND (sqlc.arg(after_run)::text='' OR l.run_id>sqlc.arg(after_run)::text)
ORDER BY l.run_id LIMIT sqlc.arg(max_rows);

-- name: CostUnattributedRows :many
SELECT l.normalized,l.valuations,l.coverage FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id
WHERE o.organization_id=$1 AND o.workspace_id=$2 AND o.task_id=$3 AND l.run_id IS NULL ORDER BY o.id LIMIT 1001;

-- name: CostObservationRows :many
SELECT o.id,l.run_id,o.source,o.observation_id,o.revision,o.payload,COALESCE(l.valuations,'[]'::jsonb)::jsonb AS valuations,COALESCE(l.coverage,'superseded')::text AS coverage,COALESCE(l.reason,'')::text AS reason
FROM runtime_usage_observations o LEFT JOIN runtime_usage_ledger l ON l.observation_id=o.id
JOIN agent_launches launch ON launch.run_id=o.transport_run_id
WHERE o.organization_id=$1 AND o.workspace_id=$2 AND o.task_id=$3 AND (l.run_id=sqlc.arg(run_id)::text OR (l.run_id IS NULL AND o.transport_run_id=sqlc.arg(run_id)::text)) AND o.id>sqlc.arg(after_id)::bigint
ORDER BY o.id LIMIT sqlc.arg(max_rows);

-- name: RuntimeUsageValuationHistory :many
SELECT h.observation_id,h.normalized,h.valuations,o.observation_id AS native_observation_id FROM runtime_usage_valuation_history h JOIN runtime_usage_observations o ON o.id=h.observation_id
WHERE o.workspace_id=$1 AND o.task_id=$2 AND o.task_session_id=$3 AND o.source=$4 AND o.native_session_id=$5 AND o.accounting_scope=$6 AND o.epoch=$7 AND o.observation_id=ANY(sqlc.arg(observation_ids)::text[]) ORDER BY h.id;

-- name: InsertRuntimeUsageValuationHistory :exec
INSERT INTO runtime_usage_valuation_history(observation_id,normalized,valuations) VALUES($1,$2,$3) ON CONFLICT(observation_id,normalized) DO NOTHING;

-- name: CostTaskAggregate :one
SELECT (SELECT count(*) FROM agent_launches x WHERE x.organization_id=$1 AND x.workspace_id=$2 AND x.task_id=$3)::bigint AS run_count,
(SELECT count(*) FROM agent_launches x WHERE x.organization_id=$1 AND x.workspace_id=$2 AND x.task_id=$3 AND x.status NOT IN ('completed','failed'))::bigint AS active_count,
(SELECT count(*) FROM agent_launches a WHERE a.organization_id=$1 AND a.workspace_id=$2 AND a.task_id=$3 AND NOT EXISTS(SELECT 1 FROM runtime_usage_ledger u WHERE u.run_id=a.run_id))::bigint AS unavailable_count,
(SELECT count(*) FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id WHERE o.organization_id=$1 AND o.workspace_id=$2 AND o.task_id=$3 AND (l.coverage<>'complete' OR l.run_id IS NULL OR NOT EXISTS(SELECT 1 FROM task_run_cost_attribution a WHERE a.run_id=l.run_id)))::bigint AS partial_count;

-- name: CostTaskAmountTotals :many
SELECT (v->>'unit')::text AS unit,(v->>'source')::text AS source,sum((v->>'amount')::numeric)::text AS amount,
(l.run_id IS NULL OR a.run_id IS NULL) AS unattributed
FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id
LEFT JOIN task_run_cost_attribution a ON a.run_id=l.run_id
CROSS JOIN LATERAL jsonb_array_elements(l.valuations) v
WHERE o.organization_id=$1 AND o.workspace_id=$2 AND o.task_id=$3 AND v->>'amount' IS NOT NULL AND v->>'unit' IS NOT NULL
GROUP BY v->>'unit',v->>'source',(l.run_id IS NULL OR a.run_id IS NULL);

-- name: CostStageAmountTotals :many
SELECT a.workflow_id,a.stage_id,(v->>'unit')::text AS unit,(v->>'source')::text AS source,sum((v->>'amount')::numeric)::text AS amount
FROM runtime_usage_ledger l JOIN task_run_cost_attribution a ON a.run_id=l.run_id
CROSS JOIN LATERAL jsonb_array_elements(l.valuations) v
WHERE a.organization_id=$1 AND a.workspace_id=$2 AND a.task_id=$3 AND v->>'amount' IS NOT NULL AND v->>'unit' IS NOT NULL
GROUP BY a.workflow_id,a.stage_id,v->>'unit',v->>'source';

-- name: UsageTaskExists :one
SELECT EXISTS(SELECT 1 FROM tasks t JOIN workspaces w ON w.id=t.workspace_id WHERE w.organization_id=$1 AND t.workspace_id=$2 AND t.id=$3);

-- name: CostStageStates :many
SELECT a.workflow_id,a.stage_id,max(a.stage_name)::text AS stage_name,
bool_and(COALESCE(u.coverage='complete',false) AND NOT EXISTS(
 SELECT 1 FROM runtime_usage_ledger pending JOIN runtime_usage_observations evidence ON evidence.id=pending.observation_id
 WHERE pending.run_id IS NULL AND evidence.transport_run_id=a.run_id
))::boolean AS complete
FROM task_run_cost_attribution a LEFT JOIN runtime_usage_ledger u ON u.run_id=a.run_id
WHERE a.organization_id=$1 AND a.workspace_id=$2 AND a.task_id=$3
GROUP BY a.workflow_id,a.stage_id ORDER BY a.workflow_id,a.stage_id;

-- name: CostVisitRows :many
WITH visits AS (
SELECT a.workflow_id,a.stage_id,a.stage_version,max(a.stage_name)::text AS stage_name,
count(DISTINCT a.run_id)::bigint AS run_count,bool_and(COALESCE(u.coverage='complete',false) AND NOT EXISTS(
 SELECT 1 FROM runtime_usage_ledger pending JOIN runtime_usage_observations evidence ON evidence.id=pending.observation_id
 WHERE pending.run_id IS NULL AND evidence.transport_run_id=a.run_id
))::boolean AS complete
FROM task_run_cost_attribution a LEFT JOIN runtime_usage_ledger u ON u.run_id=a.run_id
WHERE a.organization_id=$1 AND a.workspace_id=$2 AND a.task_id=$3
GROUP BY a.workflow_id,a.stage_id,a.stage_version
)
SELECT visits.*,
COALESCE((SELECT jsonb_agg(jsonb_build_object('amount',totals.amount,'unit',totals.unit,'source',totals.source)) FROM (
SELECT sum((v->>'amount')::numeric)::text AS amount,(v->>'unit')::text AS unit,(v->>'source')::text AS source
FROM runtime_usage_ledger l JOIN task_run_cost_attribution a ON a.run_id=l.run_id CROSS JOIN LATERAL jsonb_array_elements(l.valuations) v
WHERE a.organization_id=$1 AND a.workspace_id=$2 AND a.task_id=$3 AND a.workflow_id=visits.workflow_id AND a.stage_id=visits.stage_id AND a.stage_version=visits.stage_version AND v->>'amount' IS NOT NULL
GROUP BY v->>'unit',v->>'source') totals),'[]'::jsonb)::jsonb AS totals
FROM visits ORDER BY workflow_id,stage_id,stage_version LIMIT 1001;
