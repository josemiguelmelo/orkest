-- +goose Up
ALTER TABLE runtime_usage_projection_jobs ADD COLUMN organization_id text, ADD COLUMN workspace_id text, ADD COLUMN task_id text;
UPDATE runtime_usage_projection_jobs j SET organization_id=l.organization_id,workspace_id=l.workspace_id,task_id=l.task_id
FROM agent_launches l WHERE l.run_id=j.run_id;
ALTER TABLE runtime_usage_projection_jobs
  ALTER COLUMN organization_id SET NOT NULL, ALTER COLUMN workspace_id SET NOT NULL, ALTER COLUMN task_id SET NOT NULL;
CREATE INDEX runtime_usage_projection_task_idx ON runtime_usage_projection_jobs(organization_id,workspace_id,task_id);

-- +goose StatementBegin
CREATE FUNCTION set_runtime_usage_job_scope() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    SELECT organization_id,workspace_id,task_id INTO NEW.organization_id,NEW.workspace_id,NEW.task_id
    FROM agent_launches WHERE run_id=NEW.run_id;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER runtime_usage_job_scope BEFORE INSERT ON runtime_usage_projection_jobs
FOR EACH ROW EXECUTE FUNCTION set_runtime_usage_job_scope();

CREATE TABLE task_cost_run_counts (
    organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
    status text NOT NULL, runs bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,status),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

CREATE TABLE task_cost_stage_counts (
    organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
    workflow_id text NOT NULL, stage_id text NOT NULL, runs bigint NOT NULL, visits bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,workflow_id,stage_id),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

CREATE TABLE task_cost_visit_run_counts (
    organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
    workflow_id text NOT NULL, stage_id text NOT NULL, stage_version bigint NOT NULL, runs bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

CREATE TABLE task_cost_stage_evidence_totals (
    organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
    workflow_id text NOT NULL, stage_id text NOT NULL,
    observed_runs bigint NOT NULL, incomplete bigint NOT NULL, unallocated bigint NOT NULL,
    PRIMARY KEY (organization_id,workspace_id,task_id,workflow_id,stage_id),
    FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);

ALTER TABLE task_cost_evidence_totals ADD COLUMN observed_runs bigint NOT NULL DEFAULT 0;
CREATE INDEX task_run_cost_stage_names_idx
ON task_run_cost_attribution(organization_id,workspace_id,task_id,workflow_id,stage_id,stage_name DESC);

-- +goose StatementBegin
CREATE FUNCTION maintain_task_cost_run_counts() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP='UPDATE' AND NEW.status=OLD.status THEN
        RETURN NULL;
    END IF;
    IF TG_OP<>'INSERT' AND EXISTS (SELECT 1 FROM tasks WHERE workspace_id=OLD.workspace_id AND id=OLD.task_id) THEN
        UPDATE task_cost_run_counts SET runs=runs-1
        WHERE organization_id=OLD.organization_id AND workspace_id=OLD.workspace_id AND task_id=OLD.task_id AND status=OLD.status;
    END IF;
    IF TG_OP<>'DELETE' THEN
        INSERT INTO task_cost_run_counts
        SELECT NEW.organization_id,NEW.workspace_id,NEW.task_id,NEW.status,1
        FROM tasks WHERE workspace_id=NEW.workspace_id AND id=NEW.task_id
        ON CONFLICT (organization_id,workspace_id,task_id,status) DO UPDATE SET runs=task_cost_run_counts.runs+1;
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION change_task_cost_stage_evidence(
    stage_row task_run_cost_attribution, observed_delta bigint, incomplete_delta bigint, unallocated_delta bigint
) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF stage_row.run_id IS NULL OR (observed_delta=0 AND incomplete_delta=0 AND unallocated_delta=0) THEN
        RETURN;
    END IF;
    IF observed_delta<=0 AND incomplete_delta<=0 AND unallocated_delta<=0 THEN
        -- Cascades may already have removed the task's aggregate rows.
        UPDATE task_cost_stage_evidence_totals
        SET observed_runs=observed_runs+observed_delta,incomplete=incomplete+incomplete_delta,unallocated=unallocated+unallocated_delta
        WHERE organization_id=stage_row.organization_id AND workspace_id=stage_row.workspace_id AND task_id=stage_row.task_id
          AND workflow_id=stage_row.workflow_id AND stage_id=stage_row.stage_id;
    ELSE
        INSERT INTO task_cost_stage_evidence_totals VALUES (
          stage_row.organization_id,stage_row.workspace_id,stage_row.task_id,stage_row.workflow_id,stage_row.stage_id,
          observed_delta,incomplete_delta,unallocated_delta
        )
        ON CONFLICT (organization_id,workspace_id,task_id,workflow_id,stage_id) DO UPDATE SET
          observed_runs=task_cost_stage_evidence_totals.observed_runs+EXCLUDED.observed_runs,
          incomplete=task_cost_stage_evidence_totals.incomplete+EXCLUDED.incomplete,
          unallocated=task_cost_stage_evidence_totals.unallocated+EXCLUDED.unallocated;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION maintain_task_cost_stage_counts() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    scope task_run_cost_attribution;
    evidence task_cost_evidence_totals;
    visit_runs bigint;
    direction integer;
BEGIN
    IF TG_OP='INSERT' THEN
        scope := NEW;
        direction := 1;
        INSERT INTO task_cost_visit_run_counts VALUES (
          scope.organization_id,scope.workspace_id,scope.task_id,scope.workflow_id,scope.stage_id,scope.stage_version,1
        )
        ON CONFLICT (organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version)
        DO UPDATE SET runs=task_cost_visit_run_counts.runs+1 RETURNING runs INTO visit_runs;
        INSERT INTO task_cost_stage_counts VALUES (
          scope.organization_id,scope.workspace_id,scope.task_id,scope.workflow_id,scope.stage_id,1,(visit_runs=1)::int
        )
        ON CONFLICT (organization_id,workspace_id,task_id,workflow_id,stage_id) DO UPDATE SET
          runs=task_cost_stage_counts.runs+1,visits=task_cost_stage_counts.visits+EXCLUDED.visits;
    ELSE
        scope := OLD;
        IF NOT EXISTS (SELECT 1 FROM tasks WHERE workspace_id=scope.workspace_id AND id=scope.task_id) THEN
            RETURN NULL;
        END IF;
        direction := -1;
        UPDATE task_cost_visit_run_counts SET runs=runs-1
        WHERE organization_id=scope.organization_id AND workspace_id=scope.workspace_id AND task_id=scope.task_id
          AND workflow_id=scope.workflow_id AND stage_id=scope.stage_id AND stage_version=scope.stage_version
        RETURNING runs INTO visit_runs;
        UPDATE task_cost_stage_counts SET runs=runs-1,visits=visits-(COALESCE(visit_runs,1)=0)::int
        WHERE organization_id=scope.organization_id AND workspace_id=scope.workspace_id AND task_id=scope.task_id
          AND workflow_id=scope.workflow_id AND stage_id=scope.stage_id;
    END IF;
    SELECT * INTO evidence FROM task_cost_evidence_totals
    WHERE organization_id=scope.organization_id AND workspace_id=scope.workspace_id AND task_id=scope.task_id AND run_id=scope.run_id;
    IF FOUND THEN
        PERFORM change_task_cost_stage_evidence(scope,direction*(evidence.observations>0)::int,
          direction*(evidence.observations-evidence.complete),direction*evidence.unallocated);
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION maintain_task_cost_run_evidence() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    scope task_run_cost_attribution;
    observed_delta bigint := (NEW.observations>0)::int-COALESCE((OLD.observations>0)::int,0);
    incomplete_delta bigint := NEW.observations-NEW.complete-COALESCE(OLD.observations-OLD.complete,0);
    unallocated_delta bigint := NEW.unallocated-COALESCE(OLD.unallocated,0);
BEGIN
    IF observed_delta<>0 THEN
        UPDATE task_cost_evidence_totals SET observed_runs=observed_runs+observed_delta
        WHERE organization_id=NEW.organization_id AND workspace_id=NEW.workspace_id AND task_id=NEW.task_id AND run_id='';
    END IF;
    SELECT * INTO scope FROM task_run_cost_attribution WHERE run_id=NEW.run_id;
    PERFORM change_task_cost_stage_evidence(scope,observed_delta,incomplete_delta,unallocated_delta);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

INSERT INTO task_cost_run_counts
SELECT l.organization_id,l.workspace_id,l.task_id,l.status,count(*)
FROM agent_launches l JOIN tasks t ON t.workspace_id=l.workspace_id AND t.id=l.task_id
GROUP BY l.organization_id,l.workspace_id,l.task_id,l.status;

INSERT INTO task_cost_visit_run_counts
SELECT organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version,count(*)
FROM task_run_cost_attribution GROUP BY organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version;

INSERT INTO task_cost_stage_counts
SELECT organization_id,workspace_id,task_id,workflow_id,stage_id,sum(runs),count(*)
FROM task_cost_visit_run_counts GROUP BY organization_id,workspace_id,task_id,workflow_id,stage_id;

INSERT INTO task_cost_stage_evidence_totals
SELECT a.organization_id,a.workspace_id,a.task_id,a.workflow_id,a.stage_id,count(*) FILTER(WHERE e.observations>0),
       sum(e.observations-e.complete),sum(e.unallocated)
FROM task_run_cost_attribution a JOIN task_cost_evidence_totals e
ON e.organization_id=a.organization_id AND e.workspace_id=a.workspace_id AND e.task_id=a.task_id AND e.run_id=a.run_id
GROUP BY a.organization_id,a.workspace_id,a.task_id,a.workflow_id,a.stage_id;

UPDATE task_cost_evidence_totals t SET observed_runs=counts.observed_runs FROM (
    SELECT organization_id,workspace_id,task_id,count(*) AS observed_runs FROM task_cost_evidence_totals
    WHERE run_id<>'' AND observations>0 GROUP BY organization_id,workspace_id,task_id
) counts WHERE t.run_id='' AND t.organization_id=counts.organization_id AND t.workspace_id=counts.workspace_id AND t.task_id=counts.task_id;

CREATE TRIGGER task_cost_launch_counts AFTER INSERT OR DELETE OR UPDATE OF status ON agent_launches
FOR EACH ROW EXECUTE FUNCTION maintain_task_cost_run_counts();
CREATE TRIGGER task_cost_stage_counts AFTER INSERT OR DELETE ON task_run_cost_attribution
FOR EACH ROW EXECUTE FUNCTION maintain_task_cost_stage_counts();
CREATE TRIGGER task_cost_run_evidence AFTER INSERT OR UPDATE OF observations,complete,unallocated ON task_cost_evidence_totals
FOR EACH ROW WHEN (NEW.run_id<>'') EXECUTE FUNCTION maintain_task_cost_run_evidence();

-- +goose Down
DROP TRIGGER task_cost_run_evidence ON task_cost_evidence_totals;
DROP TRIGGER task_cost_stage_counts ON task_run_cost_attribution;
DROP TRIGGER task_cost_launch_counts ON agent_launches;
DROP FUNCTION maintain_task_cost_run_evidence();
DROP FUNCTION maintain_task_cost_stage_counts();
DROP FUNCTION change_task_cost_stage_evidence(task_run_cost_attribution,bigint,bigint,bigint);
DROP FUNCTION maintain_task_cost_run_counts();
DROP INDEX task_run_cost_stage_names_idx;
ALTER TABLE task_cost_evidence_totals DROP COLUMN observed_runs;
DROP TABLE task_cost_stage_evidence_totals,task_cost_visit_run_counts,task_cost_stage_counts,task_cost_run_counts;
DROP TRIGGER runtime_usage_job_scope ON runtime_usage_projection_jobs;
DROP FUNCTION set_runtime_usage_job_scope();
DROP INDEX runtime_usage_projection_task_idx;
ALTER TABLE runtime_usage_projection_jobs DROP COLUMN organization_id,DROP COLUMN workspace_id,DROP COLUMN task_id;
