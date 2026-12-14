-- +goose Up
CREATE TABLE task_run_cost_attribution (
 run_id text PRIMARY KEY REFERENCES agent_launches(run_id) ON DELETE CASCADE,
 organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
 workflow_id text NOT NULL, stage_id text NOT NULL, stage_version bigint NOT NULL,
 stage_name text NOT NULL, initial_command_id text NOT NULL DEFAULT '',
 FOREIGN KEY (workspace_id,organization_id) REFERENCES workspaces(id,organization_id) ON DELETE CASCADE,
 FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE
);
CREATE INDEX task_run_cost_scope ON task_run_cost_attribution(workspace_id,task_id,workflow_id,stage_id,stage_version);
CREATE TABLE runtime_usage_observations (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 organization_id text NOT NULL, workspace_id text NOT NULL, task_id text NOT NULL,
 task_session_id text NOT NULL, source text NOT NULL, native_session_id text NOT NULL,
 accounting_scope text NOT NULL, epoch text NOT NULL, observation_id text NOT NULL,
 revision bigint NOT NULL CHECK(revision>=0), transport_run_id text NOT NULL REFERENCES agent_launches(run_id) ON DELETE CASCADE,
 transport_sequence bigint NOT NULL, payload jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (workspace_id,organization_id) REFERENCES workspaces(id,organization_id) ON DELETE CASCADE,
 FOREIGN KEY (workspace_id,task_id) REFERENCES tasks(workspace_id,id) ON DELETE CASCADE,
 UNIQUE(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,observation_id,revision)
);
CREATE INDEX runtime_usage_source ON runtime_usage_observations(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,id);
CREATE INDEX runtime_usage_transport ON runtime_usage_observations(transport_run_id,id);
CREATE TABLE runtime_usage_ledger (
 observation_id bigint PRIMARY KEY REFERENCES runtime_usage_observations(id) ON DELETE CASCADE,
 run_id text REFERENCES agent_launches(run_id) ON DELETE CASCADE,
 normalized jsonb NOT NULL, valuations jsonb NOT NULL, coverage text NOT NULL, reason text NOT NULL DEFAULT ''
);
CREATE INDEX runtime_usage_ledger_run ON runtime_usage_ledger(run_id,observation_id);
CREATE TABLE runtime_usage_baselines (
 workspace_id text NOT NULL, task_id text NOT NULL, task_session_id text NOT NULL,
 source text NOT NULL, native_session_id text NOT NULL, accounting_scope text NOT NULL, epoch text NOT NULL,
 observation_id bigint NOT NULL REFERENCES runtime_usage_observations(id) ON DELETE CASCADE,
 payload jsonb NOT NULL,
 PRIMARY KEY(workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch)
);
CREATE TABLE runtime_usage_valuation_history (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 observation_id bigint NOT NULL REFERENCES runtime_usage_observations(id) ON DELETE CASCADE,
 normalized jsonb NOT NULL, valuations jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(observation_id,normalized)
);
-- +goose Down
-- Destructive: removes all captured usage, immutable run attribution, and valuation evidence.
DROP TABLE runtime_usage_valuation_history;
DROP TABLE runtime_usage_baselines;
DROP TABLE runtime_usage_ledger;
DROP TABLE runtime_usage_observations;
DROP TABLE task_run_cost_attribution;
