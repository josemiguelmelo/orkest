package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	problem "github.com/josemiguelmelo/orkest/internal/contracts/problem"

	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

type TaskCostPostgresRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

func NewTaskCostPostgresRepository(database *PostgresDatabase) *TaskCostPostgresRepository {
	return &TaskCostPostgresRepository{queries: sqlc.New(database.pool), pool: database.pool}
}

var _ taskcost.CostRepository = (*TaskCostPostgresRepository)(nil)

type usageProjection = taskcost.UsageProjection

func decodeCostRun(row sqlc.CostRunRowsRow) (costmodel.Run, error) {
	result := costmodel.Run{RunID: row.RunID, TaskSessionID: row.TaskSessionID.String, WorkflowID: row.WorkflowID.String, StageID: row.StageID.String, StageVersion: row.StageVersion.Int64, StageName: row.StageName.String, CreatedAt: row.CreatedAt.Time}
	var usage []usageProjection
	if err := json.Unmarshal(row.Usage, &usage); err != nil {
		return result, err
	}
	return taskcost.ProjectUsageRun(result, usage, row.Status, row.PendingProjection, row.FailedProjection), nil
}

func (r *TaskCostPostgresRepository) Runs(ctx context.Context, scope costmodel.Scope, cursor string, limit int) (costmodel.RunPage, error) {
	result := costmodel.RunPage{Runs: []costmodel.Run{}}
	if limit < 1 || limit > 100 {
		return result, fmt.Errorf("invalid limit: %w", problem.ErrInvalid)
	}
	rows, err := r.queries.CostRunRows(ctx, sqlc.CostRunRowsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, AfterRun: cursor, MaxRows: int32(limit + 1)})
	if err != nil {
		return result, err
	}
	if len(rows) > limit {
		rows = rows[:limit]
		result.NextCursor = rows[len(rows)-1].RunID
	}
	for _, row := range rows {
		value, err := decodeCostRun(row)
		if err != nil {
			return result, err
		}
		result.Runs = append(result.Runs, value)
	}
	return result, nil
}

func (r *TaskCostPostgresRepository) Summary(ctx context.Context, scope costmodel.Scope) (costmodel.Summary, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return costmodel.Summary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := r.queries.WithTx(tx)
	// These request-scoped aggregates finish faster without compiling each plan.
	if err = q.SetTaskCostSummaryQueryOptions(ctx); err != nil {
		return costmodel.Summary{}, err
	}
	snapshot := &TaskCostPostgresRepository{queries: q}
	result, err := snapshot.summary(ctx, scope)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, err
	}
	return result, nil
}

func (r *TaskCostPostgresRepository) summary(ctx context.Context, scope costmodel.Scope) (costmodel.Summary, error) {
	result := costmodel.Summary{Totals: []costmodel.Amount{}, Stages: []costmodel.Stage{}, Unattributed: []costmodel.Amount{}, Coverage: "unavailable"}
	aggregate, err := r.queries.CostTaskAggregate(ctx, sqlc.CostTaskAggregateParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	result = taskcost.NewUsageSummary(aggregate.RunCount, aggregate.ActiveCount, aggregate.UnavailableCount, aggregate.PartialCount, aggregate.UsableCount, aggregate.Pending, aggregate.Failed)
	states, err := r.queries.CostStageStates(ctx, sqlc.CostStageStatesParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	indexes := map[string]int{}
	for _, state := range states {
		coverage := taskcost.EvidenceCoverage(state.Complete)
		indexes[state.WorkflowID+"\x00"+state.StageID] = len(result.Stages)
		result.Stages = append(result.Stages, costmodel.Stage{WorkflowID: state.WorkflowID, StageID: state.StageID, Name: state.StageName, Totals: []costmodel.Amount{}, Visits: []costmodel.Visit{}, Coverage: coverage})
	}
	amounts, err := r.queries.CostAmountTotals(ctx, sqlc.CostAmountTotalsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	for _, amount := range amounts {
		value := costmodel.Amount{Amount: amount.Amount, Unit: amount.Unit, Source: amount.Source}
		if amount.TaskTotal {
			result.Totals = append(result.Totals, value)
			if amount.Unattributed {
				result.Unattributed = append(result.Unattributed, value)
			}
		} else if i, ok := indexes[amount.WorkflowID+"\x00"+amount.StageID]; ok {
			result.Stages[i].Totals = append(result.Stages[i].Totals, value)
		}
	}
	visits, err := r.queries.CostVisitRows(ctx, sqlc.CostVisitRowsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	if len(visits) > 1000 {
		visits = visits[:1000]
		result.Truncated = true
		result.Coverage = "partial"
	}
	for _, row := range visits {
		coverage := taskcost.EvidenceCoverage(row.Complete)
		visit := costmodel.Visit{StageVersion: row.StageVersion, Name: row.StageName, RunCount: row.RunCount, Coverage: coverage, Totals: []costmodel.Amount{}}
		if err = json.Unmarshal(row.Totals, &visit.Totals); err != nil {
			return result, err
		}
		visit.Totals = taskcost.SumAmounts(visit.Totals)
		if i, ok := indexes[row.WorkflowID+"\x00"+row.StageID]; ok {
			result.Stages[i].Visits = append(result.Stages[i].Visits, visit)
		}
	}
	result.Totals = taskcost.SumAmounts(result.Totals)
	result.Unattributed = taskcost.SumAmounts(result.Unattributed)
	for i := range result.Stages {
		result.Stages[i].Totals = taskcost.SumAmounts(result.Stages[i].Totals)
	}
	return result, nil
}

func (r *TaskCostPostgresRepository) Observations(ctx context.Context, scope costmodel.Scope, runID, cursor string, limit int) (costmodel.ObservationPage, error) {
	result := costmodel.ObservationPage{Observations: []costmodel.Observation{}}
	if limit < 1 || limit > 100 {
		return result, fmt.Errorf("invalid limit: %w", problem.ErrInvalid)
	}
	var after int64
	if cursor != "" {
		var err error
		after, err = strconv.ParseInt(cursor, 10, 64)
		if err != nil || after < 0 {
			return result, fmt.Errorf("invalid observation cursor: %w", problem.ErrInvalid)
		}
	}
	rows, err := r.queries.CostObservationRows(ctx, sqlc.CostObservationRowsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, RunID: runID, AfterID: after, MaxRows: int32(limit + 1)})
	if err != nil {
		return result, err
	}
	if len(rows) > limit {
		rows = rows[:limit]
		result.NextCursor = strconv.FormatInt(rows[len(rows)-1].ID, 10)
	}
	for _, row := range rows {
		v := costmodel.Observation{ID: row.ID, RunID: row.RunID.String, Source: row.Source, ObservationID: row.ObservationID, Revision: row.Revision, Payload: row.Payload, Coverage: row.Coverage, Reason: row.Reason}
		if err = json.Unmarshal(row.Valuations, &v.Valuations); err != nil {
			return result, err
		}
		result.Observations = append(result.Observations, v)
	}
	return result, nil
}
