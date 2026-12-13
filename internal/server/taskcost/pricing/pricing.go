// Package pricing values qualified token observations using an immutable rate catalog.
package pricing

import (
	"embed"
	"encoding/json"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"

	orchestrationmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

// Catalog versions are append-only. Retain every file used by a saved valuation.
//
//go:embed catalogs/*.json
var catalogs embed.FS

type rate struct {
	Provider       string   `json:"provider"`
	Models         []string `json:"models"`
	TokenSemantics string   `json:"tokenSemantics"`
	Input          string   `json:"input"`
	Output         string   `json:"output"`
	CacheRead      string   `json:"cacheRead"`
	CacheWrite     string   `json:"cacheWrite"`
	CacheWriteHour string   `json:"cacheWriteHour"`
	MaxInput       int64    `json:"maxInput"`
	Reference      string   `json:"reference"`
}

type catalog struct {
	Version       string `json:"version"`
	EffectiveDate string `json:"effectiveDate"`
	Rates         []rate `json:"rates"`
}

var decimalPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// Value retains reported amounts and an independent API-equivalent valuation.
// Callers persist the returned evidence; reads never reprice old observations.
// Reported and estimated amounts are alternative views and must not be added.
func Value(o orchestrationmodel.UsageObservation) []costmodel.Valuation {
	return ValueAt(o, "")
}

// ValueAt keeps corrections on their original pricing version. An unavailable
// historical version fails visibly instead of silently adopting today's rates.
func ValueAt(o orchestrationmodel.UsageObservation, rateVersion string) []costmodel.Valuation {
	inputs, _ := json.Marshal(o)
	values := make([]costmodel.Valuation, 0, 2)
	if o.Amount != "" && o.Unit != "" {
		v := costmodel.Valuation{Source: "reported", Unit: o.Unit, Inputs: inputs, Coverage: o.Completeness}
		if len(o.Amount) <= 100 && decimalPattern.MatchString(o.Amount) {
			v.Amount = o.Amount
		} else {
			v.Coverage, v.Reason = "unavailable", "invalid_reported_amount"
		}
		if v.Coverage == "" {
			v.Coverage = "partial"
		}
		values = append(values, v)
	}
	return append(values, estimate(o, inputs, rateVersion))
}

func estimate(o orchestrationmodel.UsageObservation, inputs json.RawMessage, rateVersion string) costmodel.Valuation {
	v := costmodel.Valuation{Source: "estimated", Inputs: inputs, Coverage: "unavailable"}
	if o.Semantics != "delta" {
		v.Reason = "incremental_usage_required"
		return v
	}
	if o.PricingTier != "standard" {
		v.Reason = "unknown_or_unsupported_pricing_tier"
		return v
	}
	c, ok := selectCatalog(o.ObservedAt, rateVersion)
	if !ok {
		v.Reason = "no_effective_rate_for_observation"
		return v
	}
	var matched *rate
	for i := range c.Rates {
		r := &c.Rates[i]
		if r.Provider == o.Provider && slices.Contains(r.Models, o.Model) && r.TokenSemantics == o.TokenSemantics {
			matched = r
			break
		}
	}
	if matched == nil {
		v.Reason = "unsupported_model_or_token_semantics"
		return v
	}
	v.RateVersion, v.EffectiveDate, v.Reference = c.Version, c.EffectiveDate, matched.Reference
	effective, err := time.Parse(time.DateOnly, c.EffectiveDate)
	if err != nil || o.ObservedAt.IsZero() || o.ObservedAt.Before(effective) {
		v.Reason = "no_effective_rate_for_observation"
		return v
	}
	t := o.Tokens
	if t == nil || t.Input == nil || t.Output == nil || t.CacheRead == nil || t.CacheWrite == nil {
		v.Reason = "incomplete_billable_token_categories"
		return v
	}
	for _, count := range []*int64{t.Input, t.Output, t.CacheRead, t.CacheWrite, t.Reasoning} {
		if count != nil && *count < 0 {
			v.Reason = "negative_token_count"
			return v
		}
	}
	if t.Reasoning != nil && *t.Reasoning > *t.Output {
		v.Reason = "inconsistent_inclusive_reasoning"
		return v
	}
	input := *t.Input
	if matched.TokenSemantics == "openai-inclusive-input" {
		if *t.CacheRead > input || *t.CacheWrite != 0 {
			v.Reason = "inconsistent_openai_token_categories"
			return v
		}
		input -= *t.CacheRead
	} else {
		totalInput := new(big.Int).Add(big.NewInt(input), big.NewInt(*t.CacheRead))
		totalInput.Add(totalInput, big.NewInt(*t.CacheWrite))
		if matched.MaxInput > 0 && totalInput.Cmp(big.NewInt(matched.MaxInput)) > 0 {
			v.Reason = "unsupported_long_context_tier"
			return v
		}
		if *t.CacheWrite != 0 && o.CacheWriteTTL != "5m" && o.CacheWriteTTL != "1h" {
			v.Reason = "unknown_cache_write_ttl"
			return v
		}
	}
	writeRate := matched.CacheWrite
	if matched.TokenSemantics == "anthropic-exclusive-input" && o.CacheWriteTTL == "1h" {
		writeRate = matched.CacheWriteHour
	}
	total := new(big.Rat)
	for _, bucket := range []struct {
		count int64
		price string
	}{
		{input, matched.Input}, {*t.Output, matched.Output}, {*t.CacheRead, matched.CacheRead}, {*t.CacheWrite, writeRate},
	} {
		price, ok := new(big.Rat).SetString(bucket.price)
		if !ok {
			v.Reason = "invalid_rate_catalog"
			return v
		}
		total.Add(total, price.Mul(price, new(big.Rat).SetInt64(bucket.count)))
	}
	total.Quo(total, big.NewRat(1000000, 1))
	v.Amount, v.Unit, v.Coverage = decimal(total), "USD", "complete"
	if o.Completeness != "complete" {
		v.Coverage = "partial"
	}
	if o.BillingMode == "subscription" {
		v.Reason = "subscription_api_equivalent"
	} else {
		v.Reason = "api_equivalent_not_invoice"
	}
	return v
}

func selectCatalog(at time.Time, version string) (catalog, bool) {
	files, err := catalogs.ReadDir("catalogs")
	if err != nil {
		return catalog{}, false
	}
	var selected catalog
	for _, file := range files {
		data, err := catalogs.ReadFile("catalogs/" + file.Name())
		if err != nil {
			return catalog{}, false
		}
		var c catalog
		if json.Unmarshal(data, &c) != nil {
			return catalog{}, false
		}
		if version != "" {
			if c.Version == version {
				return c, true
			}
			continue
		}
		effective, err := time.Parse(time.DateOnly, c.EffectiveDate)
		if err == nil && !at.Before(effective) && c.EffectiveDate > selected.EffectiveDate {
			selected = c
		}
	}
	return selected, selected.Version != ""
}

func decimal(value *big.Rat) string {
	text := strings.TrimRight(strings.TrimRight(value.FloatString(12), "0"), ".")
	if text == "-0" || text == "" {
		return "0"
	}
	return text
}
