package pricing

import (
	"encoding/json"
	"testing"
	"time"

	orchestrationmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

func count(n int64) *int64 { return &n }

func qualifiedObservation() orchestrationmodel.UsageObservation {
	return orchestrationmodel.UsageObservation{
		Provider: "openai", Model: "gpt-4.1-2025-04-14", Semantics: "delta",
		TokenSemantics: "openai-inclusive-input", PricingTier: "standard", Completeness: "complete",
		ObservedAt: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
		Tokens:     &orchestrationmodel.UsageTokens{Input: count(1000000), Output: count(1000000), CacheRead: count(250000), CacheWrite: count(0)},
	}
}

func TestExactPricingDoesNotDoubleChargeCacheOrReasoning(t *testing.T) {
	o := qualifiedObservation()
	o.Tokens.Reasoning = count(100000)
	v := Value(o)[0]
	if v.Amount != "9.625" || v.Unit != "USD" || v.Coverage != "complete" {
		t.Fatalf("inclusive input/cache and output/reasoning: %+v", v)
	}
	if v.RateVersion != "2026-12-05.1" || v.EffectiveDate != "2026-12-05" || v.Reference == "" {
		t.Fatalf("missing pinned rate evidence: %+v", v)
	}
	var saved orchestrationmodel.UsageObservation
	if err := json.Unmarshal(v.Inputs, &saved); err != nil || *saved.Tokens.CacheRead != 250000 {
		t.Fatalf("missing immutable calculation inputs: %s (%v)", v.Inputs, err)
	}
	o.Tokens.Input, o.Tokens.Output, o.Tokens.CacheRead, o.Tokens.Reasoning = count(1), count(0), count(1), count(0)
	if got := Value(o)[0].Amount; got != "0.0000005" {
		t.Fatalf("single cached token lost precision: %s", got)
	}
}

func TestAnthropicExclusiveBucketsAndCacheTTL(t *testing.T) {
	o := qualifiedObservation()
	o.Provider, o.Model, o.TokenSemantics = "anthropic", "claude-sonnet-4-5", "anthropic-exclusive-input"
	o.CacheWriteTTL = "5m"
	o.Tokens = &orchestrationmodel.UsageTokens{Input: count(1000), Output: count(100), CacheRead: count(1000), CacheWrite: count(1000)}
	if got := Value(o)[0].Amount; got != "0.00855" {
		t.Fatalf("5m exclusive bucket calculation: %s", got)
	}
	o.CacheWriteTTL = "1h"
	if got := Value(o)[0].Amount; got != "0.0108" {
		t.Fatalf("1h exclusive bucket calculation: %s", got)
	}
	o.Tokens.Input = count(199000)
	if v := Value(o)[0]; v.Amount != "" || v.Reason != "unsupported_long_context_tier" {
		t.Fatalf("unknown tier guessed: %+v", v)
	}
}

func TestPricingUnavailableInputsNeverBecomeZero(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*orchestrationmodel.UsageObservation)
	}{
		{"unknown-model", func(o *orchestrationmodel.UsageObservation) { o.Model = "unknown" }},
		{"unknown-tier", func(o *orchestrationmodel.UsageObservation) { o.PricingTier = "" }},
		{"missing-cache", func(o *orchestrationmodel.UsageObservation) { o.Tokens.CacheRead = nil }},
		{"unknown-inclusion", func(o *orchestrationmodel.UsageObservation) { o.TokenSemantics = "" }},
		{"negative-count", func(o *orchestrationmodel.UsageObservation) { o.Tokens.Input = count(-1) }},
		{"cache-over-input", func(o *orchestrationmodel.UsageObservation) { o.Tokens.CacheRead = count(1000001) }},
		{"reasoning-over-output", func(o *orchestrationmodel.UsageObservation) { o.Tokens.Reasoning = count(1000001) }},
		{"cumulative", func(o *orchestrationmodel.UsageObservation) { o.Semantics = "cumulative" }},
		{"predates-rate", func(o *orchestrationmodel.UsageObservation) { o.ObservedAt = o.ObservedAt.AddDate(0, 0, -1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := qualifiedObservation()
			tc.edit(&o)
			v := Value(o)[0]
			if v.Amount != "" || v.Coverage != "unavailable" || v.Reason == "" {
				t.Fatalf("unavailable estimate fabricated: %+v", v)
			}
		})
	}
}

func TestReportedAndEstimatedAreSeparateValuations(t *testing.T) {
	o := qualifiedObservation()
	o.Amount, o.Unit, o.BillingMode = "0.123456789012345678901234567890", "credits", "subscription"
	values := Value(o)
	if len(values) != 2 || values[0].Source != "reported" || values[0].Amount != o.Amount || values[0].Unit != "credits" || values[1].Source != "estimated" || values[1].Unit != "USD" || values[1].Reason != "subscription_api_equivalent" {
		t.Fatalf("reported/estimated alternatives changed: %+v", values)
	}
	o.Amount = "NaN"
	if v := Value(o)[0]; v.Amount != "" || v.Reason != "invalid_reported_amount" {
		t.Fatalf("invalid amount accepted: %+v", v)
	}
}

func TestActualZeroAndPartialCoverage(t *testing.T) {
	o := qualifiedObservation()
	o.Tokens = &orchestrationmodel.UsageTokens{Input: count(0), Output: count(0), CacheRead: count(0), CacheWrite: count(0)}
	o.Amount, o.Unit = "0", "USD"
	values := Value(o)
	if values[0].Amount != "0" || values[1].Amount != "0" || values[1].Coverage != "complete" {
		t.Fatalf("real zero lost: %+v", values)
	}
	o.Completeness = "partial"
	if Value(o)[1].Coverage != "partial" {
		t.Fatal("incomplete source became complete")
	}
}

func TestCorrectionKeepsHistoricalRateVersion(t *testing.T) {
	o := qualifiedObservation()
	first := Value(o)[0]
	o.Tokens.Output = count(0)
	corrected := ValueAt(o, first.RateVersion)[0]
	if corrected.Amount != "1.625" || corrected.RateVersion != first.RateVersion {
		t.Fatalf("correction changed pricing version: %+v", corrected)
	}
	if missing := ValueAt(o, "missing-historical-version")[0]; missing.Amount != "" || missing.Coverage != "unavailable" {
		t.Fatalf("missing historical rate silently replaced: %+v", missing)
	}
}
