-- +goose Up
ALTER TABLE runtime_usage_projection_jobs ADD COLUMN failure_reason text NOT NULL DEFAULT '';
ALTER TABLE runtime_usage_projection_jobs ADD COLUMN failure_evidence_id bigint;
UPDATE runtime_usage_projection_jobs
SET failure_evidence_id = nextval(pg_get_serial_sequence('runtime_usage_observations','id')),
    failure_reason = 'projection_retry_exhausted'
WHERE failed;
CREATE INDEX runtime_usage_projection_run_failures_idx
    ON runtime_usage_projection_jobs(run_id,failure_evidence_id) WHERE failed;

-- +goose Down
DROP INDEX runtime_usage_projection_run_failures_idx;
ALTER TABLE runtime_usage_projection_jobs DROP COLUMN failure_evidence_id, DROP COLUMN failure_reason;
