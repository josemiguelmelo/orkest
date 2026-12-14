package codex

import (
	"math"
	"testing"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

func TestPinnedQuotaUsageRestoresInclusiveInputWithoutRebillingReasoning(t *testing.T) {
	input, read, write, output, reasoning := int64(100), int64(40), int64(10), int64(30), int64(20)
	observation := interaction.UsageObservation{Source: "acp.quota.model_usage", Provider: "openai", Model: "gpt-4.1", Tokens: &interaction.UsageTokens{Input: &input, CacheRead: &read, CacheWrite: &write, Output: &output, Reasoning: &reasoning}}
	(Profile{}).QualifyUsage(&observation)
	if observation.TokenSemantics != "openai-inclusive-input" || *observation.Tokens.Input != 150 || *observation.Tokens.Output != 30 || *observation.Tokens.Reasoning != 20 || observation.PricingTier != "" {
		t.Fatalf("wrong pinned semantics: %+v", observation)
	}
	input = math.MaxInt64
	observation.Tokens.Input = &input
	(Profile{}).QualifyUsage(&observation)
	if observation.Tokens != nil || observation.Completeness != "unavailable" {
		t.Fatal("overflow accepted")
	}
}
