package taskcost

import (
	"bytes"
	"encoding/json"
	"fmt"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost/pricing"
)

type UsageProjection struct {
	ID               int64
	RunID            string
	Normalized       runmodel.UsageObservation
	Valuations       []costmodel.Valuation
	Coverage, Reason string
}

type UsageValuationHistory struct {
	ObservationID string
	Normalized    runmodel.UsageObservation
	Valuations    []costmodel.Valuation
}

func ValidateUsageObservation(o runmodel.UsageObservation) error {
	if o.Source == "" || o.ObservationID == "" || o.NativeSessionID == "" || o.Revision < 0 {
		return fmt.Errorf("%w: usage source identity missing", ErrInvalidUsage)
	}
	return nil
}

// RequiresUsageSourceContext preserves cumulative neighbors even when a
// correction changes an observation from cumulative to delta. Independent delta
// observations only need their own revisions and valuation history.
func RequiresUsageSourceContext(revisions []UsageObservationRecord) bool {
	for _, r := range revisions {
		if r.Value.Semantics == "cumulative" {
			return true
		}
	}
	return false
}

// HasCumulativeUsageGap receives failed events whose known stream fields match.
func HasCumulativeUsageGap(failures [][]byte) bool {
	for _, raw := range failures {
		var usage runmodel.UsageObservation
		if json.Unmarshal(raw, &usage) != nil || usage.Semantics != "delta" {
			return true
		}
	}
	return false
}

type UsagePlan struct {
	Changes    []UsageProjection
	Checkpoint UsageCheckpoint
}

// PlanUsageChanges leaves unchanged projections untouched. Source evidence and
// transaction ownership stay with the repository; accounting decisions live here.
func PlanUsageChanges(observations []UsageObservationRecord, previous []UsageProjection, validOrigins map[string]bool) UsagePlan {
	return PlanUsageFromCheckpoint(observations, previous, validOrigins, UsageCheckpoint{})
}

func PlanUsageFromCheckpoint(observations []UsageObservationRecord, previous []UsageProjection, validOrigins map[string]bool, checkpoint UsageCheckpoint) UsagePlan {
	existing := make(map[string]UsageProjection, len(previous))
	for _, p := range previous {
		existing[p.Normalized.ObservationID] = p
	}
	changes := make([]UsageProjection, 0)
	normalized, checkpoint := normalizeUsage(observations, checkpoint)
	for _, n := range normalized {
		origin := n.Normalized.OriginRunID
		if !validOrigins[origin] {
			n.Coverage, n.Reason, origin = "partial", "run_attribution_unknown", ""
		}
		n.Normalized.Completeness, n.Normalized.Reason = n.Coverage, n.Reason
		old, exists := existing[n.Value.ObservationID]
		if exists && old.ID == n.ID && old.RunID == origin && SameUsageInputs(old.Normalized, n.Normalized) {
			continue
		}
		changes = append(changes, UsageProjection{ID: n.ID, RunID: origin, Normalized: n.Normalized, Coverage: n.Coverage, Reason: n.Reason})
	}
	return UsagePlan{Changes: changes, Checkpoint: checkpoint}
}

// SameUsageInputs compares typed JSON without decoding numbers through float64.
// It retains every int64 token and the original exact decimal money strings.
func SameUsageInputs(a, b runmodel.UsageObservation) bool {
	left, leftErr := json.Marshal(a)
	right, rightErr := json.Marshal(b)
	return leftErr == nil && rightErr == nil && bytes.Equal(left, right)
}

func ValueUsageChanges(changes []UsageProjection, history []UsageValuationHistory) []UsageProjection {
	byObservation := make(map[string][]UsageValuationHistory)
	for _, h := range history {
		byObservation[h.ObservationID] = append(byObservation[h.ObservationID], h)
	}
	result := make([]UsageProjection, 0, len(changes))
	for _, change := range changes {
		version := ""
		reused := false
		for _, h := range byObservation[change.Normalized.ObservationID] {
			for _, v := range h.Valuations {
				if version == "" && v.RateVersion != "" {
					version = v.RateVersion
				}
			}
			if SameUsageInputs(h.Normalized, change.Normalized) {
				change.Valuations, reused = h.Valuations, true
				break
			}
		}
		if !reused {
			change.Valuations = pricing.ValueAt(change.Normalized, version)
		}
		usable := false
		for _, v := range change.Valuations {
			usable = usable || (v.Amount != "" && v.Unit != "")
		}
		if !usable && change.Coverage == "complete" {
			change.Coverage, change.Reason = "partial", "valuation_unavailable"
		}
		result = append(result, change)
	}
	return result
}
