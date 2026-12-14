package codex

import (
	"math"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

// Pinned adapter source emits per-prompt quota model rows; top-level usage
// is an alternative summary and is never added to these observations.
func (Profile) QualifyUsage(observation *interaction.UsageObservation) {
	if observation.Source != "acp.quota.model_usage" || observation.Model == "" || observation.Provider != "openai" || observation.Tokens == nil {
		return
	}
	observation.TokenSemantics = "anthropic-exclusive-input"
	observation.BillingMode = "unknown"
	observation.Completeness = "partial"
	observation.Reason = "native_model_usage_pricing_tier_and_invoice_coverage_unverified"
	// codex-acp 2.3.0 has already removed cache buckets from input.
	// Normalize back to OpenAI's inclusive-input pricing convention exactly.
	t := observation.Tokens
	if t.Input == nil || t.CacheRead == nil || t.CacheWrite == nil {
		observation.TokenSemantics = ""
		return
	}
	if *t.Input > math.MaxInt64-*t.CacheRead || *t.Input+*t.CacheRead > math.MaxInt64-*t.CacheWrite {
		observation.Tokens = nil
		observation.Completeness = "unavailable"
		observation.Reason = "token_count_overflow"
		return
	}
	input := *t.Input + *t.CacheRead + *t.CacheWrite
	t.Input = &input
	observation.TokenSemantics = "openai-inclusive-input"
}
