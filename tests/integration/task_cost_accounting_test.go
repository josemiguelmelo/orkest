package integration

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	workerapi "github.com/josemiguelmelo/orkest/internal/adapters/http/agentctl"
	platformapi "github.com/josemiguelmelo/orkest/internal/adapters/http/server"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres"
	"github.com/josemiguelmelo/orkest/internal/adapters/runnerclient/agentctlhttp"
	sharedacp "github.com/josemiguelmelo/orkest/internal/adapters/runtime/acp"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/codex"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/runtimehost"
	configmodel "github.com/josemiguelmelo/orkest/internal/agentctl/config/model"
	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
	"github.com/josemiguelmelo/orkest/internal/agentctl/run"
	"github.com/josemiguelmelo/orkest/internal/platform/ids"
	"github.com/josemiguelmelo/orkest/internal/server/agentruntimeprofile"
	"github.com/josemiguelmelo/orkest/internal/server/executionprofile"
	"github.com/josemiguelmelo/orkest/internal/server/identity"
	"github.com/josemiguelmelo/orkest/internal/server/orchestration"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/organization"
	"github.com/josemiguelmelo/orkest/internal/server/scheduledjob"
	"github.com/josemiguelmelo/orkest/internal/server/task"
	taskmodel "github.com/josemiguelmelo/orkest/internal/server/task/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workflow"
	"github.com/josemiguelmelo/orkest/internal/server/workflowstageintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workspace"
)

// Only this synthetic profile asserts a known standard tier. Production profiles
// must continue to leave unsupported billing facts unknown.
type pricedUsageFixture struct{ codex.Profile }

func (p pricedUsageFixture) QualifyUsage(o *interaction.UsageObservation) {
	p.Profile.QualifyUsage(o)
	if o.TokenSemantics == "openai-inclusive-input" {
		o.PricingTier, o.Completeness, o.Reason = "standard", "complete", ""
	}
}

// This test uses real ACP subprocesses, worker HTTP/WebSocket mappings, journals,
// PostgreSQL transactions, local authentication, authorization and cost routes.
// The optional browser gate consumes this same API; model telemetry is synthetic.
func TestTaskCostAccountingRecovery(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL is required for connected task-cost qualification")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, database := costTestDatabase(t, ctx)
	newID := func() string {
		value, err := ids.NewUUID()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	users := postgres.NewUserPostgresRepository(database)
	owner, err := users.RegisterUser(ctx, newID(), "cost-owner", "owner@cost.test")
	if err != nil {
		t.Fatal(err)
	}
	orgs := postgres.NewOrganizationPostgresRepository(database)
	org, err := orgs.CreateOrganization(ctx, newID(), owner.ID, "Connected costs")
	if err != nil {
		t.Fatal(err)
	}
	spaces := postgres.NewWorkspacePostgresRepository(database)
	w, err := spaces.CreateWorkspace(ctx, newID(), org.ID, "Cost workspace")
	if err != nil {
		t.Fatal(err)
	}
	orgService := organization.NewOrganizationService(orgs)
	userService := identity.NewUserRegistrationService(users)
	local := identity.NewLocalAuthenticationService(users, userService, orgService)
	viewer, err := local.Provision(ctx, owner.ID, org.ID, "cost-viewer", "viewer@cost.test", "fixture-password-only", "member")
	if err != nil {
		t.Fatal(err)
	}
	if err = spaces.SetWorkspaceMember(ctx, org.ID, w.ID, viewer.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	_, err = local.Provision(ctx, owner.ID, org.ID, "cost-outsider", "outsider@cost.test", "fixture-password-only", "member")
	if err != nil {
		t.Fatal(err)
	}
	workspaceService := workspace.NewWorkspaceService(spaces, orgService)
	tasks := task.NewTaskService(postgres.NewTaskPostgresRepository(database), postgres.NewTaskCreationPostgresRepository(database), nil, nil, workspaceService)
	value, err := tasks.Create(ctx, owner.ID, org.ID, w.ID, taskmodel.TaskInput{WorkflowID: w.ID, Title: "Connected cost recovery", Labels: []string{}, RepositoryIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE workflow_stages SET name=CASE id WHEN 'todo' THEN 'Development' WHEN 'in_review' THEN 'Review' ELSE name END WHERE workspace_id=$1`, w.ID); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	state, work := t.TempDir(), t.TempDir()
	environment := runtimehost.Environment{WorkDir: work, StateDir: state, GrantedEnv: []string{"ORKEST_CODEX_ACP_FIXTURE=1", "ORKEST_FIXTURE_VERSION=" + codex.Version, "ORKEST_USAGE_FIXTURE=1"}}
	config := configmodel.RunConfig{RuntimeConfig: configmodel.RuntimeConfig{OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID, TaskSessionID: newID(), Runtime: "codex", Agent: configmodel.AgentDefinition{Name: "Work", Instructions: "Synthetic usage qualification"}, Model: configmodel.ModelSelection{Provider: "openai", ID: "gpt-4.1"}}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	var nativeID string
	var firstRun string
	for i, stage := range []string{"todo", "in_review", "todo"} {
		if _, err = pool.Exec(ctx, `UPDATE tasks SET status=$1 WHERE workspace_id=$2 AND id=$3`, stage, w.ID, value.ID); err != nil {
			t.Fatal(err)
		}
		config.RunID = newID()
		if i == 0 {
			firstRun = config.RunID
		}
		launches := postgres.NewAgentLaunchPostgresRepository(database, nil)
		serverConfig := runmodel.RunConfig{RuntimeConfig: runmodel.RuntimeConfig{
			OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID, TaskSessionID: config.TaskSessionID, RunID: config.RunID,
			Runtime: "codex", Model: runmodel.ModelSelection{Provider: "openai", ID: "gpt-4.1"},
			Agent: runmodel.AgentDefinition{Name: "Work", Instructions: "Synthetic usage qualification"},
		}, RestoreSession: i > 0, InitialCommandID: newID(), InitialPrompt: "usage:normal"}
		if err = launches.ReserveSessionRun(ctx, serverConfig, 0); err != nil {
			t.Fatal(err)
		}
		// Moving during the run cannot change its reservation snapshot.
		if i == 0 {
			if _, err = pool.Exec(ctx, `UPDATE tasks SET status='in_progress' WHERE workspace_id=$1 AND id=$2`, w.ID, value.ID); err != nil {
				t.Fatal(err)
			}
		}
		host := runtimehost.New(pricedUsageFixture{codex.Profile{Binary: binary}}, sharedacp.Factory{}, environment)
		controller := run.NewRunController(ctx, host, state, logger)
		if err = controller.Configure(config); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			err = controller.Launch()
		} else {
			err = controller.RestoreSession()
		}
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			nativeID = controller.Status().SessionID
		} else if controller.Status().SessionID != nativeID {
			t.Fatal("continued run replaced the native session")
		}
		worker, err := workerapi.NewServer(ctx, controller)
		if err != nil {
			t.Fatal(err)
		}
		endpoint := httptest.NewServer(worker.Handler(logger))
		client := agentctlhttp.NewHTTPAgentctlClient(endpoint.Client())
		if err = client.Prompt(ctx, endpoint.URL, serverConfig.InitialCommandID, "usage:normal"); err != nil {
			t.Fatal(err)
		}
		// No platform subscription existed during the prompt. Connect from zero
		// twice, recreating ingestion repositories as after downtime/restart.
		for range 2 {
			replayComplete := errors.New("fixture replay consumed")
			restarted := postgres.NewAgentLaunchPostgresRepository(database, nil)
			err = client.Connect(ctx, endpoint.URL, 0, func() {}, func(event runmodel.AgentActivityEvent) error {
				if err := saveAndProjectUsage(ctx, restarted, runmodel.Event{RunID: event.RunID, Sequence: event.Sequence, Payload: event}); err != nil {
					return err
				}
				if event.Type == runmodel.EventPromptCompleted {
					return replayComplete
				}
				return nil
			})
			if !errors.Is(err, replayComplete) {
				t.Fatal(err)
			}
		}
		endpoint.Close()
		if err = controller.Close(); err != nil {
			t.Fatal(err)
		}
		if err = launches.SetLaunchStatus(ctx, orchestration.PlanLaunchStatus(config.RunID, runmodel.LaunchCompleted)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = pool.Exec(ctx, `UPDATE workflow_stages SET name='Renamed current stage' WHERE workspace_id=$1 AND id='todo'`, w.ID); err != nil {
		t.Fatal(err)
	}
	costs := postgres.NewTaskCostPostgresRepository(database)
	pinned, found, err := postgres.NewAgentLaunchPostgresRepository(database, nil).CurrentSession(ctx, org.ID, w.ID, value.ID)
	if err != nil || !found || pinned.Runtime != config.Runtime || pinned.Model.Provider != config.Model.Provider || pinned.Model.ID != config.Model.ID {
		t.Fatalf("restore changed persisted runtime/provider/model: %+v %v", pinned.Model, err)
	}
	scope := costmodel.Scope{OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID}
	summary, err := costs.Summary(ctx, scope)
	if err != nil {
		t.Fatal(err)
	}
	wantTotals := map[string]string{"reported:USD": "0.01", "estimated:USD": "0.00114"}
	assertCostTotals(t, summary.Totals, wantTotals)
	if summary.RunCount != 3 || summary.Provisional || summary.Coverage != "partial" || len(summary.Stages) != 2 {
		t.Fatalf("bad recovered summary: %+v", summary)
	}
	for _, stage := range summary.Stages {
		if stage.Coverage != "partial" {
			t.Fatalf("unattributed session evidence disappeared from stage coverage: %+v", stage)
		}
		if stage.StageID == "todo" {
			if stage.Name != "Development" || len(stage.Visits) != 2 {
				t.Fatalf("historical stage visits lost: %+v", stage)
			}
			assertCostTotals(t, stage.Totals, map[string]string{"reported:USD": "0.01", "estimated:USD": "0.00076"})
		}
	}
	page, err := costs.Runs(ctx, scope, "", 25)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range page.Runs {
		if row.Coverage != "partial" {
			t.Fatalf("unattributed session evidence became a complete run: %+v", row)
		}
	}
	var baselines, valuations int
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM runtime_usage_baselines`).Scan(&baselines); err != nil || baselines == 0 {
		t.Fatalf("baselines did not survive restore: %d %v", baselines, err)
	}
	if err = pool.QueryRow(ctx, `SELECT count(*) FROM runtime_usage_valuation_history h CROSS JOIN LATERAL jsonb_array_elements(h.valuations) v WHERE v->>'rateVersion'='2026-12-05.1'`).Scan(&valuations); err != nil || valuations != 3 {
		t.Fatalf("historical rate evidence changed during replay: %d %v", valuations, err)
	}
	api := costTestAPI(t, ctx, database, tasks, orgService, workspaceService, userService, local)
	defer api.Close()
	_, token, err := local.Authenticate(ctx, "cost-viewer", "fixture-password-only")
	if err != nil {
		t.Fatal(err)
	}
	_, forbiddenToken, err := local.Authenticate(ctx, "cost-outsider", "fixture-password-only")
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/organizations/" + org.ID + "/workspaces/" + w.ID + "/tasks/" + value.ID + "/costs"
	for _, suffix := range []string{"", "/runs", "/runs/" + firstRun + "/observations"} {
		for _, tc := range []struct {
			token   string
			allowed bool
		}{{token, true}, {forbiddenToken, false}, {"", false}} {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.URL+base+suffix, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			response, err := api.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			if tc.allowed && suffix == "" {
				var exposed costmodel.Summary
				if err = json.NewDecoder(response.Body).Decode(&exposed); err != nil {
					t.Fatal(err)
				}
				assertCostTotals(t, exposed.Totals, wantTotals)
			}
			_ = response.Body.Close()
			if (response.StatusCode == http.StatusOK) != tc.allowed {
				t.Fatalf("cost authorization %s: %d", suffix, response.StatusCode)
			}
		}
	}
	if os.Getenv("ORKEST_COST_BROWSER") == "1" {
		root, err := filepath.Abs("../..")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(ctx, "npm", "--prefix", filepath.Join(root, "web"), "run", "test:e2e", "--", "--config", "playwright.costs.config.ts")
		cmd.Env = append(os.Environ(), "ORKEST_COST_TEST_URL="+api.URL, "ORKEST_COST_ORG="+org.ID, "ORKEST_COST_WORKSPACE="+w.ID, "ORKEST_COST_TASK="+value.ID, "ORKEST_COST_TOKEN="+token)
		output, err := cmd.CombinedOutput()
		if err != nil {
			// The child receives only a temporary fixture session; never print it.
			t.Fatalf("connected browser check: %v\n%s", err, strings.ReplaceAll(string(output), token, "[redacted]"))
		}
		t.Log(string(output))
	}
	t.Run("mixed units, historical labels, unknown attribution and API reconciliation", func(t *testing.T) {
		launches := postgres.NewAgentLaunchPostgresRepository(database, nil)
		sequence := uint64(1000)
		add := func(transportRun, origin, amount, unit string) runmodel.Event {
			t.Helper()
			sequence++
			event := runmodel.Event{RunID: transportRun, Sequence: sequence, Payload: runmodel.AgentActivityEvent{
				OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID, TaskSessionID: config.TaskSessionID,
				RunID: transportRun, Sequence: sequence, Type: runmodel.EventUsageObserved, SessionID: nativeID,
				Usage: &runmodel.UsageObservation{Source: "acceptance.fixture", ObservationID: newID(), Scope: "request", Semantics: "delta", NativeSessionID: nativeID, OriginRunID: origin, Amount: amount, Unit: unit, Completeness: "complete", ObservedAt: time.Now().UTC()},
			}}
			if err := saveAndProjectUsage(ctx, launches, event); err != nil {
				t.Fatal(err)
			}
			return event
		}
		duplicate := add(config.RunID, config.RunID, "1.25", "USD")
		sequence++
		duplicate.Sequence, duplicate.Payload.Sequence = sequence, sequence
		if err = saveAndProjectUsage(ctx, launches, duplicate); err != nil {
			t.Fatal(err)
		}
		add(config.RunID, config.RunID, "2.50", "EUR")
		add(config.RunID, config.RunID, "3", "credits")
		add(config.RunID, "", "0.07", "USD")
		// Legacy executions have no trustworthy run-start stage snapshot.
		legacy, unknown := newID(), newID()
		for _, id := range []string{legacy, unknown} {
			if err = launches.CreateLaunch(ctx, runmodel.Launch{RunID: id, OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID, TaskSessionID: config.TaskSessionID, Status: runmodel.LaunchFailed}); err != nil {
				t.Fatal(err)
			}
		}
		add(legacy, legacy, "0.10", "USD")
		// Another workflow reuses the same stage ID and display name. Its money
		// must not merge with the earlier Development stage.
		definitions := workflow.NewWorkflowConfigurationService(postgres.NewWorkflowDefinitionPostgresRepository(database), workspaceService)
		other, err := definitions.Create(ctx, owner.ID, org.ID, w.ID, "Other workflow")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, `UPDATE workflow_stages SET name='Development' WHERE workspace_id=$1 AND workflow_id=$2 AND id='todo'`, w.ID, other.ID); err != nil {
			t.Fatal(err)
		}
		otherTask, err := tasks.Create(ctx, owner.ID, org.ID, w.ID, taskmodel.TaskInput{WorkflowID: other.ID, Title: "Unrelated workflow costs", Labels: []string{}, RepositoryIDs: []string{}})
		if err != nil {
			t.Fatal(err)
		}
		otherRun := newID()
		otherSession := newID()
		if err = launches.ReserveSessionRun(ctx, runmodel.RunConfig{RuntimeConfig: runmodel.RuntimeConfig{OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: otherTask.ID, TaskSessionID: otherSession, RunID: otherRun}}, 0); err != nil {
			t.Fatal(err)
		}
		if err = saveAndProjectUsage(ctx, launches, runmodel.Event{RunID: otherRun, Sequence: 1, Payload: runmodel.AgentActivityEvent{
			OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: otherTask.ID, TaskSessionID: otherSession, RunID: otherRun, Sequence: 1, Type: runmodel.EventUsageObserved,
			Usage: &runmodel.UsageObservation{Source: "acceptance.fixture", ObservationID: newID(), Scope: "request", Semantics: "delta", NativeSessionID: "other-native", OriginRunID: otherRun, Amount: "0.20", Unit: "USD", Completeness: "complete", ObservedAt: time.Now().UTC()},
		}}); err != nil {
			t.Fatal(err)
		}
		if err = launches.SetLaunchStatus(ctx, orchestration.PlanLaunchStatus(otherRun, runmodel.LaunchFailed)); err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, api.URL+base, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		response, err := api.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = response.Body.Close() }()
		var result costmodel.Summary
		if err = json.NewDecoder(response.Body).Decode(&result); err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("mixed-unit cost API: %d %v", response.StatusCode, err)
		}
		assertCostTotals(t, result.Totals, map[string]string{"reported:USD": "1.43", "reported:EUR": "2.5", "reported:credits": "3", "estimated:USD": "0.00114"})
		assertCostTotals(t, result.Unattributed, map[string]string{"reported:USD": "0.17"})
		if result.RunCount != 5 || result.Coverage != "partial" || len(result.Stages) != 2 {
			t.Fatalf("missing unknown history or merged workflows: %+v", result)
		}
		for _, stage := range result.Stages {
			if stage.WorkflowID != w.ID {
				t.Fatal("merged unrelated workflow", stage.WorkflowID)
			}
			if stage.StageID == "todo" {
				if stage.Name != "Development" || len(stage.Visits) != 2 {
					t.Fatalf("historical name rewritten: %+v", stage)
				}
				assertCostTotals(t, stage.Totals, map[string]string{"reported:USD": "1.26", "reported:EUR": "2.5", "reported:credits": "3", "estimated:USD": "0.00076"})
			}
		}
		otherSummary, err := costs.Summary(ctx, costmodel.Scope{OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: otherTask.ID})
		if err != nil || len(otherSummary.Stages) != 1 || otherSummary.Stages[0].WorkflowID != other.ID || otherSummary.Stages[0].Name != "Development" {
			t.Fatalf("unrelated workflow identity lost: %+v %v", otherSummary, err)
		}
		assertCostTotals(t, otherSummary.Totals, map[string]string{"reported:USD": "0.2"})
		seen := map[string]bool{}
		cursor := ""
		for {
			page, err := costs.Runs(ctx, scope, cursor, 2)
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range page.Runs {
				if seen[row.RunID] {
					t.Fatal("run pagination repeated work")
				}
				seen[row.RunID] = true
				if row.RunID == unknown && (row.Attribution != "unknown" || row.StageName != "" || len(row.Totals) != 0 || row.Coverage != "unavailable") {
					t.Fatalf("unknown history became zero or acquired today's stage: %+v", row)
				}
			}
			if page.NextCursor == "" {
				break
			}
			cursor = page.NextCursor
		}
		if len(seen) != 5 {
			t.Fatal("run pagination omitted history", len(seen))
		}
		// Correct an already-valued restored observation and verify both its
		// original rate evidence and the corrected total survive repository
		// recreation. The original valuation remains in append-only history.
		var payload []byte
		if err = pool.QueryRow(ctx, `SELECT payload FROM runtime_usage_observations WHERE transport_run_id=$1 AND source='acp.quota.model_usage'`, firstRun).Scan(&payload); err != nil {
			t.Fatal(err)
		}
		var corrected runmodel.UsageObservation
		if err = json.Unmarshal(payload, &corrected); err != nil {
			t.Fatal(err)
		}
		output := int64(10)
		corrected.Tokens.Output = &output
		corrected.Revision++
		sequence++
		if err = saveAndProjectUsage(ctx, launches, runmodel.Event{RunID: firstRun, Sequence: sequence, Payload: runmodel.AgentActivityEvent{
			OrganizationID: org.ID, WorkspaceID: w.ID, TaskID: value.ID, TaskSessionID: config.TaskSessionID,
			RunID: firstRun, Sequence: sequence, Type: runmodel.EventUsageObserved, Usage: &corrected,
		}}); err != nil {
			t.Fatal(err)
		}
		restoredCosts := postgres.NewTaskCostPostgresRepository(database)
		result, err = restoredCosts.Summary(ctx, scope)
		if err != nil {
			t.Fatal(err)
		}
		assertCostTotals(t, result.Totals, map[string]string{"reported:USD": "1.43", "reported:EUR": "2.5", "reported:credits": "3", "estimated:USD": "0.00106"})
		if err = pool.QueryRow(ctx, `SELECT count(*) FROM runtime_usage_valuation_history h CROSS JOIN LATERAL jsonb_array_elements(h.valuations) v WHERE v->>'rateVersion'='2026-12-05.1'`).Scan(&valuations); err != nil || valuations != 4 {
			t.Fatalf("correction discarded or repriced historical evidence: %d %v", valuations, err)
		}
	})
}

func assertCostTotals(t *testing.T, amounts []costmodel.Amount, want map[string]string) {
	t.Helper()
	if len(amounts) != len(want) {
		t.Fatalf("wrong amount groups: %+v, want %+v", amounts, want)
	}
	for _, amount := range amounts {
		if want[amount.Source+":"+amount.Unit] != amount.Amount {
			t.Fatalf("wrong amount: %+v, want %+v", amount, want)
		}
	}
}

func costTestDatabase(t *testing.T, ctx context.Context) (*pgxpool.Pool, *postgres.PostgresDatabase) {
	t.Helper()
	base, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	id, err := ids.NewUUID()
	if err != nil {
		t.Fatal(err)
	}
	schema := "cost_" + strings.ReplaceAll(id, "-", "")
	identifier := pgx.Identifier{schema}.Sanitize()
	if _, err = base.Exec(ctx, "CREATE SCHEMA "+identifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, err := base.Exec(context.Background(), "DROP SCHEMA "+identifier+" CASCADE")
		if err != nil {
			t.Error(err)
		}
		base.Close()
	})
	dsn, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	query := dsn.Query()
	query.Set("search_path", schema)
	dsn.RawQuery = query.Encode()
	t.Setenv("DATABASE_URL", dsn.String())
	database, err := postgres.Initialize(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	pool, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, database
}

func costTestAPI(t *testing.T, ctx context.Context, database *postgres.PostgresDatabase, tasks *task.TaskService, orgs *organization.OrganizationService, spaces *workspace.WorkspaceService, users *identity.UserRegistrationService, local *identity.LocalAuthenticationService) *httptest.Server {
	t.Helper()
	var oidc *httptest.Server
	oidc = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": oidc.URL, "authorization_endpoint": oidc.URL + "/auth", "token_endpoint": oidc.URL + "/token", "jwks_uri": oidc.URL + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	}))
	t.Cleanup(oidc.Close)
	t.Setenv("OIDC_ISSUER_URL", oidc.URL)
	t.Setenv("OIDC_INTERNAL_ISSUER_URL", "")
	t.Setenv("ORKEST_COOKIE_SECURE", "false")
	assets, err := filepath.Abs("../../web/dist")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORKEST_WEB_DIR", assets)
	// Unused route families are registered normally but are not part of this
	// fixture. The exercised auth, workspace/task and cost services are real.
	router, err := platformapi.NewRouter(ctx, platformapi.RouterDependencies{
		Users: users, LocalAuth: local, Organizations: orgs, Workspaces: spaces, Tasks: tasks,
		TaskCosts: taskcost.NewTaskCostService(postgres.NewTaskCostPostgresRepository(database)),
		Editor:    &platformapi.EditorGateway{}, ScheduledJobs: &scheduledjob.ScheduledJobService{}, JobDispatcher: &orchestration.JobDispatcher{},
		Profiles: &executionprofile.ExecutionProfileService{}, RuntimeProfiles: &agentruntimeprofile.AgentRuntimeProfileService{},
		Launches: &orchestration.LaunchService{}, DirectChats: &orchestration.DirectChatService{}, Workflows: &workflow.WorkflowConfigurationService{},
		Integrations: &taskintegration.TaskIntegrationService{}, StageIntegrations: &workflowstageintegration.WorkflowStageIntegrationService{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(router)
}

func saveAndProjectUsage(ctx context.Context, repository *postgres.AgentLaunchPostgresRepository, event runmodel.Event) error {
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
