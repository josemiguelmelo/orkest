package postgres

import (
	"encoding/json"
	"math/big"
	"regexp"
	"sort"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

type (
	sourceObservation struct {
		id    int64
		value runmodel.UsageObservation
	}
	normalizedUsage struct {
		sourceObservation
		normalized       runmodel.UsageObservation
		coverage, reason string
	}
)

// normalizeUsage deterministically recalculates a source from its latest revisions.
// This also repairs neighboring intervals when an older cumulative sample changes.
func normalizeUsage(observations []sourceObservation) []normalizedUsage {
	observations = append([]sourceObservation(nil), observations...)
	sort.Slice(observations, func(i, j int) bool {
		a, b := observations[i].value, observations[j].value
		if a.SourceSequence != nil && b.SourceSequence != nil && *a.SourceSequence != *b.SourceSequence {
			return *a.SourceSequence < *b.SourceSequence
		}
		if (a.SourceSequence == nil) != (b.SourceSequence == nil) {
			return a.SourceSequence != nil
		}
		return observations[i].id < observations[j].id
	})
	result := make([]normalizedUsage, 0, len(observations))
	sequences := make(map[int64]int)
	for _, o := range observations {
		if o.value.Semantics == "cumulative" && o.value.SourceSequence != nil {
			sequences[*o.value.SourceSequence]++
		}
	}
	var previous *runmodel.UsageObservation
	seenAmount, seenTokens := false, false
	for _, o := range observations {
		n := normalizedUsage{sourceObservation: o, normalized: o.value, coverage: o.value.Completeness, reason: o.value.Reason}
		if n.coverage != "complete" {
			n.coverage = "partial"
		}
		if o.value.Completeness == "unavailable" {
			n.coverage = "unavailable"
		}
		// Different observations claiming the same native position cannot provide
		// a trustworthy baseline. Discard both allocations and keep the last
		// unambiguous sample, so a lower conflicting counter cannot inflate the
		// next interval. Revisions of one identity were already resolved by SQL.
		if o.value.Semantics == "cumulative" && o.value.SourceSequence != nil && sequences[*o.value.SourceSequence] > 1 {
			n.normalized.Amount = ""
			n.normalized.Tokens = nil
			n.coverage = "partial"
			n.reason = "cumulative_source_order_ambiguous"
			n.normalized.Semantics = "delta"
			n.normalized.Completeness = n.coverage
			result = append(result, n)
			continue
		}
		if o.value.Semantics == "cumulative" {
			if o.value.SourceSequence == nil {
				if previous == nil && o.value.BaselineKnown {
					n.coverage = "partial"
					n.reason = "cumulative_source_order_unknown"
				} else {
					n.normalized.Amount = ""
					n.normalized.Tokens = nil
					n.coverage = "partial"
					n.reason = "cumulative_source_order_unknown"
				}
			} else if previous == nil {
				if !o.value.BaselineKnown {
					n.normalized.Amount = ""
					n.normalized.Tokens = nil
					n.coverage = "partial"
					n.reason = "baseline_unknown"
				}
			} else if previous.SourceSequence == nil || *previous.SourceSequence >= *o.value.SourceSequence {
				n.normalized.Amount = ""
				n.normalized.Tokens = nil
				n.coverage = "partial"
				n.reason = "cumulative_source_order_ambiguous"
			} else if previous.Unit != o.value.Unit || previous.TokenSemantics != o.value.TokenSemantics || previous.Provider != o.value.Provider || previous.Model != o.value.Model {
				n.normalized.Amount = ""
				n.normalized.Tokens = nil
				n.coverage = "partial"
				n.reason = "cumulative_source_configuration_changed"
			} else {
				if *o.value.SourceSequence-*previous.SourceSequence > 1 && previous.OriginRunID != o.value.OriginRunID {
					n.normalized.OriginRunID = ""
					n.normalized.OriginCommandID = ""
					n.coverage = "partial"
					n.reason = "cumulative_gap_attribution_unknown"
				}
				var okay bool
				n.normalized.Amount, okay = subtractDecimal(o.value.Amount, previous.Amount)
				if !okay {
					n.coverage = "partial"
					n.reason = "counter_reset_or_missing_amount"
				}
				n.normalized.Tokens, okay = subtractTokens(o.value.Tokens, previous.Tokens)
				if !okay {
					n.coverage = "partial"
					n.reason = "counter_reset_or_missing_tokens"
				}
			}
			if !seenAmount && o.value.BaselineKnown && o.value.Amount != "" {
				n.normalized.Amount = o.value.Amount
			}
			if !seenTokens && o.value.BaselineKnown && o.value.Tokens != nil {
				n.normalized.Tokens = o.value.Tokens
			}
			if o.value.Amount != "" {
				seenAmount = true
			}
			if o.value.Tokens != nil {
				seenTokens = true
			}
			if o.value.Amount != "" || o.value.Tokens != nil {
				copy := o.value
				previous = &copy
			}
		} else if o.value.Semantics != "delta" {
			n.normalized.Amount = ""
			n.normalized.Tokens = nil
			n.coverage = "unavailable"
			n.reason = "usage_semantics_unknown"
		}
		if n.normalized.Replay && o.value.Semantics == "delta" && o.value.ObservationID == "" {
			n.normalized.Amount = ""
			n.normalized.Tokens = nil
			n.coverage = "partial"
			n.reason = "replay_identity_unknown"
		}
		n.normalized.Semantics = "delta"
		n.normalized.Completeness = n.coverage
		result = append(result, n)
	}
	return result
}

var usageDecimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func subtractDecimal(current, previous string) (string, bool) {
	if current == "" && previous == "" {
		return "", true
	}
	if len(current) > 100 || len(previous) > 100 || !usageDecimal.MatchString(current) || !usageDecimal.MatchString(previous) {
		return "", false
	}
	a, ok := new(big.Rat).SetString(current)
	if !ok {
		return "", false
	}
	b, ok := new(big.Rat).SetString(previous)
	if !ok {
		return "", false
	}
	a.Sub(a, b)
	if a.Sign() < 0 {
		return "", false
	}
	return decimalString(a), true
}

func decimalString(value *big.Rat) string { // Native amounts and rates are finite decimals.
	denominator := new(big.Int).Set(value.Denom())
	two, five := big.NewInt(2), big.NewInt(5)
	remainder := new(big.Int)
	scale := 0
	for denominator.Sign() > 0 {
		q := new(big.Int)
		q.QuoRem(denominator, two, remainder)
		if remainder.Sign() != 0 {
			break
		}
		denominator = q
		scale++
	}
	fives := 0
	for denominator.Sign() > 0 {
		q := new(big.Int)
		q.QuoRem(denominator, five, remainder)
		if remainder.Sign() != 0 {
			break
		}
		denominator = q
		fives++
	}
	if fives > scale {
		scale = fives
	}
	return value.FloatString(scale)
}

func subtractTokens(current, previous *runmodel.UsageTokens) (*runmodel.UsageTokens, bool) {
	if current == nil && previous == nil {
		return nil, true
	}
	if current == nil || previous == nil {
		return nil, false
	}
	result := &runmodel.UsageTokens{}
	okay := true
	pairs := []struct {
		a, b *int64
		out  **int64
	}{{current.Input, previous.Input, &result.Input}, {current.Output, previous.Output, &result.Output}, {current.CacheRead, previous.CacheRead, &result.CacheRead}, {current.CacheWrite, previous.CacheWrite, &result.CacheWrite}, {current.Reasoning, previous.Reasoning, &result.Reasoning}}
	for _, pair := range pairs {
		if pair.a == nil && pair.b == nil {
			continue
		}
		if pair.a == nil || pair.b == nil || *pair.a < *pair.b {
			okay = false
			continue
		}
		v := *pair.a - *pair.b
		*pair.out = &v
	}
	return result, okay
}
func encodeUsage(value any) []byte { data, _ := json.Marshal(value); return data }
