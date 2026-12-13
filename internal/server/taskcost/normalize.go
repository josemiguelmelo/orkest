package taskcost

import (
	"math/big"
	"regexp"
	"sort"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

type (
	UsageObservationRecord struct {
		ID    int64
		Value runmodel.UsageObservation
	}
	NormalizedUsage struct {
		UsageObservationRecord
		Normalized       runmodel.UsageObservation
		Coverage, Reason string
	}
)

// NormalizeUsage deterministically recalculates a source from its latest revisions.
// This also repairs neighboring intervals when an older cumulative sample changes.
func NormalizeUsage(observations []UsageObservationRecord) []NormalizedUsage {
	result, _ := normalizeUsage(observations, UsageCheckpoint{})
	return result
}

// UsageCheckpoint retains the inputs that determine the next cumulative interval.
type UsageCheckpoint struct {
	Previous     *runmodel.UsageObservation
	MaxSequence  *int64
	HasUnordered bool // An unordered sample carried counters that can affect replay.
	SuppressNext bool
	SeenAmount   bool
	SeenTokens   bool
}

func (c UsageCheckpoint) CanAppend(value runmodel.UsageObservation) bool {
	if value.SourceSequence == nil {
		return true
	}
	return !c.HasUnordered && (c.MaxSequence == nil || *value.SourceSequence > *c.MaxSequence)
}

func (c UsageCheckpoint) CanRepairPosition(revisions []UsageObservationRecord) bool {
	if len(revisions) == 0 {
		return false
	}
	latest := revisions[0].Value.SourceSequence
	if latest == nil || c.MaxSequence == nil || *latest >= *c.MaxSequence || c.HasUnordered {
		return false
	}
	for _, revision := range revisions {
		value := revision.Value
		if value.Semantics != "cumulative" || value.SourceSequence == nil || *value.SourceSequence != *latest ||
			(!c.SeenAmount && value.Amount != "") || (!c.SeenTokens && value.Tokens != nil) {
			return false
		}
	}
	return true
}

// CorrectionCheckpoint seeds a repair only when both adjacent positions and
// the presence of earlier counters can be established from the bounded window.
func (c UsageCheckpoint) CorrectionCheckpoint(position int64, earlier, later []UsageObservationRecord) (UsageCheckpoint, bool) {
	if len(earlier) == 0 || len(later) == 0 || c.HasUnordered || c.MaxSequence == nil || position >= *c.MaxSequence {
		return UsageCheckpoint{}, false
	}
	before, after := earlier[0].Value, later[0].Value
	if *after.SourceSequence <= position || (after.Amount == "" && after.Tokens == nil) ||
		(before.Amount == "" && before.Tokens == nil) ||
		(len(earlier) > 1 && *earlier[1].Value.SourceSequence == *before.SourceSequence) ||
		(len(later) > 1 && *later[1].Value.SourceSequence == *after.SourceSequence) ||
		(c.SeenAmount && before.Amount == "") || (c.SeenTokens && before.Tokens == nil) {
		return UsageCheckpoint{}, false
	}
	return UsageCheckpoint{Previous: &before, SeenAmount: before.Amount != "", SeenTokens: before.Tokens != nil}, true
}

func normalizeUsage(observations []UsageObservationRecord, checkpoint UsageCheckpoint) ([]NormalizedUsage, UsageCheckpoint) {
	observations = append([]UsageObservationRecord(nil), observations...)
	sort.Slice(observations, func(i, j int) bool {
		a, b := observations[i].Value, observations[j].Value
		if a.SourceSequence != nil && b.SourceSequence != nil && *a.SourceSequence != *b.SourceSequence {
			return *a.SourceSequence < *b.SourceSequence
		}
		if (a.SourceSequence == nil) != (b.SourceSequence == nil) {
			return a.SourceSequence != nil
		}
		return observations[i].ID < observations[j].ID
	})
	result := make([]NormalizedUsage, 0, len(observations))
	sequences := make(map[int64]int)
	for _, o := range observations {
		if o.Value.Semantics == "cumulative" && o.Value.SourceSequence != nil {
			sequences[*o.Value.SourceSequence]++
		}
	}
	previous := checkpoint.Previous
	seenAmount, seenTokens := checkpoint.SeenAmount, checkpoint.SeenTokens
	for _, o := range observations {
		hasCounters := o.Value.Amount != "" || o.Value.Tokens != nil
		if o.Value.Semantics == "cumulative" {
			if o.Value.SourceSequence == nil {
				checkpoint.HasUnordered = checkpoint.HasUnordered || hasCounters
			} else if checkpoint.MaxSequence == nil || *o.Value.SourceSequence > *checkpoint.MaxSequence {
				checkpoint.MaxSequence = o.Value.SourceSequence
			}
		}
		n := NormalizedUsage{UsageObservationRecord: o, Normalized: o.Value, Coverage: o.Value.Completeness, Reason: o.Value.Reason}
		if n.Coverage != "complete" {
			n.Coverage = "partial"
		}
		if o.Value.Completeness == "unavailable" {
			n.Coverage = "unavailable"
		}
		// Different observations claiming the same native position cannot provide
		// a trustworthy baseline. Discard both allocations and keep the last
		// unambiguous sample, so a lower conflicting counter cannot inflate the
		// next interval. Revisions of one identity were already resolved by SQL.
		if o.Value.Semantics == "cumulative" && o.Value.SourceSequence != nil && sequences[*o.Value.SourceSequence] > 1 {
			n.Normalized.Amount = ""
			n.Normalized.Tokens = nil
			n.Coverage = "partial"
			n.Reason = "cumulative_source_order_ambiguous"
			n.Normalized.Semantics = "delta"
			n.Normalized.Completeness = n.Coverage
			result = append(result, n)
			continue
		}
		if o.Value.Semantics == "cumulative" {
			if o.Value.SourceSequence == nil {
				if previous == nil && o.Value.BaselineKnown {
					n.Coverage = "partial"
					n.Reason = "cumulative_source_order_unknown"
				} else {
					n.Normalized.Amount = ""
					n.Normalized.Tokens = nil
					n.Coverage = "partial"
					n.Reason = "cumulative_source_order_unknown"
				}
			} else if previous == nil {
				if !o.Value.BaselineKnown {
					n.Normalized.Amount = ""
					n.Normalized.Tokens = nil
					n.Coverage = "partial"
					n.Reason = "baseline_unknown"
				}
			} else if previous.SourceSequence == nil || *previous.SourceSequence >= *o.Value.SourceSequence {
				n.Normalized.Amount = ""
				n.Normalized.Tokens = nil
				n.Coverage = "partial"
				n.Reason = "cumulative_source_order_ambiguous"
			} else if previous.Unit != o.Value.Unit || previous.TokenSemantics != o.Value.TokenSemantics || previous.Provider != o.Value.Provider || previous.Model != o.Value.Model {
				n.Normalized.Amount = ""
				n.Normalized.Tokens = nil
				n.Coverage = "partial"
				n.Reason = "cumulative_source_configuration_changed"
			} else {
				if *o.Value.SourceSequence > *previous.SourceSequence+1 && previous.OriginRunID != o.Value.OriginRunID {
					n.Normalized.OriginRunID = ""
					n.Normalized.OriginCommandID = ""
					n.Coverage = "partial"
					n.Reason = "cumulative_gap_attribution_unknown"
				}
				var okay bool
				n.Normalized.Amount, okay = subtractDecimal(o.Value.Amount, previous.Amount)
				if !okay {
					n.Coverage = "partial"
					n.Reason = "counter_reset_or_missing_amount"
				}
				n.Normalized.Tokens, okay = subtractTokens(o.Value.Tokens, previous.Tokens)
				if !okay {
					n.Coverage = "partial"
					n.Reason = "counter_reset_or_missing_tokens"
				}
			}
			if !seenAmount && o.Value.BaselineKnown && o.Value.Amount != "" {
				n.Normalized.Amount = o.Value.Amount
			}
			if !seenTokens && o.Value.BaselineKnown && o.Value.Tokens != nil {
				n.Normalized.Tokens = o.Value.Tokens
			}
			if o.Value.Amount != "" {
				seenAmount = true
			}
			if o.Value.Tokens != nil {
				seenTokens = true
			}
			if checkpoint.SuppressNext {
				n.Normalized.Amount, n.Normalized.Tokens = "", nil
				n.Coverage, n.Reason = "partial", "earlier_projection_failed"
			}
			if hasCounters {
				checkpoint.SuppressNext = false
				copy := o.Value
				previous = &copy
			}
		} else if o.Value.Semantics != "delta" {
			n.Normalized.Amount = ""
			n.Normalized.Tokens = nil
			n.Coverage = "unavailable"
			n.Reason = "usage_semantics_unknown"
		}
		if n.Normalized.Replay && o.Value.Semantics == "delta" && o.Value.ObservationID == "" {
			n.Normalized.Amount = ""
			n.Normalized.Tokens = nil
			n.Coverage = "partial"
			n.Reason = "replay_identity_unknown"
		}
		n.Normalized.Semantics = "delta"
		n.Normalized.Completeness = n.Coverage
		result = append(result, n)
	}
	checkpoint.Previous = previous
	checkpoint.SeenAmount, checkpoint.SeenTokens = seenAmount, seenTokens
	return result, checkpoint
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
	return DecimalString(a), true
}

func DecimalString(value *big.Rat) string { // Native amounts and rates are finite decimals.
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
