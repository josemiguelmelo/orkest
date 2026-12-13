package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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

func decodeCostRun(row sqlc.CostRunRowsRow) (costmodel.Run, error) {
	result := costmodel.Run{RunID: row.RunID, TaskSessionID: row.TaskSessionID.String, WorkflowID: row.WorkflowID.String, StageID: row.StageID.String, StageVersion: row.StageVersion.Int64, StageName: row.StageName.String, CreatedAt: row.CreatedAt.Time}
	var usage []taskcost.UsageProjection
	if err := json.Unmarshal(row.Usage, &usage); err != nil {
		return result, err
	}
	return taskcost.ProjectUsageRun(result, usage, row.Status, row.PendingProjection, row.FailedProjection, row.Unallocated > 0), nil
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
	return r.readSummary(ctx, scope, true)
}

func (r *TaskCostPostgresRepository) Overview(ctx context.Context, scope costmodel.Scope) (costmodel.Summary, error) {
	return r.readSummary(ctx, scope, false)
}

func (r *TaskCostPostgresRepository) readSummary(ctx context.Context, scope costmodel.Scope, includeVisits bool) (costmodel.Summary, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return costmodel.Summary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := r.queries.WithTx(tx)
	if includeVisits {
		if err = q.SetTaskCostSummaryQueryOptions(ctx); err != nil {
			return costmodel.Summary{}, err
		}
	}
	aggregate, err := q.CostTaskAggregate(ctx, sqlc.CostTaskAggregateParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return costmodel.Summary{}, err
	}
	var runCounts map[string]int64
	if err = json.Unmarshal(aggregate.RunCounts, &runCounts); err != nil {
		return costmodel.Summary{}, err
	}
	facts := taskcost.SummaryFacts{
		ObservedRuns: aggregate.ObservedRuns,
		Pending:      aggregate.Pending, Failed: aggregate.Failed, Observations: aggregate.Observations,
		Complete: aggregate.Complete, Unavailable: aggregate.Unavailable, WithoutStage: aggregate.WithoutStage,
	}
	states, err := q.CostStageStates(ctx, sqlc.CostStageStatesParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return costmodel.Summary{}, err
	}
	stages := make([]costmodel.Stage, 0, len(states))
	for _, state := range states {
		coverage := taskcost.CoverageFacts{WithoutEvidence: state.NoObservations, Incomplete: state.Incomplete, Unallocated: state.Unallocated, WithJobs: state.WithJobs}
		stages = append(stages, costmodel.Stage{WorkflowID: state.WorkflowID, StageID: state.StageID, Name: state.StageName, Totals: []costmodel.Amount{}, Visits: []costmodel.Visit{}, VisitCount: state.VisitCount, Coverage: coverage.Coverage()})
	}
	rows, err := q.CostAmountTotals(ctx, sqlc.CostAmountTotalsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return costmodel.Summary{}, err
	}
	amounts := make([]taskcost.StageAmount, 0, len(rows))
	for _, row := range rows {
		amounts = append(amounts, taskcost.StageAmount{
			WorkflowID: row.WorkflowID, StageID: row.StageID, TaskTotal: row.TaskTotal, Unattributed: row.Unattributed,
			Value: costmodel.Amount{Amount: row.Amount, Unit: row.Unit, Source: row.Source},
		})
	}
	var visits []taskcost.StageVisit
	if includeVisits {
		visits, err = costVisits(ctx, q, scope, "", "", pgtype.Int8{}, taskcost.SummaryVisitLimit+1)
		if err != nil {
			return costmodel.Summary{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return costmodel.Summary{}, err
	}
	return taskcost.BuildCostSummary(facts, runCounts, stages, amounts, visits), nil
}

func costVisits(ctx context.Context, q *sqlc.Queries, scope costmodel.Scope, workflowID, stageID string, after pgtype.Int8, limit int) ([]taskcost.StageVisit, error) {
	rows, err := q.CostVisitRows(ctx, sqlc.CostVisitRowsParams{
		OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID,
		WorkflowID: workflowID, StageID: stageID, AfterVersion: after, MaxRows: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	result := make([]taskcost.StageVisit, 0, len(rows))
	for _, row := range rows {
		facts := taskcost.CoverageFacts{WithoutEvidence: row.NoObservations, Incomplete: row.Incomplete, Unallocated: row.Unallocated, WithJobs: row.WithJobs}
		visit := costmodel.Visit{StageVersion: row.StageVersion, Name: row.StageName, RunCount: row.RunCount, Coverage: facts.Coverage()}
		if err = json.Unmarshal(row.Totals, &visit.Totals); err != nil {
			return nil, err
		}
		visit.Totals = taskcost.SumAmounts(visit.Totals)
		result = append(result, taskcost.StageVisit{WorkflowID: row.WorkflowID, StageID: row.StageID, Visit: visit})
	}
	return result, nil
}

func (r *TaskCostPostgresRepository) Visits(ctx context.Context, scope costmodel.Scope, workflowID, stageID string, after *int64, limit int) (costmodel.VisitPage, error) {
	var cursor pgtype.Int8
	if after != nil {
		cursor = pgtype.Int8{Int64: *after, Valid: true}
	}
	rows, err := costVisits(ctx, r.queries, scope, workflowID, stageID, cursor, limit+1)
	if err != nil {
		return costmodel.VisitPage{}, err
	}
	result := costmodel.VisitPage{Visits: make([]costmodel.Visit, 0, min(len(rows), limit))}
	if len(rows) > limit {
		rows = rows[:limit]
		result.NextCursor = strconv.FormatInt(rows[len(rows)-1].Visit.StageVersion, 10)
	}
	for _, row := range rows {
		result.Visits = append(result.Visits, row.Visit)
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
