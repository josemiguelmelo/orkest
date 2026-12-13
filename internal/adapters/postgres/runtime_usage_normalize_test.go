package postgres

import (
	"testing"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

func TestNormalizeUsageCumulativeRevisionsAndResets(t *testing.T) {
	one, two, three := int64(1), int64(2), int64(3)
	values := []sourceObservation{{id: 3, value: runmodel.UsageObservation{SourceSequence: &three, Semantics: "cumulative", Amount: "0.90", Completeness: "complete"}}, {id: 1, value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "0.25", Completeness: "complete", BaselineKnown: true}}, {id: 2, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "0.60", Completeness: "complete"}}}
	got := normalizeUsage(values)
	want := []string{"0.25", "0.35", "0.3"}
	for i := range got {
		if got[i].normalized.Amount != want[i] || got[i].normalized.Semantics != "delta" {
			t.Fatalf("delta %d: %+v", i, got[i])
		}
	}
	values[1].value.Amount = "0.30"
	got = normalizeUsage(values)
	if got[1].normalized.Amount != "0.3" {
		t.Fatalf("correction did not repair neighbor: %+v", got)
	}
	values[2].value.Amount = "0.10"
	got = normalizeUsage(values)
	if got[1].normalized.Amount != "" || got[1].coverage != "partial" {
		t.Fatal("reset invented spend", got[1])
	}
}

func TestNormalizeUsageUnknownBaseline(t *testing.T) {
	one, two := int64(1), int64(2)
	got := normalizeUsage([]sourceObservation{{id: 1, value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", Completeness: "complete"}}, {id: 2, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Completeness: "complete"}}})
	if got[0].normalized.Amount != "" || got[0].coverage != "partial" || got[1].normalized.Amount != "2" {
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
	first := sourceObservation{id: 1, value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", Unit: "USD", Completeness: "complete", BaselineKnown: true, OriginRunID: "first"}}
	second := sourceObservation{id: 2, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Unit: "EUR", Completeness: "complete", OriginRunID: "second"}}
	got := normalizeUsage([]sourceObservation{first, second})
	if got[1].normalized.Amount != "" || got[1].coverage != "partial" {
		t.Fatal("subtracted unlike currencies", got[1])
	}
	second.value.Unit = "USD"
	second.value.SourceSequence = &four
	got = normalizeUsage([]sourceObservation{first, second})
	if got[1].normalized.Amount != "2" || got[1].normalized.OriginRunID != "" || got[1].coverage != "partial" {
		t.Fatal("gap assigned to current run", got[1])
	}
	first.value.SourceSequence = nil
	second.value.SourceSequence = nil
	got = normalizeUsage([]sourceObservation{first, second})
	if got[0].normalized.Amount != "10" || got[0].coverage != "partial" || got[1].normalized.Amount != "" {
		t.Fatal("unordered counters fabricated incremental usage", got)
	}
}

func TestNormalizeUsagePreservesSubcentPrecision(t *testing.T) {
	got, ok := subtractDecimal("0.123456789012345678901234567890", "0.000000000000000000000000000001")
	if !ok || got != "0.123456789012345678901234567889" {
		t.Fatal("lost exact native precision", got, ok)
	}
	one, two := int64(1), int64(2)
	gotUsage := normalizeUsage([]sourceObservation{{id: 1, value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Completeness: "partial", BaselineKnown: true}}, {id: 2, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "0.01", Unit: "USD", Completeness: "partial", BaselineKnown: true}}})
	if gotUsage[1].normalized.Amount != "0.01" {
		t.Fatal("context report swallowed first meaningful baseline", gotUsage)
	}
}

func TestNormalizeUsageConflictingNativePositionsNeverInflateTotals(t *testing.T) {
	one, two, three := int64(1), int64(2), int64(3)
	values := []sourceObservation{
		{id: 1, value: runmodel.UsageObservation{SourceSequence: &one, Semantics: "cumulative", Amount: "10", BaselineKnown: true, Completeness: "complete"}},
		{id: 2, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "12", Completeness: "complete"}},
		{id: 3, value: runmodel.UsageObservation{SourceSequence: &two, Semantics: "cumulative", Amount: "8", Completeness: "complete"}},
		{id: 4, value: runmodel.UsageObservation{SourceSequence: &three, Semantics: "cumulative", Amount: "15", Completeness: "complete"}},
	}
	got := normalizeUsage(values)
	if got[0].normalized.Amount != "10" || got[3].normalized.Amount != "5" {
		t.Fatalf("conflicting position changed total: %+v", got)
	}
	for _, n := range got[1:3] {
		if n.normalized.Amount != "" || n.normalized.Tokens != nil || n.coverage != "partial" || n.reason != "cumulative_source_order_ambiguous" {
			t.Fatalf("allocated ambiguous position: %+v", n)
		}
	}
	// An ambiguous first position cannot establish a zero baseline for a
	// restored session, even if one of its conflicting samples claims one.
	values[0].value.SourceSequence = &two
	got = normalizeUsage(values)
	if got[3].normalized.Amount != "" || got[3].reason != "baseline_unknown" {
		t.Fatalf("invented baseline after conflicting first position: %+v", got)
	}
}
