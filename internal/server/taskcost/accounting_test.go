package taskcost

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost/pricing"
)

func accountingSample(id, position, input int64) UsageObservationRecord {
	zero := int64(0)
	return UsageObservationRecord{ID: id, Value: runmodel.UsageObservation{
		ObservationID: fmt.Sprint(id), OriginRunID: "run", SourceSequence: &position,
		Semantics: "cumulative", Completeness: "complete", BaselineKnown: true,
		Provider: "openai", Model: "gpt-4.1", TokenSemantics: "openai-inclusive-input", PricingTier: "standard",
		ObservedAt: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
		Tokens:     &runmodel.UsageTokens{Input: &input, Output: &zero, CacheRead: &zero, CacheWrite: &zero},
	}}
}

func TestAccountingCorrectionPreservesExactLargeCounts(t *testing.T) {
	first, second := accountingSample(1, 1, 1000), accountingSample(2, 2, 9007199254741992)
	records := []UsageObservationRecord{first, second}
	plan := PlanUsageChanges(records, nil, map[string]bool{"run": true})
	old := ValueUsageChanges(plan.Changes, nil)
	var history []UsageValuationHistory
	for _, p := range old {
		// Match a PostgreSQL JSON round trip, retaining typed int64 values.
		data, _ := json.Marshal(p.Normalized)
		var restored runmodel.UsageObservation
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		history = append(history, UsageValuationHistory{ObservationID: restored.ObservationID, Normalized: restored, Valuations: p.Valuations})
	}
	corrected := int64(999)
	records[0].ID = 3
	records[0].Value.Tokens = &runmodel.UsageTokens{Input: &corrected, Output: first.Value.Tokens.Output, CacheRead: first.Value.Tokens.CacheRead, CacheWrite: first.Value.Tokens.CacheWrite}
	records[0].Value.Revision++
	plan = PlanUsageChanges(records, old, map[string]bool{"run": true})
	if len(plan.Changes) != 2 {
		t.Fatalf("correction did not repair its neighbor: %+v", plan)
	}
	updated := ValueUsageChanges(plan.Changes, history)
	for _, p := range updated {
		if p.ID != second.ID {
			continue
		}
		if *p.Normalized.Tokens.Input != 9007199254740993 {
			t.Fatalf("lost exact increment: %d", *p.Normalized.Tokens.Input)
		}
		if SameUsageInputs(old[1].Normalized, p.Normalized) {
			t.Fatal("distinct int64 counters compare equal")
		}
		if p.Valuations[0].Amount == old[1].Valuations[0].Amount {
			t.Fatal("reused a valuation for changed exact inputs")
		}
		if p.Valuations[0].RateVersion != old[1].Valuations[0].RateVersion {
			t.Fatal("correction changed historical rate version")
		}
	}
}

func TestAccountingOnlyChangesAffectedIntervals(t *testing.T) {
	records := make([]UsageObservationRecord, 1000)
	for i := range records {
		records[i] = accountingSample(int64(i+1), int64(i+1), int64((i+1)*100))
	}
	valid := map[string]bool{"run": true}
	prior := PlanUsageChanges(records, nil, valid).Changes
	if len(PlanUsageChanges(records, prior, valid).Changes) != 0 {
		t.Fatal("replay rewrote unchanged projections")
	}
	// Revising a middle sample affects itself and its immediate successor.
	revised := int64(50001)
	records[499].Value.Tokens = &runmodel.UsageTokens{Input: &revised, Output: records[499].Value.Tokens.Output, CacheRead: records[499].Value.Tokens.CacheRead, CacheWrite: records[499].Value.Tokens.CacheWrite}
	records[499].ID = 1001
	records[499].Value.Revision++
	changed := PlanUsageChanges(records, prior, valid).Changes
	if len(changed) != 2 || changed[0].Normalized.ObservationID != "500" || changed[1].Normalized.ObservationID != "501" {
		t.Fatalf("unrelated intervals changed: %+v", changed)
	}
}

func TestAccountingIndependentDeltasDoNotRequireSourceHistory(t *testing.T) {
	record := accountingSample(1, 1, 100)
	record.Value.Semantics = "delta"
	if RequiresUsageSourceContext([]UsageObservationRecord{record}) {
		t.Fatal("delta requested full source history")
	}
	earlier := record
	earlier.Value.Semantics = "cumulative"
	if !RequiresUsageSourceContext([]UsageObservationRecord{record, earlier}) {
		t.Fatal("cumulative-to-delta correction lost its neighbors")
	}
}

func TestAccountingUnavailableHistoryDoesNotAdoptCurrentRates(t *testing.T) {
	record := accountingSample(1, 1, 100)
	record.Value.Semantics = "delta"
	changes := PlanUsageChanges([]UsageObservationRecord{record}, nil, map[string]bool{"run": true}).Changes
	old := changes[0].Normalized
	old.Amount = "0"
	result := ValueUsageChanges(changes, []UsageValuationHistory{{ObservationID: old.ObservationID, Normalized: old, Valuations: []costmodel.Valuation{{Source: "estimated", RateVersion: "missing-historical-version"}}}})
	if result[0].Valuations[0].Amount != "" || result[0].Coverage != "partial" {
		t.Fatal("unavailable historical catalog silently replaced")
	}
	if fresh := pricing.Value(changes[0].Normalized)[0]; fresh.Amount == "" {
		t.Fatal("fixture did not qualify for today's rates")
	}
}

func TestSummaryVisitLimitDoesNotChangeAccountingCoverage(t *testing.T) {
	facts := SummaryFacts{ObservedRuns: 1, Observations: 1, Complete: 1}
	stages := []costmodel.Stage{{WorkflowID: "workflow", StageID: "stage", Visits: []costmodel.Visit{}}}
	visits := make([]StageVisit, SummaryVisitLimit+1)
	for i := range visits {
		visits[i] = StageVisit{WorkflowID: "workflow", StageID: "stage"}
	}
	summary := BuildCostSummary(facts, map[string]int64{"completed": 1}, stages, nil, visits)
	if summary.Coverage != "complete" || !summary.Truncated || len(summary.Stages[0].Visits) != SummaryVisitLimit {
		t.Fatalf("visit display limit changed accounting coverage: %s (%d visits)", summary.Coverage, len(summary.Stages[0].Visits))
	}
}
