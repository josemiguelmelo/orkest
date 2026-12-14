package claudecode

import (
	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

// Pinned adapter source emits per-prompt quota model rows; top-level usage
// is an alternative summary and is never added to these observations.
func (Profile) QualifyUsage(observation *interaction.UsageObservation) {
	if observation.Source != "acp.quota.model_usage" || observation.Model == "" || observation.Provider != "anthropic" || observation.Tokens == nil {
		return
	}
	observation.TokenSemantics = "anthropic-exclusive-input"
	observation.BillingMode = "unknown"
	observation.Completeness = "partial"
	observation.Reason = "native_model_usage_pricing_tier_and_invoice_coverage_unverified"
}
