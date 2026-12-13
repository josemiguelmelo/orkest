-- +goose Up
-- Dimensions remain available on DELETE, including cascades from raw observations.
ALTER TABLE runtime_usage_ledger ADD COLUMN rollup_scope text[];

CREATE TABLE task_cost_amount_totals (
    organization_id text NOT NULL,
    workspace_id text NOT NULL,
    task_id text NOT NULL,
    workflow_id text NOT NULL,
    stage_id text NOT NULL,
    unattributed boolean NOT NULL,
    unit text NOT NULL,
    source text NOT NULL,
    amount numeric NOT NULL,
    entries bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,workflow_id,stage_id,unattributed,unit,source),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

-- Each task has one global entry and entries for runs with evidence.
CREATE TABLE task_cost_evidence_totals (
    organization_id text NOT NULL,
    workspace_id text NOT NULL,
    task_id text NOT NULL,
    run_id text NOT NULL,
    observations bigint NOT NULL,
    complete bigint NOT NULL,
    unavailable bigint NOT NULL,
    without_stage bigint NOT NULL,
    unallocated bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,run_id),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

-- +goose StatementBegin
CREATE FUNCTION set_runtime_usage_rollup_scope() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    SELECT ARRAY[o.organization_id,o.workspace_id,o.task_id,COALESCE(a.workflow_id,''),COALESCE(a.stage_id,''),o.transport_run_id]
    INTO NEW.rollup_scope
    FROM runtime_usage_observations o LEFT JOIN task_run_cost_attribution a ON a.run_id=NEW.run_id
    WHERE o.id=NEW.observation_id;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION change_runtime_usage_totals(row_data runtime_usage_ledger, direction integer) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    scope text[] := row_data.rollup_scope;
    run_key text := COALESCE(row_data.run_id,'');
    missing_stage boolean := scope[4]='';
BEGIN
    IF scope IS NULL OR NOT EXISTS (
        SELECT 1 FROM tasks WHERE workspace_id=scope[2] AND id=scope[3]
    ) THEN
        RETURN;
    END IF;
    IF direction=1 THEN
        INSERT INTO task_cost_amount_totals
        SELECT scope[1],scope[2],scope[3],scope[4],scope[5],missing_stage,v->>'unit',v->>'source',
               SUM((v->>'amount')::numeric),count(*)
        FROM jsonb_array_elements(row_data.valuations) v
        WHERE v->>'unit' IS NOT NULL AND v->>'amount' IS NOT NULL AND v->>'source' IS NOT NULL
        GROUP BY v->>'unit',v->>'source' ORDER BY v->>'unit',v->>'source'
        ON CONFLICT (organization_id,workspace_id,task_id,workflow_id,stage_id,unattributed,unit,source)
        DO UPDATE SET amount=task_cost_amount_totals.amount+EXCLUDED.amount,entries=task_cost_amount_totals.entries+EXCLUDED.entries;

        INSERT INTO task_cost_evidence_totals
        SELECT scope[1],scope[2],scope[3],key,
               (key='' OR run_key<>'')::int,
               (row_data.coverage='complete' AND (key='' OR run_key<>''))::int,
               (row_data.coverage='unavailable' AND (key='' OR run_key<>''))::int,
               (key='' AND missing_stage)::int,
               (key<>'' AND run_key='')::int
        FROM (SELECT ''::text AS key UNION ALL SELECT CASE WHEN run_key='' THEN scope[6] ELSE run_key END) keys
        ORDER BY key
        ON CONFLICT (organization_id,workspace_id,task_id,run_id) DO UPDATE SET
          observations=task_cost_evidence_totals.observations+EXCLUDED.observations,
          complete=task_cost_evidence_totals.complete+EXCLUDED.complete,
          unavailable=task_cost_evidence_totals.unavailable+EXCLUDED.unavailable,
          without_stage=task_cost_evidence_totals.without_stage+EXCLUDED.without_stage,
          unallocated=task_cost_evidence_totals.unallocated+EXCLUDED.unallocated;
    ELSE
        UPDATE task_cost_amount_totals t SET amount=t.amount-v.amount,entries=t.entries-v.entries
        FROM (
          SELECT item->>'unit' AS unit,item->>'source' AS source,SUM((item->>'amount')::numeric) AS amount,count(*) AS entries
          FROM jsonb_array_elements(row_data.valuations) item
          WHERE item->>'unit' IS NOT NULL AND item->>'amount' IS NOT NULL AND item->>'source' IS NOT NULL
          GROUP BY item->>'unit',item->>'source'
        ) v
        WHERE t.organization_id=scope[1] AND t.workspace_id=scope[2] AND t.task_id=scope[3]
          AND t.workflow_id=scope[4] AND t.stage_id=scope[5] AND t.unattributed=missing_stage AND t.unit=v.unit AND t.source=v.source;

        UPDATE task_cost_evidence_totals t SET
          observations=t.observations-(t.run_id='' OR run_key<>'')::int,
          complete=t.complete-(row_data.coverage='complete' AND (t.run_id='' OR run_key<>''))::int,
          unavailable=t.unavailable-(row_data.coverage='unavailable' AND (t.run_id='' OR run_key<>''))::int,
          without_stage=t.without_stage-(t.run_id='' AND missing_stage)::int,
          unallocated=t.unallocated-(t.run_id<>'' AND run_key='')::int
        WHERE t.organization_id=scope[1] AND t.workspace_id=scope[2] AND t.task_id=scope[3]
          AND t.run_id IN ('',CASE WHEN run_key='' THEN scope[6] ELSE run_key END);
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION maintain_runtime_usage_totals() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP<>'INSERT' THEN
        PERFORM change_runtime_usage_totals(OLD,-1);
    END IF;
    IF TG_OP<>'DELETE' THEN
        PERFORM change_runtime_usage_totals(NEW,1);
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- Backfill in sets. Replaying a large ledger through row triggers would
-- repeatedly update the same totals inside the migration transaction.
WITH scopes AS (
    SELECT l.observation_id,ARRAY[o.organization_id,o.workspace_id,o.task_id,
        COALESCE(a.workflow_id,''),COALESCE(a.stage_id,''),o.transport_run_id] AS scope
    FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id
    LEFT JOIN task_run_cost_attribution a ON a.run_id=l.run_id
)
UPDATE runtime_usage_ledger l SET rollup_scope=scopes.scope FROM scopes WHERE l.observation_id=scopes.observation_id;

INSERT INTO task_cost_amount_totals
SELECT rollup_scope[1],rollup_scope[2],rollup_scope[3],rollup_scope[4],rollup_scope[5],rollup_scope[4]='',
       v->>'unit',v->>'source',sum((v->>'amount')::numeric),count(*)
FROM runtime_usage_ledger CROSS JOIN LATERAL jsonb_array_elements(valuations) v
WHERE v->>'unit' IS NOT NULL AND v->>'amount' IS NOT NULL AND v->>'source' IS NOT NULL
GROUP BY rollup_scope[1],rollup_scope[2],rollup_scope[3],rollup_scope[4],rollup_scope[5],v->>'unit',v->>'source';

INSERT INTO task_cost_evidence_totals
SELECT rollup_scope[1],rollup_scope[2],rollup_scope[3],keys.run_key,
       count(*) FILTER(WHERE keys.run_key='' OR l.run_id IS NOT NULL),
       count(*) FILTER(WHERE l.coverage='complete' AND (keys.run_key='' OR l.run_id IS NOT NULL)),
       count(*) FILTER(WHERE l.coverage='unavailable' AND (keys.run_key='' OR l.run_id IS NOT NULL)),
       count(*) FILTER(WHERE keys.run_key='' AND rollup_scope[4]=''),
       count(*) FILTER(WHERE keys.run_key<>'' AND l.run_id IS NULL)
FROM runtime_usage_ledger l
CROSS JOIN LATERAL (VALUES (''::text),(COALESCE(l.run_id,l.rollup_scope[6]))) AS keys(run_key)
GROUP BY rollup_scope[1],rollup_scope[2],rollup_scope[3],keys.run_key;

CREATE TRIGGER runtime_usage_rollup_scope BEFORE INSERT OR UPDATE ON runtime_usage_ledger
FOR EACH ROW EXECUTE FUNCTION set_runtime_usage_rollup_scope();
CREATE TRIGGER runtime_usage_rollup_totals AFTER INSERT OR UPDATE OR DELETE ON runtime_usage_ledger
FOR EACH ROW EXECUTE FUNCTION maintain_runtime_usage_totals();

-- +goose Down
DROP TRIGGER runtime_usage_rollup_totals ON runtime_usage_ledger;
DROP TRIGGER runtime_usage_rollup_scope ON runtime_usage_ledger;
DROP FUNCTION maintain_runtime_usage_totals();
DROP FUNCTION change_runtime_usage_totals(runtime_usage_ledger,integer);
DROP FUNCTION set_runtime_usage_rollup_scope();
DROP TABLE task_cost_evidence_totals;
DROP TABLE task_cost_amount_totals;
ALTER TABLE runtime_usage_ledger DROP COLUMN rollup_scope;
