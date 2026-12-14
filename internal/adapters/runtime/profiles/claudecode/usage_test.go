package claudecode

import (
	"testing"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

func TestPinnedClaudeQuotaModelUsageKeepsCacheExclusiveAndUnknownTier(t *testing.T) {
	input, read, write := int64(100), int64(40), int64(10)
	observation := interaction.UsageObservation{Source: "acp.quota.model_usage", Provider: "anthropic", Model: "claude-sonnet-4-5", Tokens: &interaction.UsageTokens{Input: &input, CacheRead: &read, CacheWrite: &write}}
	(Profile{}).QualifyUsage(&observation)
	if observation.TokenSemantics != "anthropic-exclusive-input" || *observation.Tokens.Input != 100 || observation.PricingTier != "" || observation.BillingMode != "unknown" {
		t.Fatalf("wrong native semantics: %+v", observation)
	}
	observation.Provider = "custom-gateway"
	observation.TokenSemantics = ""
	(Profile{}).QualifyUsage(&observation)
	if observation.TokenSemantics != "" {
		t.Fatal("invented third party billing semantics")
	}
}
