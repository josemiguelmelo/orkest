package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
)

type usageCheckpoint struct {
	taskcost.UsageCheckpoint
	JobID             int64
	HasFailedInterval bool
}

func persistRuntimeUsage(ctx context.Context, q *sqlc.Queries, event runmodel.Event, jobID int64) error {
	o := event.Payload.Usage
	if o == nil {
		return nil
	}
	session := event.Payload.TaskSessionID
	value := *o
	if err := taskcost.ValidateUsageObservation(value); err != nil {
		return err
	}
	inserted, err := q.InsertRuntimeUsageObservation(ctx, sqlc.InsertRuntimeUsageObservationParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: event.Payload.WorkspaceID, TaskID: event.Payload.TaskID, TaskSessionID: session, Source: value.Source, NativeSessionID: value.NativeSessionID, AccountingScope: value.Scope, Epoch: value.Epoch, ObservationID: value.ObservationID, Revision: value.Revision, TransportRunID: event.RunID, TransportSequence: int64(event.Sequence), Payload: encodeUsage(value)})
	if err != nil {
		return err
	}
	if inserted == 0 {
		return nil
	}
	scope := sqlc.RuntimeUsageSourceObservationsParams{WorkspaceID: event.Payload.WorkspaceID, TaskID: event.Payload.TaskID, TaskSessionID: session, Source: value.Source, NativeSessionID: value.NativeSessionID, AccountingScope: value.Scope, Epoch: value.Epoch}
	revisions, err := q.RuntimeUsageObservationRevisions(ctx, sqlc.RuntimeUsageObservationRevisionsParams{
		WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationID: value.ObservationID,
	})
	if err != nil {
		return err
	}
	observations := make([]taskcost.UsageObservationRecord, 0, len(revisions))
	for _, row := range revisions {
		var v runmodel.UsageObservation
		if err = json.Unmarshal(row.Payload, &v); err != nil {
			return err
		}
		observations = append(observations, taskcost.UsageObservationRecord{ID: row.ID, Value: v})
	}
	all := taskcost.RequiresUsageSourceContext(observations)
	latest := observations[0]
	revisionHistory := observations
	observations = observations[:1]
	var checkpoint usageCheckpoint
	var seed taskcost.UsageCheckpoint
	repaired := false
	if all {
		data, err := q.RuntimeUsageCheckpoint(ctx, sqlc.RuntimeUsageCheckpointParams(scope))
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if len(data) > 0 {
			if err = json.Unmarshal(data, &checkpoint); err != nil {
				return err
			}
		}
		failures, err := q.FailedUsageProjectionBefore(ctx, sqlc.FailedUsageProjectionBeforeParams{
			TaskSessionID: session, AfterJobID: checkpoint.JobID, JobID: jobID,
			Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch,
		})
		if err != nil {
			return err
		}
		gap := taskcost.HasCumulativeUsageGap(failures)
		appendOnly := len(data) > 0 && len(revisions) == 1 && checkpoint.CanAppend(value)
		switch {
		case appendOnly || (gap && len(data) == 0 && len(revisions) == 1):
			if gap {
				checkpoint.SuppressNext = true
				checkpoint.HasFailedInterval = true
			}
			seed = checkpoint.UsageCheckpoint
		case gap || checkpoint.HasFailedInterval:
			return fmt.Errorf("%w: cumulative correction crosses a failed interval", taskcost.ErrInvalidUsage)
		default:
			if len(data) > 0 && checkpoint.CanRepairPosition(revisionHistory) {
				var adjacent taskcost.UsageObservationRecord
				seed, adjacent, repaired, err = readUsageCorrection(ctx, q, scope, latest.Value, checkpoint.UsageCheckpoint)
				if err != nil {
					return err
				}
				if repaired {
					observations = append(observations, adjacent)
					break
				}
			}
			rows, err := q.RuntimeUsageSourceObservations(ctx, scope)
			if err != nil {
				return err
			}
			observations = observations[:0]
			for _, row := range rows {
				var v runmodel.UsageObservation
				if err = json.Unmarshal(row.Payload, &v); err != nil {
					return err
				}
				observations = append(observations, taskcost.UsageObservationRecord{ID: row.ID, Value: v})
			}
		}
	}
	nativeIDs := make([]string, 0, len(observations))
	for _, record := range observations {
		nativeIDs = append(nativeIDs, record.Value.ObservationID)
	}
	rows, err := q.RuntimeUsageProjections(ctx, sqlc.RuntimeUsageProjectionsParams{
		WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationIds: nativeIDs,
	})
	if err != nil {
		return err
	}
	previous := make([]taskcost.UsageProjection, 0, len(rows))
	for _, row := range rows {
		p := taskcost.UsageProjection{ID: row.ObservationID, RunID: row.RunID.String, Coverage: row.Coverage, Reason: row.Reason}
		if err = json.Unmarshal(row.Normalized, &p.Normalized); err != nil {
			return err
		}
		previous = append(previous, p)
	}
	ids := make([]string, 0, len(observations))
	for _, o := range observations {
		if o.Value.OriginRunID != "" {
			ids = append(ids, o.Value.OriginRunID)
		}
	}
	origins, err := q.RuntimeUsageOrigins(ctx, sqlc.RuntimeUsageOriginsParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: pgtype.Text{String: session, Valid: true}, RunIds: ids})
	if err != nil {
		return err
	}
	valid := make(map[string]bool, len(origins))
	for _, id := range origins {
		valid[id] = true
	}
	plan := taskcost.PlanUsageFromCheckpoint(observations, previous, valid, seed)
	ids = ids[:0]
	for _, change := range plan.Changes {
		ids = append(ids, change.Normalized.ObservationID)
	}
	historyRows, err := q.RuntimeUsageValuationHistory(ctx, sqlc.RuntimeUsageValuationHistoryParams{
		WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationIds: ids,
	})
	if err != nil {
		return err
	}
	history := make([]taskcost.UsageValuationHistory, 0, len(historyRows))
	for _, row := range historyRows {
		h := taskcost.UsageValuationHistory{ObservationID: row.NativeObservationID}
		if err = json.Unmarshal(row.Normalized, &h.Normalized); err != nil {
			return err
		}
		if err = json.Unmarshal(row.Valuations, &h.Valuations); err != nil {
			return err
		}
		history = append(history, h)
	}
	for _, effect := range taskcost.ValueUsageChanges(plan.Changes, history) {
		if err = q.DeleteSupersededRuntimeUsageLedger(ctx, sqlc.DeleteSupersededRuntimeUsageLedgerParams{
			WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, NativeObservationID: effect.Normalized.ObservationID, KeepID: effect.ID,
		}); err != nil {
			return err
		}
		normalized, valuations := encodeUsage(effect.Normalized), encodeUsage(effect.Valuations)
		if err = q.InsertRuntimeUsageValuationHistory(ctx, sqlc.InsertRuntimeUsageValuationHistoryParams{ObservationID: effect.ID, Normalized: normalized, Valuations: valuations}); err != nil {
			return err
		}
		if err = q.UpsertRuntimeUsageLedger(ctx, sqlc.UpsertRuntimeUsageLedgerParams{ObservationID: effect.ID, RunID: pgtype.Text{String: effect.RunID, Valid: effect.RunID != ""}, Normalized: normalized, Valuations: valuations, Coverage: effect.Coverage, Reason: effect.Reason}); err != nil {
			return err
		}
	}
	if all {
		checkpoint.JobID = jobID
		if !repaired {
			checkpoint.UsageCheckpoint = plan.Checkpoint
		}
		return q.UpsertRuntimeUsageBaseline(ctx, sqlc.UpsertRuntimeUsageBaselineParams{WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationID: latest.ID, Payload: encodeUsage(latest.Value), Checkpoint: encodeUsage(checkpoint)})
	}
	return nil
}

func readUsageCorrection(ctx context.Context, q *sqlc.Queries, scope sqlc.RuntimeUsageSourceObservationsParams, value runmodel.UsageObservation, checkpoint taskcost.UsageCheckpoint) (taskcost.UsageCheckpoint, taskcost.UsageObservationRecord, bool, error) {
	params := sqlc.RuntimeUsageEarlierNeighborsParams{
		WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: scope.TaskSessionID,
		Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch,
		Position: *value.SourceSequence, CurrentObservationID: value.ObservationID,
	}
	before, err := q.RuntimeUsageEarlierNeighbors(ctx, params)
	if err != nil {
		return taskcost.UsageCheckpoint{}, taskcost.UsageObservationRecord{}, false, err
	}
	after, err := q.RuntimeUsageLaterNeighbors(ctx, sqlc.RuntimeUsageLaterNeighborsParams(params))
	if err != nil {
		return taskcost.UsageCheckpoint{}, taskcost.UsageObservationRecord{}, false, err
	}
	neighbors := make([]taskcost.UsageObservationRecord, 0, len(before)+len(after))
	for _, row := range before {
		neighbors = append(neighbors, taskcost.UsageObservationRecord{ID: row.ID})
		if err = json.Unmarshal(row.Payload, &neighbors[len(neighbors)-1].Value); err != nil {
			return taskcost.UsageCheckpoint{}, taskcost.UsageObservationRecord{}, false, err
		}
	}
	for _, row := range after {
		neighbors = append(neighbors, taskcost.UsageObservationRecord{ID: row.ID})
		if err = json.Unmarshal(row.Payload, &neighbors[len(neighbors)-1].Value); err != nil {
			return taskcost.UsageCheckpoint{}, taskcost.UsageObservationRecord{}, false, err
		}
	}
	seed, ok := checkpoint.CorrectionCheckpoint(*value.SourceSequence, neighbors[:len(before)], neighbors[len(before):])
	if !ok {
		return seed, taskcost.UsageObservationRecord{}, false, nil
	}
	return seed, neighbors[len(before)], true, nil
}

func encodeUsage(value any) []byte { data, _ := json.Marshal(value); return data }
