package postgres

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/josemiguelmelo/orkest/internal/platform/ids"
	"github.com/josemiguelmelo/orkest/internal/server/orchestration"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	taskmodel "github.com/josemiguelmelo/orkest/internal/server/task/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

func TestPostgresRepositoriesRuntimeUsage(t *testing.T) {
	ctx := context.Background()
	dsn, err := connectionStringFromEnvironment()
	if err != nil {
		if os.Getenv("DATABASE_URL") == "" {
			t.Skip("PostgreSQL connection settings required")
		}
		t.Fatal(err)
	}
	db, err := initialize(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	next := func() string {
		id, err := ids.NewUUID()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	user, err := NewUserPostgresRepository(db).RegisterUser(ctx, next(), "usage-owner", "usage@example.test")
	if err != nil {
		t.Fatal(err)
	}
	defer deleteTestUser(t, db, user.ID)
	org, err := NewOrganizationPostgresRepository(db).CreateOrganization(ctx, next(), user.ID, "Usage qualification")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.pool.Exec(ctx, `DELETE FROM organizations WHERE id=$1`, org.ID) }()
	workspace := next()
	if _, err = NewWorkspacePostgresRepository(db).CreateWorkspace(ctx, workspace, org.ID, "Usage"); err != nil {
		t.Fatal(err)
	}
	task, err := createWorkflowTask(ctx, NewTaskPostgresRepository(db), next(), workspace, taskmodel.TaskInput{WorkflowID: workspace, Title: "Usage", Status: "in_progress", Labels: []string{}, RepositoryIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	repo := NewAgentLaunchPostgresRepository(db, nil)
	save := func(repository *AgentLaunchPostgresRepository, event runmodel.Event) error {
		if err := repository.SaveEvent(ctx, event); err != nil {
			return err
		}
		for {
			processed, err := repository.ProjectNextUsage(ctx)
			if err != nil || !processed {
				return err
			}
		}
	}
	costs := NewTaskCostPostgresRepository(db)
	scope := costmodel.Scope{OrganizationID: org.ID, WorkspaceID: workspace, TaskID: task.ID}
	config := runmodel.RunConfig{RuntimeConfig: runmodel.RuntimeConfig{OrganizationID: org.ID, WorkspaceID: workspace, TaskID: task.ID, TaskSessionID: next(), RunID: next()}, InitialCommandID: next(), InitialPrompt: "start"}
	if err = repo.ReserveSessionRun(ctx, config, task.StageVersion); err != nil {
		t.Fatal(err)
	}
	event := func(runID string, seq uint64, nativeSequence int64, amount string) runmodel.Event {
		return runmodel.Event{RunID: runID, Sequence: seq, Payload: runmodel.AgentActivityEvent{RunID: runID, Sequence: seq, Type: runmodel.EventUsageObserved, OrganizationID: org.ID, WorkspaceID: workspace, TaskID: task.ID, TaskSessionID: config.TaskSessionID, SessionID: "native", Usage: &runmodel.UsageObservation{Source: "fixture", NativeSessionID: "native", ObservationID: runID, SourceSequence: &nativeSequence, Scope: "session", Semantics: "cumulative", OriginRunID: runID, Runtime: "opencode", ObservedAt: time.Now(), Completeness: "complete", Amount: amount, Unit: "USD", BaselineKnown: true}}}
	}
	first := event(config.RunID, 1, 1, "0.25")
	var wg sync.WaitGroup
	failures := make(chan error, 4)
	for range 4 {
		wg.Go(func() { failures <- repo.SaveEvent(ctx, first) })
	}
	wg.Wait()
	close(failures)
	for err = range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	var queued, projected int
	if err = db.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM runtime_usage_projection_jobs WHERE run_id=$1),
		(SELECT count(*) FROM runtime_usage_ledger WHERE run_id=$1)`, config.RunID).Scan(&queued, &projected); err != nil || queued != 1 || projected != 0 {
		t.Fatalf("activity did not commit independently: queued=%d projected=%d err=%v", queued, projected, err)
	}
	for range 4 {
		wg.Go(func() {
			if _, e := repo.ProjectNextUsage(ctx); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	if err = db.pool.QueryRow(ctx, `SELECT count(*) FROM runtime_usage_ledger WHERE run_id=$1`, config.RunID).Scan(&projected); err != nil || projected != 1 {
		t.Fatalf("overlapping projection: rows=%d err=%v", projected, err)
	}
	duplicate := first
	duplicateValue := *first.Payload.Usage
	duplicate.Payload.Usage = &duplicateValue
	duplicate.Payload.Usage.ObservationID = "transport-duplicate"
	duplicate.Payload.Usage.Amount = "100"
	if err = save(repo, duplicate); err != nil {
		t.Fatal(err)
	}
	if _, err = db.pool.Exec(ctx, `UPDATE tasks SET status='in_review' WHERE workspace_id=$1 AND id=$2`, workspace, task.ID); err != nil {
		t.Fatal(err)
	}
	var snapshot string
	if err = db.pool.QueryRow(ctx, `SELECT stage_id FROM task_run_cost_attribution WHERE run_id=$1`, config.RunID).Scan(&snapshot); err != nil || snapshot != "in_progress" {
		t.Fatalf("moving task rewrote run snapshot: %s %v", snapshot, err)
	}
	if err = repo.SetLaunchStatus(ctx, orchestration.PlanLaunchStatus(config.RunID, runmodel.LaunchFailed)); err != nil {
		t.Fatal(err)
	}
	secondConfig := config
	secondConfig.RunID = next()
	secondConfig.RestoreSession = true
	secondConfig.InitialCommandID = next()
	if err = repo.ReserveSessionRun(ctx, secondConfig, 0); err != nil {
		t.Fatal(err)
	}
	second := event(secondConfig.RunID, 1, 2, "0.60")
	second.Payload.Usage.BaselineKnown = false
	if err = save(repo, second); err != nil {
		t.Fatal(err)
	}
	if err = repo.SetLaunchStatus(ctx, orchestration.PlanLaunchStatus(secondConfig.RunID, runmodel.LaunchFailed)); err != nil {
		t.Fatal(err)
	}
	if _, err = db.pool.Exec(ctx, `UPDATE tasks SET status='in_progress' WHERE workspace_id=$1 AND id=$2`, workspace, task.ID); err != nil {
		t.Fatal(err)
	}
	thirdConfig := secondConfig
	thirdConfig.RunID = next()
	thirdConfig.InitialCommandID = next()
	if err = repo.ReserveSessionRun(ctx, thirdConfig, 0); err != nil {
		t.Fatal(err)
	}
	third := event(thirdConfig.RunID, 1, 3, "0.90")
	third.Payload.Usage.BaselineKnown = false
	if err = save(repo, third); err != nil {
		t.Fatal(err)
	}
	summary, err := costs.Summary(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary.Totals) != 1 || summary.Totals[0].Amount != "0.9" || len(summary.Stages) != 2 {
		t.Fatalf("bad task total: %+v", summary)
	}
	var dev costmodel.Stage
	for _, stage := range summary.Stages {
		if stage.StageID == "in_progress" {
			dev = stage
		}
	}
	if len(dev.Visits) != 2 || dev.Totals[0].Amount != "0.55" {
		t.Fatalf("reentry merged visits: %+v", dev)
	}
	// A corrected older sample reallocates neighboring intervals without rebilling the session.
	var firstVersion string
	if err = db.pool.QueryRow(ctx, `SELECT xmin::text FROM runtime_usage_ledger WHERE run_id=$1`, config.RunID).Scan(&firstVersion); err != nil {
		t.Fatal(err)
	}
	second.Sequence = 2
	second.Payload.Sequence = 2
	second.Payload.Usage.Revision = 1
	second.Payload.Usage.Amount = "0.65"
	if err = save(repo, second); err != nil {
		t.Fatal(err)
	}
	var unchangedVersion string
	if err = db.pool.QueryRow(ctx, `SELECT xmin::text FROM runtime_usage_ledger WHERE run_id=$1`, config.RunID).Scan(&unchangedVersion); err != nil || unchangedVersion != firstVersion {
		t.Fatal("correction rewrote an unaffected interval", firstVersion, unchangedVersion, err)
	}
	summary, err = costs.Summary(ctx, scope)
	if err != nil || summary.Totals[0].Amount != "0.9" {
		t.Fatalf("correction rebilled: %+v %v", summary, err)
	}
	for _, stage := range summary.Stages {
		if stage.StageID == "in_review" && stage.Totals[0].Amount != "0.4" {
			t.Fatalf("correction not reflected: %+v", stage)
		}
	}
	// A failed activity commit rolls the cursor and accounting job back together.
	if _, err = db.pool.Exec(ctx, `CREATE FUNCTION runtime_usage_fixture_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.event->>'error'='fixture_fail_cursor' THEN RAISE EXCEPTION 'fixture ingestion failure'; END IF; RETURN NEW; END $$; CREATE CONSTRAINT TRIGGER runtime_usage_fixture_failure AFTER INSERT ON agent_launch_events DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION runtime_usage_fixture_failure()`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.pool.Exec(ctx, `DROP TRIGGER runtime_usage_fixture_failure ON agent_launch_events; DROP FUNCTION runtime_usage_fixture_failure()`)
	}()
	failed := event(thirdConfig.RunID, 2, 4, "1.00")
	failed.Payload.Usage.ObservationID = "after-crash"
	failed.Payload.Error = "fixture_fail_cursor"
	if err = save(repo, failed); err == nil {
		t.Fatal("ingestion failure succeeded")
	}
	var count int
	if err = db.pool.QueryRow(ctx, `SELECT count(*) FROM runtime_usage_observations WHERE observation_id='after-crash' AND workspace_id=$1`, workspace).Scan(&count); err != nil || count != 0 {
		t.Fatal("ledger survived failed cursor transaction", count, err)
	}
	var cursor int64
	if err = db.pool.QueryRow(ctx, `SELECT last_sequence FROM agent_launches WHERE run_id=$1`, thirdConfig.RunID).Scan(&cursor); err != nil || cursor != 1 {
		t.Fatal("cursor moved on rollback", cursor, err)
	}
	failed.Payload.Error = ""
	if err = save(repo, failed); err != nil {
		t.Fatal(err)
	}
	// The source baseline survives recreated repository instances and delayed native ordering.
	restarted := NewAgentLaunchPostgresRepository(db, nil)
	late := event(thirdConfig.RunID, 3, 6, "1.40")
	late.Payload.Usage.ObservationID = "late-6"
	late.Payload.Usage.BaselineKnown = false
	if err = save(restarted, late); err != nil {
		t.Fatal(err)
	}
	middle := event(thirdConfig.RunID, 4, 5, "1.20")
	middle.Payload.Usage.ObservationID = "late-5"
	middle.Payload.Usage.BaselineKnown = false
	if err = save(restarted, middle); err != nil {
		t.Fatal(err)
	}
	summary, err = costs.Summary(ctx, scope)
	if err != nil || len(summary.Totals) != 1 || summary.Totals[0].Amount != "1.4" {
		t.Fatal("out-of-order report rebilled baseline", summary, err)
	}
	// Direct and scheduled executions share activity transport but are outside task costs.
	external := event(thirdConfig.RunID, 5, 7, "2")
	external.Payload.TaskID = "not-a-task"
	external.Payload.TaskSessionID = "not-a-task-session"
	external.Payload.SessionID = ""
	if err = save(restarted, external); err != nil {
		t.Fatal("taskless usage blocked activity", err)
	}

	page, err := costs.Runs(ctx, scope, "", 1)
	if err != nil || len(page.Runs) != 1 || page.NextCursor == "" {
		t.Fatal("pagination", page, err)
	}
	foreign := scope
	foreign.WorkspaceID = next()
	hidden, err := costs.Summary(ctx, foreign)
	if err != nil || hidden.RunCount != 0 || len(hidden.Totals) != 0 {
		t.Fatal("cross-workspace summary leak", hidden, err)
	}
	observations, err := costs.Observations(ctx, foreign, thirdConfig.RunID, "", 10)
	if err != nil || len(observations.Observations) != 0 {
		t.Fatal("cross-workspace observations leak", err)
	}
	// More than 1,000 runs in one visit must not truncate any displayed totals/counts.
	bulkPrefix := "bulk-" + next() + "-"
	if _, err = db.pool.Exec(ctx, `INSERT INTO agent_launches(run_id,organization_id,workspace_id,task_id,task_session_id,status,stage_version) SELECT $1||n::text,$2,$3,$4,$5,'failed',3 FROM generate_series(1,1001) n`, bulkPrefix, org.ID, workspace, task.ID, config.TaskSessionID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.pool.Exec(ctx, `INSERT INTO task_run_cost_attribution(run_id,organization_id,workspace_id,task_id,workflow_id,stage_id,stage_version,stage_name) SELECT run_id,organization_id,workspace_id,task_id,$1,'in_progress',3,'In progress' FROM agent_launches WHERE workspace_id=$1 AND task_id=$2 AND run_id LIKE $3`, workspace, task.ID, bulkPrefix+"%"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.pool.Exec(ctx, `WITH observations AS (INSERT INTO runtime_usage_observations(organization_id,workspace_id,task_id,task_session_id,source,native_session_id,accounting_scope,epoch,observation_id,revision,transport_run_id,transport_sequence,payload) SELECT organization_id,workspace_id,task_id,task_session_id,'bulk','bulk','request','',run_id,0,run_id,1,'{}'::jsonb FROM agent_launches WHERE workspace_id=$1 AND task_id=$2 AND run_id LIKE $3 RETURNING id,transport_run_id) INSERT INTO runtime_usage_ledger(observation_id,run_id,normalized,valuations,coverage) SELECT id,transport_run_id,'{}'::jsonb,'[{"amount":"0.01","unit":"USD","source":"reported"}]'::jsonb,'complete' FROM observations`, workspace, task.ID, bulkPrefix+"%"); err != nil {
		t.Fatal(err)
	}
	summary, err = costs.Summary(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	if summary.RunCount != 1004 || summary.Truncated || summary.Totals[0].Amount != "11.41" {
		t.Fatal("summary truncated runs within one visit", summary)
	}
	var fullVisit costmodel.Visit
	for _, stage := range summary.Stages {
		if stage.StageID == "in_progress" {
			for _, visit := range stage.Visits {
				if visit.StageVersion == 3 {
					fullVisit = visit
				}
			}
		}
	}
	if fullVisit.RunCount != 1002 || len(fullVisit.Totals) != 1 || fullVisit.Totals[0].Amount != "10.76" {
		t.Fatal("visit did not include all runs", fullVisit)
	}
	overview, err := costs.Overview(ctx, scope)
	if err != nil || overview.RunCount != summary.RunCount || overview.Coverage != summary.Coverage ||
		!reflect.DeepEqual(overview.Totals, summary.Totals) {
		t.Fatalf("compact summary diverged from summary: %+v %v", overview, err)
	}
	for i, stage := range overview.Stages {
		var expected costmodel.Stage
		for _, fullStage := range summary.Stages {
			if fullStage.WorkflowID == stage.WorkflowID && fullStage.StageID == stage.StageID {
				expected = fullStage
				break
			}
		}
		if expected.Coverage != stage.Coverage || !reflect.DeepEqual(stage.Totals, expected.Totals) ||
			stage.VisitCount != int64(len(expected.Visits)) || len(stage.Visits) != 0 {
			t.Fatalf("compact stage %d diverged: %+v vs %+v", i, stage, expected)
		}
	}
	visits, err := costs.Visits(ctx, scope, workspace, "in_progress", nil, 1)
	if err != nil || len(visits.Visits) != 1 || visits.NextCursor == "" {
		t.Fatalf("indexed first visit page: %+v %v", visits, err)
	}
	after, err := strconv.ParseInt(visits.NextCursor, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	visits, err = costs.Visits(ctx, scope, workspace, "in_progress", &after, 1)
	if err != nil || len(visits.Visits) != 1 || visits.Visits[0].StageVersion != fullVisit.StageVersion || visits.NextCursor != "" {
		t.Fatalf("visit cursor did not advance: %+v %v", visits, err)
	}
	// Distinct observations claiming one native position must not turn a lower
	// conflicting counter into an inflated following interval. Ingestion also
	// removes the earlier allocation when the conflict arrives later.
	for i, sample := range []struct {
		position int64
		amount   string
	}{{1, "0.10"}, {2, "0.12"}, {2, "0.08"}, {3, "0.15"}} {
		value := event(thirdConfig.RunID, uint64(6+i), sample.position, sample.amount)
		value.Payload.Usage.Source = "conflicting-positions"
		value.Payload.Usage.ObservationID = next()
		value.Payload.Usage.BaselineKnown = i == 0
		if err = save(restarted, value); err != nil {
			t.Fatal(err)
		}
	}
	summary, err = costs.Summary(ctx, scope)
	if err != nil || len(summary.Totals) != 1 || summary.Totals[0].Amount != "11.56" || summary.Coverage != "partial" {
		t.Fatal("conflicting native positions inflated ledger", summary, err)
	}
	// Independent request deltas must neither rebuild nor update earlier ledger
	// rows. xmin detects UPDATEs as well as DELETE/reinsert rebuilds.
	firstDelta := event(thirdConfig.RunID, 10, 1, "0.01")
	firstDelta.Payload.Usage.Source = "incremental-deltas"
	firstDelta.Payload.Usage.Semantics = "delta"
	firstDelta.Payload.Usage.ObservationID = next()
	if err = save(repo, firstDelta); err != nil {
		t.Fatal(err)
	}
	version := func(identity string) string {
		t.Helper()
		var value string
		if e := db.pool.QueryRow(ctx, `SELECT l.xmin::text FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id WHERE o.workspace_id=$1 AND o.source='incremental-deltas' AND o.observation_id=$2`, workspace, identity).Scan(&value); e != nil {
			t.Fatal(e)
		}
		return value
	}
	initialVersion := version(firstDelta.Payload.Usage.ObservationID)
	var neighbor string
	for i := range 20 {
		value := event(thirdConfig.RunID, uint64(11+i), int64(i+2), "0.01")
		value.Payload.Usage.Source = "incremental-deltas"
		value.Payload.Usage.Semantics = "delta"
		value.Payload.Usage.ObservationID = next()
		neighbor = value.Payload.Usage.ObservationID
		if err = save(repo, value); err != nil {
			t.Fatal(err)
		}
	}
	if version(firstDelta.Payload.Usage.ObservationID) != initialVersion {
		t.Fatal("request deltas rewrote unrelated source history")
	}
	neighborVersion := version(neighbor)
	firstDelta.Sequence, firstDelta.Payload.Sequence = 31, 31
	firstDelta.Payload.Usage.Revision++
	firstDelta.Payload.Usage.Amount = "0.02"
	if err = save(repo, firstDelta); err != nil {
		t.Fatal(err)
	}
	if version(neighbor) != neighborVersion {
		t.Fatal("request correction rewrote unrelated delta")
	}

	// Invalid accounting remains visible and cannot fence subsequent activity.
	broken := firstDelta
	broken.Sequence, broken.Payload.Sequence = 32, 32
	invalid := *firstDelta.Payload.Usage
	invalid.ObservationID = ""
	broken.Payload.Usage = &invalid
	if err = repo.SaveEvent(ctx, broken); err != nil {
		t.Fatal(err)
	}
	processed, projectErr := repo.ProjectNextUsage(ctx)
	if !processed || !errors.Is(projectErr, taskcost.ErrInvalidUsage) {
		t.Fatalf("invalid projection: processed=%v err=%v", processed, projectErr)
	}
	evidence, err := costs.Observations(ctx, scope, thirdConfig.RunID, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	foundFailure := false
	for _, row := range evidence.Observations {
		if row.Source == "usage_projection" && row.ObservationID == "32" && row.Reason == "invalid_usage" {
			foundFailure = true
		}
	}
	if !foundFailure {
		t.Fatal("invalid job was missing from scoped usage evidence")
	}
	for i, sample := range []struct{ counter, amount, reason string }{
		{counter: "1.50", amount: "0.1"},
		{counter: "1.75", reason: "earlier_projection_failed"},
		{counter: "2.00", amount: "0.25"},
	} {
		if i == 1 {
			gap := event(thirdConfig.RunID, 34, 8, "1.60")
			gap.Payload.Usage.ObservationID = ""
			if err = save(restarted, gap); !errors.Is(err, taskcost.ErrInvalidUsage) {
				t.Fatalf("expected a failed cumulative report: %v", err)
			}
		}
		seq := uint64(33 + 2*i)
		value := event(thirdConfig.RunID, seq, int64(7+2*i), sample.counter)
		value.Payload.Usage.ObservationID = next()
		value.Payload.Usage.BaselineKnown = false
		if err = save(restarted, value); err != nil {
			t.Fatal(err)
		}
		var amount, reason string
		if err = db.pool.QueryRow(ctx, `SELECT COALESCE(l.normalized->>'amount', ''), l.reason
			FROM runtime_usage_ledger l JOIN runtime_usage_observations o ON o.id=l.observation_id
			WHERE o.workspace_id=$1 AND o.observation_id=$2`, workspace, value.Payload.Usage.ObservationID).Scan(&amount, &reason); err != nil || amount != sample.amount || reason != sample.reason {
			t.Fatalf("projection after a failed job at sequence %d: amount=%q reason=%q err=%v", seq, amount, reason, err)
		}
	}

	// A total projection deadline can abort the connection before retry bookkeeping.
	if _, err = db.pool.Exec(ctx, `
		CREATE FUNCTION runtime_usage_fixture_timeout() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.source='fixture-timeout' THEN PERFORM pg_sleep(3); END IF;
			RETURN NEW;
		END $$;
		CREATE TRIGGER runtime_usage_fixture_timeout BEFORE INSERT ON runtime_usage_observations
		FOR EACH ROW EXECUTE FUNCTION runtime_usage_fixture_timeout();
	`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.pool.Exec(ctx, `DROP TRIGGER runtime_usage_fixture_timeout ON runtime_usage_observations; DROP FUNCTION runtime_usage_fixture_timeout()`)
	}()
	slow := event(thirdConfig.RunID, 38, 12, "0.03")
	slow.Payload.Usage.Source, slow.Payload.Usage.Semantics = "fixture-timeout", "delta"
	if err = repo.SaveEvent(ctx, slow); err != nil {
		t.Fatal(err)
	}
	if processed, timeoutErr := repo.projectNextUsage(ctx, 200*time.Millisecond); !processed || !errors.Is(timeoutErr, context.DeadlineExceeded) {
		t.Fatalf("expected timed-out projection: %v %v", processed, timeoutErr)
	}
	var attempts int
	if err = db.pool.QueryRow(ctx, `SELECT attempts FROM runtime_usage_projection_jobs WHERE run_id=$1 AND sequence=38`, thirdConfig.RunID).Scan(&attempts); err != nil || attempts != 1 {
		t.Fatalf("timeout retry was not durably recorded: %d %v", attempts, err)
	}
	if _, err = db.pool.Exec(ctx, `UPDATE runtime_usage_projection_jobs SET attempts=7, ready_at=now() WHERE run_id=$1 AND sequence=38`, thirdConfig.RunID); err != nil {
		t.Fatal(err)
	}
	if processed, timeoutErr := repo.projectNextUsage(ctx, 200*time.Millisecond); !processed || !errors.Is(timeoutErr, context.DeadlineExceeded) {
		t.Fatalf("expected final timeout: %v %v", processed, timeoutErr)
	}
	var failureReason string
	if err = db.pool.QueryRow(ctx, `SELECT failure_reason FROM runtime_usage_projection_jobs WHERE run_id=$1 AND sequence=38 AND failed`, thirdConfig.RunID).Scan(&failureReason); err != nil || failureReason != "projection_timeout" {
		t.Fatalf("timeout job did not stop blocking later work: %s %v", failureReason, err)
	}
	following := event(thirdConfig.RunID, 39, 13, "0.04")
	following.Payload.Usage.Source, following.Payload.Usage.Semantics = "fixture-following", "delta"
	if err = save(repo, following); err != nil {
		t.Fatal(err)
	}

	terminal := broken
	terminal.Sequence, terminal.Payload.Sequence = 40, 40
	terminal.Payload.Type, terminal.Payload.Usage = runmodel.EventRunCompleted, nil
	if err = repo.SaveTerminalEvent(ctx, terminal, runmodel.LaunchCompletedPendingClose); err != nil {
		t.Fatal(err)
	}
	if err = db.pool.QueryRow(ctx, `SELECT last_sequence FROM agent_launches WHERE run_id=$1`, terminal.RunID).Scan(&cursor); err != nil || cursor != 40 {
		t.Fatalf("terminal cursor halted by projection: %d %v", cursor, err)
	}
}
