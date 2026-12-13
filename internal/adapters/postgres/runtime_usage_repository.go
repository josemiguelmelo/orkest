package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
)

func persistRuntimeUsage(ctx context.Context, q *sqlc.Queries, event runmodel.Event) error {
	o := event.Payload.Usage
	if o == nil {
		return nil
	}
	isTask, err := q.UsageTaskExists(ctx, sqlc.UsageTaskExistsParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: event.Payload.WorkspaceID, ID: event.Payload.TaskID})
	if err != nil {
		return err
	}
	if !isTask {
		return nil
	}
	session := event.Payload.TaskSessionID
	if session == "" {
		return errors.New("usage requires a durable task session")
	}
	if _, err := q.LockUsageSession(ctx, sqlc.LockUsageSessionParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: event.Payload.WorkspaceID, TaskID: event.Payload.TaskID, ID: session}); err != nil {
		return fmt.Errorf("lock usage session: %w", err)
	}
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
	if all {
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
	} else {
		observations = observations[:1]
	} // Query returns latest revision first.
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
	plan := taskcost.PlanUsageChanges(observations, previous, valid)
	if len(plan.Changes) == 0 {
		return nil
	}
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
	if all && plan.Baseline != nil {
		last := plan.Baseline
		return q.UpsertRuntimeUsageBaseline(ctx, sqlc.UpsertRuntimeUsageBaselineParams{WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationID: last.ID, Payload: encodeUsage(last.Value)})
	}
	return nil
}

func encodeUsage(value any) []byte { data, _ := json.Marshal(value); return data }
