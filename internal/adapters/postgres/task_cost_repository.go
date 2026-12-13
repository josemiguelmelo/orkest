package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	problem "github.com/josemiguelmelo/orkest/internal/contracts/problem"

	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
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

type usageProjection struct {
	Normalized runmodel.UsageObservation `json:"normalized"`
	Valuations []costmodel.Valuation     `json:"valuations"`
	Coverage   string                    `json:"coverage"`
	Reason     string                    `json:"reason"`
}

func costAmounts(values []costmodel.Amount) []costmodel.Amount {
	sums := map[string]*big.Rat{}
	meta := map[string]costmodel.Amount{}
	for _, value := range values {
		n, ok := new(big.Rat).SetString(value.Amount)
		if !ok {
			continue
		}
		key := value.Unit + "\x00" + value.Source
		if sums[key] == nil {
			sums[key] = new(big.Rat)
			meta[key] = value
		}
		sums[key].Add(sums[key], n)
	}
	keys := make([]string, 0, len(sums))
	for key := range sums {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]costmodel.Amount, 0, len(keys))
	for _, key := range keys {
		v := meta[key]
		v.Amount = decimalString(sums[key])
		result = append(result, v)
	}
	return result
}

func projectionAmounts(values []costmodel.Valuation) []costmodel.Amount {
	result := []costmodel.Amount{}
	for _, v := range values {
		if v.Amount != "" && v.Unit != "" {
			result = append(result, costmodel.Amount{Amount: v.Amount, Unit: v.Unit, Source: v.Source})
		}
	}
	return result
}

func decodeCostRun(row sqlc.CostRunRowsRow) (costmodel.Run, error) {
	result := costmodel.Run{RunID: row.RunID, TaskSessionID: row.TaskSessionID.String, WorkflowID: row.WorkflowID.String, StageID: row.StageID.String, StageVersion: row.StageVersion.Int64, StageName: row.StageName.String, Attribution: "unknown", Totals: []costmodel.Amount{}, Coverage: "unavailable", CreatedAt: row.CreatedAt.Time, Provisional: row.Status != "completed" && row.Status != "failed"}
	if row.WorkflowID.Valid {
		result.Attribution = "run_start"
	}
	var usage []usageProjection
	if err := json.Unmarshal(row.Usage, &usage); err != nil {
		return result, err
	}
	if len(usage) > 0 {
		result.Coverage = "complete"
	}
	var tokens runmodel.UsageTokens
	for _, u := range usage {
		if u.Coverage != "complete" {
			result.Coverage = "partial"
		}
		if u.Normalized.Runtime != "" {
			if result.Runtime != "" && result.Runtime != u.Normalized.Runtime {
				result.Runtime = "multiple"
			} else {
				result.Runtime = u.Normalized.Runtime
			}
		}
		if u.Normalized.Provider != "" {
			if result.Provider != "" && result.Provider != u.Normalized.Provider {
				result.Provider = "multiple"
			} else {
				result.Provider = u.Normalized.Provider
			}
		}
		if u.Normalized.Model != "" {
			if result.Model != "" && result.Model != u.Normalized.Model {
				result.Model = "multiple"
			} else {
				result.Model = u.Normalized.Model
			}
		}
		result.Totals = append(result.Totals, projectionAmounts(u.Valuations)...)
		usable := false
		for _, v := range u.Valuations {
			if v.Amount != "" && v.Unit != "" {
				usable = true
			}
		}
		if !usable {
			result.Coverage = "partial"
		}
		if u.Normalized.Tokens != nil {
			sumUsageTokens(&tokens, u.Normalized.Tokens)
		}
	}
	if tokens.Input != nil || tokens.Output != nil || tokens.CacheRead != nil || tokens.CacheWrite != nil || tokens.Reasoning != nil {
		result.Tokens = &costmodel.Tokens{Input: tokens.Input, Output: tokens.Output, CacheRead: tokens.CacheRead, CacheWrite: tokens.CacheWrite, Reasoning: tokens.Reasoning}
	}
	if result.Attribution == "unknown" && len(usage) > 0 {
		result.Coverage = "partial"
	}
	result.Totals = costAmounts(result.Totals)
	return result, nil
}

func sumUsageTokens(target, addition *runmodel.UsageTokens) {
	pairs := []struct {
		target   **int64
		addition *int64
	}{{&target.Input, addition.Input}, {&target.Output, addition.Output}, {&target.CacheRead, addition.CacheRead}, {&target.CacheWrite, addition.CacheWrite}, {&target.Reasoning, addition.Reasoning}}
	for _, p := range pairs {
		if p.addition == nil {
			continue
		}
		value := *p.addition
		if *p.target != nil {
			value += **p.target
		}
		*p.target = &value
	}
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
	snapshot := &TaskCostPostgresRepository{queries: r.queries.WithTx(tx)}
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
	result.RunCount = aggregate.RunCount
	result.Provisional = aggregate.ActiveCount > 0
	if aggregate.RunCount > 0 {
		result.Coverage = "complete"
	}
	if aggregate.UnavailableCount > 0 || aggregate.PartialCount > 0 {
		result.Coverage = "partial"
	}
	amounts, err := r.queries.CostTaskAmountTotals(ctx, sqlc.CostTaskAmountTotalsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	for _, a := range amounts {
		v := costmodel.Amount{Amount: a.Amount, Unit: a.Unit, Source: a.Source}
		result.Totals = append(result.Totals, v)
		if a.Unattributed.Bool {
			result.Unattributed = append(result.Unattributed, v)
		}
	}
	states, err := r.queries.CostStageStates(ctx, sqlc.CostStageStatesParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	indexes := map[string]int{}
	for _, state := range states {
		coverage := "complete"
		if !state.Complete {
			coverage = "partial"
		}
		indexes[state.WorkflowID+"\x00"+state.StageID] = len(result.Stages)
		result.Stages = append(result.Stages, costmodel.Stage{WorkflowID: state.WorkflowID, StageID: state.StageID, Name: state.StageName, Totals: []costmodel.Amount{}, Visits: []costmodel.Visit{}, Coverage: coverage})
	}
	stageAmounts, err := r.queries.CostStageAmountTotals(ctx, sqlc.CostStageAmountTotalsParams{OrganizationID: scope.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID})
	if err != nil {
		return result, err
	}
	for _, a := range stageAmounts {
		if i, ok := indexes[a.WorkflowID+"\x00"+a.StageID]; ok {
			result.Stages[i].Totals = append(result.Stages[i].Totals, costmodel.Amount{Amount: a.Amount, Unit: a.Unit, Source: a.Source})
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
		coverage := "complete"
		if !row.Complete {
			coverage = "partial"
		}
		visit := costmodel.Visit{StageVersion: row.StageVersion, Name: row.StageName, RunCount: row.RunCount, Coverage: coverage, Totals: []costmodel.Amount{}}
		if err = json.Unmarshal(row.Totals, &visit.Totals); err != nil {
			return result, err
		}
		visit.Totals = costAmounts(visit.Totals)
		if i, ok := indexes[row.WorkflowID+"\x00"+row.StageID]; ok {
			result.Stages[i].Visits = append(result.Stages[i].Visits, visit)
		}
	}
	result.Totals = costAmounts(result.Totals)
	result.Unattributed = costAmounts(result.Unattributed)
	for i := range result.Stages {
		result.Stages[i].Totals = costAmounts(result.Stages[i].Totals)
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
