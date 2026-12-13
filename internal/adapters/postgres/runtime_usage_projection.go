package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
)

func (r *AgentLaunchPostgresRepository) ProjectNextUsage(ctx context.Context) (bool, error) {
	return r.projectNextUsage(ctx, taskcost.ProjectionTimeout)
}

func (r *AgentLaunchPostgresRepository) projectNextUsage(ctx context.Context, budget time.Duration) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := r.queries.WithTx(tx)
	job, err := q.ClaimRuntimeUsageProjection(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	// Use a shorter deadline for projection so retry bookkeeping has its own budget.
	projectCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	projection, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = projection.Rollback(ctx) }()
	projectQueries := q.WithTx(projection)
	projectErr := projectQueries.BoundUsageProjectionStatements(projectCtx)
	if projectErr == nil {
		projectErr = projectUsageEvent(projectCtx, projectQueries, job)
	}
	if projectCtx.Err() != nil {
		projectErr = projectCtx.Err()
	}
	if projectErr == nil {
		if err = projection.Commit(ctx); err != nil {
			return false, err
		}
		if err = q.CompleteRuntimeUsageProjection(ctx, job.ID); err != nil {
			return false, err
		}
		return true, tx.Commit(ctx)
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer stop()
		_ = tx.Rollback(cleanup)
		return false, ctx.Err()
	}
	retry := taskcost.PlanProjectionRetry(job.Attempts, classifyProjectionError(projectErr))
	params := sqlc.DeferRuntimeUsageProjectionParams{
		ID: job.ID, PreviousAttempts: job.Attempts, FailureReason: retry.Failure, DelaySeconds: retry.Delay.Seconds(),
	}
	if err = projection.Rollback(ctx); err == nil {
		if err = q.DeferRuntimeUsageProjection(ctx, params); err == nil {
			err = tx.Commit(ctx)
		}
	}
	if err != nil {
		// Query cancellation can close the connection. Release the claim, then
		// record the failure only if another worker has not advanced this attempt.
		cleanup, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer stop()
		_ = tx.Rollback(cleanup)
		if retryErr := r.queries.DeferRuntimeUsageProjection(cleanup, params); retryErr != nil {
			return false, errors.Join(projectErr, err, retryErr)
		}
	}
	return true, projectErr
}

func classifyProjectionError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case strings.HasPrefix(pgErr.Code, "22"), strings.HasPrefix(pgErr.Code, "23"):
			return taskcost.ErrInvalidUsage
		case pgErr.Code == "57014":
			return context.DeadlineExceeded
		}
	}
	return err
}

func projectUsageEvent(ctx context.Context, q *sqlc.Queries, job sqlc.ClaimRuntimeUsageProjectionRow) error {
	var payload runmodel.AgentActivityEvent
	if err := json.Unmarshal(job.Event, &payload); err != nil {
		return fmt.Errorf("%w: decode durable usage event", taskcost.ErrInvalidUsage)
	}
	payload.OrganizationID, payload.WorkspaceID, payload.TaskID = job.OrganizationID, job.WorkspaceID, job.TaskID
	payload.TaskSessionID = job.TaskSessionID.String
	return persistRuntimeUsage(ctx, q, runmodel.Event{RunID: job.RunID, Sequence: uint64(job.Sequence), Payload: payload}, job.ID)
}
