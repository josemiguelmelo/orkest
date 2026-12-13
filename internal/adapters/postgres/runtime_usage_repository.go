package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres/sqlc"
	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost/pricing"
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
	if value.Source == "" || value.ObservationID == "" || value.NativeSessionID == "" || value.Revision < 0 {
		return errors.New("usage source identity missing")
	}
	inserted, err := q.InsertRuntimeUsageObservation(ctx, sqlc.InsertRuntimeUsageObservationParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: event.Payload.WorkspaceID, TaskID: event.Payload.TaskID, TaskSessionID: session, Source: value.Source, NativeSessionID: value.NativeSessionID, AccountingScope: value.Scope, Epoch: value.Epoch, ObservationID: value.ObservationID, Revision: value.Revision, TransportRunID: event.RunID, TransportSequence: int64(event.Sequence), Payload: encodeUsage(value)})
	if err != nil {
		return err
	}
	if inserted == 0 {
		return nil
	}
	scope := sqlc.RuntimeUsageSourceObservationsParams{WorkspaceID: event.Payload.WorkspaceID, TaskID: event.Payload.TaskID, TaskSessionID: session, Source: value.Source, NativeSessionID: value.NativeSessionID, AccountingScope: value.Scope, Epoch: value.Epoch}
	rows, err := q.RuntimeUsageSourceObservations(ctx, scope)
	if err != nil {
		return err
	}
	observations := make([]sourceObservation, 0, len(rows))
	for _, row := range rows {
		var v runmodel.UsageObservation
		if err = json.Unmarshal(row.Payload, &v); err != nil {
			return err
		}
		observations = append(observations, sourceObservation{id: row.ID, value: v})
	}
	history, err := q.RuntimeUsageValuationHistory(ctx, sqlc.RuntimeUsageValuationHistoryParams(scope))
	if err != nil {
		return err
	}
	if err = q.DeleteRuntimeUsageSourceLedger(ctx, sqlc.DeleteRuntimeUsageSourceLedgerParams(scope)); err != nil {
		return err
	}
	for _, n := range normalizeUsage(observations) {
		origin := n.normalized.OriginRunID
		valid := false
		if origin != "" {
			valid, err = q.ValidateUsageOrigin(ctx, sqlc.ValidateUsageOriginParams{OrganizationID: event.Payload.OrganizationID, WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: pgtype.Text{String: session, Valid: true}, RunID: origin})
			if err != nil {
				return err
			}
		}
		if !valid {
			n.coverage = "partial"
			n.reason = "run_attribution_unknown"
			origin = ""
		}
		n.normalized.Completeness = n.coverage
		normalizedJSON := encodeUsage(n.normalized)
		valuations := pricing.Value(n.normalized)
		rateVersion := ""
		for _, h := range history {
			if h.NativeObservationID != n.value.ObservationID {
				continue
			}
			var old []costmodel.Valuation
			if err = json.Unmarshal(h.Valuations, &old); err != nil {
				return err
			}
			for _, v := range old {
				if v.RateVersion != "" {
					rateVersion = v.RateVersion
				}
			}
			var previous any
			var next any
			_ = json.Unmarshal(h.Normalized, &previous)
			_ = json.Unmarshal(normalizedJSON, &next)
			if bytes.Equal(encodeUsage(previous), encodeUsage(next)) {
				valuations = old
				rateVersion = ""
				break
			}
		}
		if rateVersion != "" {
			valuations = pricing.ValueAt(n.normalized, rateVersion)
		}
		if err = q.InsertRuntimeUsageValuationHistory(ctx, sqlc.InsertRuntimeUsageValuationHistoryParams{ObservationID: n.id, Normalized: normalizedJSON, Valuations: encodeUsage(valuations)}); err != nil {
			return err
		}
		usable := false
		for _, v := range valuations {
			if v.Amount != "" && v.Unit != "" {
				usable = true
			}
		}
		if !usable && n.coverage == "complete" {
			n.coverage = "partial"
			n.reason = "valuation_unavailable"
		}
		if err = q.UpsertRuntimeUsageLedger(ctx, sqlc.UpsertRuntimeUsageLedgerParams{ObservationID: n.id, RunID: pgtype.Text{String: origin, Valid: origin != ""}, Normalized: encodeUsage(n.normalized), Valuations: encodeUsage(valuations), Coverage: n.coverage, Reason: n.reason}); err != nil {
			return err
		}
	}
	if len(observations) > 0 {
		normalized := normalizeUsage(observations)
		last := normalized[len(normalized)-1]
		return q.UpsertRuntimeUsageBaseline(ctx, sqlc.UpsertRuntimeUsageBaselineParams{WorkspaceID: scope.WorkspaceID, TaskID: scope.TaskID, TaskSessionID: session, Source: scope.Source, NativeSessionID: scope.NativeSessionID, AccountingScope: scope.AccountingScope, Epoch: scope.Epoch, ObservationID: last.id, Payload: encodeUsage(last.value)})
	}
	return nil
}
