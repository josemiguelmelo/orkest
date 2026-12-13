package taskcost

import (
	"reflect"
	"testing"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

func TestNormalizeUsageCumulativeRevisionsAndResets(t *testing.T) {
	one, two, three := int64(1), int64(2), int64(3)
	values := []UsageObservationRecord{{ID: 3, Value: runmodel.UsageObservation{SourceSequence: &three, Semantics: "cumulative", Amount: "0.90", Completeness: "complete"}}, {ID: 1, Value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "0.25", Completeness: "complete", BaselineKnown: true}}, {ID: 2, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "0.60", Completeness: "complete"}}}
	got := NormalizeUsage(values)
	want := []string{"0.25", "0.35", "0.3"}
	for i := range got {
		if got[i].Normalized.Amount != want[i] || got[i].Normalized.Semantics != "delta" {
			t.Fatalf("delta %d: %+v", i, got[i])
		}
	}
	values[1].Value.Amount = "0.30"
	got = NormalizeUsage(values)
	if got[1].Normalized.Amount != "0.3" {
		t.Fatalf("correction did not repair neighbor: %+v", got)
	}
	values[2].Value.Amount = "0.10"
	got = NormalizeUsage(values)
	if got[1].Normalized.Amount != "" || got[1].Coverage != "partial" {
		t.Fatal("reset invented spend", got[1])
	}
}

func TestNormalizeUsageUnknownBaseline(t *testing.T) {
	one, two := int64(1), int64(2)
	got := NormalizeUsage([]UsageObservationRecord{{ID: 1, Value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", Completeness: "complete"}}, {ID: 2, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Completeness: "complete"}}})
	if got[0].Normalized.Amount != "" || got[0].Coverage != "partial" || got[1].Normalized.Amount != "2" {
		t.Fatalf("unknown baseline: %+v", got)
	}
	for _, value := range []string{"1/2", "1e10", "-1", "123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345"} {
		if _, ok := subtractDecimal(value, "0"); ok {
			t.Fatalf("accepted invalid finite amount %q", value)
		}
	}
}

func TestNormalizeUsageDoesNotSubtractIncompatibleSources(t *testing.T) {
	one, two, four := int64(1), int64(2), int64(4)
	first := UsageObservationRecord{ID: 1, Value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", Unit: "USD", Completeness: "complete", BaselineKnown: true, OriginRunID: "first"}}
	second := UsageObservationRecord{ID: 2, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Unit: "EUR", Completeness: "complete", OriginRunID: "second"}}
	got := NormalizeUsage([]UsageObservationRecord{first, second})
	if got[1].Normalized.Amount != "" || got[1].Coverage != "partial" {
		t.Fatal("subtracted unlike currencies", got[1])
	}
	second.Value.Unit = "USD"
	second.Value.SourceSequence = &four
	got = NormalizeUsage([]UsageObservationRecord{first, second})
	if got[1].Normalized.Amount != "2" || got[1].Normalized.OriginRunID != "" || got[1].Coverage != "partial" {
		t.Fatal("gap assigned to current run", got[1])
	}
	first.Value.SourceSequence = nil
	second.Value.SourceSequence = nil
	got = NormalizeUsage([]UsageObservationRecord{first, second})
	if got[0].Normalized.Amount != "10" || got[0].Coverage != "partial" || got[1].Normalized.Amount != "" {
		t.Fatal("unordered counters fabricated incremental usage", got)
	}
}

func TestNormalizeUsagePreservesSubcentPrecision(t *testing.T) {
	got, ok := subtractDecimal("0.123456789012345678901234567890", "0.000000000000000000000000000001")
	if !ok || got != "0.123456789012345678901234567889" {
		t.Fatal("lost exact native precision", got, ok)
	}
	one, two := int64(1), int64(2)
	gotUsage := NormalizeUsage([]UsageObservationRecord{{ID: 1, Value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Completeness: "partial", BaselineKnown: true}}, {ID: 2, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "0.01", Unit: "USD", Completeness: "partial", BaselineKnown: true}}})
	if gotUsage[1].Normalized.Amount != "0.01" {
		t.Fatal("context report swallowed first meaningful baseline", gotUsage)
	}
}

func TestNormalizeUsageConflictingNativePositionsNeverInflateTotals(t *testing.T) {
	one, two, three := int64(1), int64(2), int64(3)
	values := []UsageObservationRecord{
		{ID: 1, Value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", BaselineKnown: true, Completeness: "complete"}},
		{ID: 2, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Completeness: "complete"}},
		{ID: 3, Value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "8", Completeness: "complete"}},
		{ID: 4, Value: runmodel.UsageObservation{SourceSequence: &three, Semantics: "cumulative", Amount: "15", Completeness: "complete"}},
	}
	got := NormalizeUsage(values)
	if got[0].Normalized.Amount != "10" || got[3].Normalized.Amount != "5" {
		t.Fatalf("conflicting position changed total: %+v", got)
	}
	for _, n := range got[1:3] {
		if n.Normalized.Amount != "" || n.Normalized.Tokens != nil || n.Coverage != "partial" || n.Reason != "cumulative_source_order_ambiguous" {
			t.Fatalf("allocated ambiguous position: %+v", n)
		}
	}
	// An ambiguous first position cannot establish a zero baseline for a
	// restored session, even if one of its conflicting samples claims one.
	values[0].Value.SourceSequence = &two
	got = NormalizeUsage(values)
	if got[3].Normalized.Amount != "" || got[3].Reason != "baseline_unknown" {
		t.Fatalf("invented baseline after conflicting first position: %+v", got)
	}
}

func TestUsageCheckpointMatchesFullNormalization(t *testing.T) {
	positions := []int64{1, 2, 4, 5}
	records := make([]UsageObservationRecord, len(positions))
	for i := range positions {
		records[i] = UsageObservationRecord{
			ID: int64(i + 1),
			Value: runmodel.UsageObservation{
				SourceSequence: &positions[i], Semantics: "cumulative", BaselineKnown: true,
				Completeness: "complete", Amount: []string{"1.5", "2.5", "7", "8"}[i], Unit: "USD",
			},
		}
	}
	var incremental []NormalizedUsage
	var checkpoint UsageCheckpoint
	for _, record := range records {
		if !checkpoint.CanAppend(record.Value) {
			t.Fatalf("ordered sample unexpectedly required history: %+v", record)
		}
		var rows []NormalizedUsage
		rows, checkpoint = normalizeUsage([]UsageObservationRecord{record}, checkpoint)
		incremental = append(incremental, rows...)
	}
	if full := NormalizeUsage(records); !reflect.DeepEqual(incremental, full) {
		t.Fatalf("incremental=%+v full=%+v", incremental, full)
	}

	position := int64(3)
	late := UsageObservationRecord{ID: 9, Value: records[1].Value}
	late.Value.SourceSequence, late.Value.Amount = &position, "4"
	seed, ok := checkpoint.CorrectionCheckpoint(position, []UsageObservationRecord{records[1], records[0]}, records[2:])
	if !ok {
		t.Fatal("late sample unexpectedly required history")
	}
	corrected, _ := normalizeUsage([]UsageObservationRecord{late, records[2]}, seed)
	full := NormalizeUsage(append(records, late))
	if !reflect.DeepEqual(corrected, full[2:4]) {
		t.Fatalf("local correction=%+v full=%+v", corrected, full)
	}
}

func TestUsageCheckpointAppendsAfterUnorderedContextReport(t *testing.T) {
	one, two := int64(1), int64(2)
	first := UsageObservationRecord{ID: 1, Value: runmodel.UsageObservation{Semantics: "cumulative", SourceSequence: &one, Amount: "1", Unit: "USD", BaselineKnown: true}}
	context := UsageObservationRecord{ID: 2, Value: runmodel.UsageObservation{Semantics: "cumulative", ContextUsed: &one}}
	last := UsageObservationRecord{ID: 3, Value: runmodel.UsageObservation{Semantics: "cumulative", SourceSequence: &two, Amount: "2", Unit: "USD"}}
	_, checkpoint := normalizeUsage([]UsageObservationRecord{first}, UsageCheckpoint{})
	contextRows, checkpoint := normalizeUsage([]UsageObservationRecord{context}, checkpoint)
	if !checkpoint.CanAppend(last.Value) {
		t.Fatal("an unordered report without accounting counters forced a source replay")
	}
	lastRows, _ := normalizeUsage([]UsageObservationRecord{last}, checkpoint)
	full := NormalizeUsage([]UsageObservationRecord{first, context, last})
	if !reflect.DeepEqual(append(lastRows, contextRows...), full[1:]) {
		t.Fatalf("incremental ordered=%+v unordered=%+v full=%+v", lastRows, contextRows, full)
	}
}
