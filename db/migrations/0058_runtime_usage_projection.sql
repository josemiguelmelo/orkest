-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS agent_launches_task_history_idx
    ON agent_launches(organization_id,workspace_id,task_id,run_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS runtime_usage_source_sequence_idx
    ON runtime_usage_observations(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,((payload->>'sourceSequence')::bigint))
    WHERE payload->>'sourceSequence' IS NOT NULL AND payload->>'semantics'='cumulative';
ALTER TABLE runtime_usage_baselines ADD COLUMN IF NOT EXISTS checkpoint jsonb;
CREATE TABLE IF NOT EXISTS runtime_usage_projection_jobs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    run_id text NOT NULL,
    sequence bigint NOT NULL,
    task_session_id text NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    ready_at timestamptz NOT NULL DEFAULT now(),
    failed boolean NOT NULL DEFAULT false,
    UNIQUE (run_id,sequence),
    FOREIGN KEY (run_id,sequence) REFERENCES agent_launch_events(run_id,sequence) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS runtime_usage_projection_ready_idx
    ON runtime_usage_projection_jobs(ready_at,id) WHERE NOT failed;
CREATE INDEX IF NOT EXISTS runtime_usage_projection_session_idx
    ON runtime_usage_projection_jobs(task_session_id,id) WHERE NOT failed;

CREATE INDEX IF NOT EXISTS runtime_usage_projection_failed_idx
    ON runtime_usage_projection_jobs(task_session_id,id) WHERE failed;

-- +goose Down
-- Pending and failed accounting jobs are removed. Raw activity and posted accounting remain.
DROP TABLE runtime_usage_projection_jobs;
ALTER TABLE runtime_usage_baselines DROP COLUMN checkpoint;
DROP INDEX CONCURRENTLY IF EXISTS runtime_usage_source_sequence_idx;
DROP INDEX CONCURRENTLY IF EXISTS agent_launches_task_history_idx;
