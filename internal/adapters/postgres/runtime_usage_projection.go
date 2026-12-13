package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
)

func (r *AgentLaunchPostgresRepository) ProjectNextUsage(ctx context.Context) (bool, error) {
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

	// Keep the claim locked while rolling back an unsuccessful projection.
	projection, err := tx.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = projection.Rollback(ctx) }()
	projectQueries := q.WithTx(projection)
	if err = projectQueries.BoundUsageProjectionStatements(ctx); err != nil {
		return false, err
	}
	projectErr := projectUsageEvent(ctx, projectQueries, job)
	if projectErr == nil {
		if err = projection.Commit(ctx); err != nil {
			return false, err
		}
		if err = q.CompleteRuntimeUsageProjection(ctx, job.ID); err != nil {
			return false, err
		}
		return true, tx.Commit(ctx)
	}
	if err = projection.Rollback(ctx); err != nil {
		return false, err
	}
	var pgErr *pgconn.PgError
	invalidData := errors.As(projectErr, &pgErr) && (strings.HasPrefix(pgErr.Code, "22") || strings.HasPrefix(pgErr.Code, "23"))
	failed := errors.Is(projectErr, taskcost.ErrInvalidUsage) || invalidData || job.Attempts >= 7
	if err = q.DeferRuntimeUsageProjection(ctx, sqlc.DeferRuntimeUsageProjectionParams{
		ID: job.ID, Failed: failed, DelaySeconds: float64(int64(1) << min(job.Attempts, 7)),
	}); err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, projectErr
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
