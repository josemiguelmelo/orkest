package agentctlhttp

import (
	"testing"

	wire "github.com/josemiguelmelo/orkest/internal/contracts/agentctl/v1"
)

func TestUsageIngestionMappingPreservesOriginAndOptionalCounts(t *testing.T) {
	zero := int64(0)
	event := wire.Event{Type: "usage_observed", RunID: "transport", Usage: &wire.UsageObservation{ObservationID: "native", OriginRunID: "original", OriginCommandID: "old-command", Amount: "0.123456789012345678901", Unit: "USD", Tokens: &wire.UsageTokens{Input: &zero}, Replay: true, Completeness: "partial"}}
	mapped := fromWireEvent(event)
	if mapped.Usage == nil || mapped.Usage.Amount != event.Usage.Amount || mapped.Usage.OriginRunID != "original" || mapped.RunID != "transport" || !mapped.Usage.Replay || mapped.Usage.Tokens.Input == nil || *mapped.Usage.Tokens.Input != 0 || mapped.Usage.Tokens.CacheRead != nil {
		t.Fatalf("ingestion mapping lost accounting evidence: %+v", mapped)
	}
}
