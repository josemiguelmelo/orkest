package httpapi

import (
	"encoding/json"
	"testing"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

func TestUsageTransportPreservesExactAmountAndMissingVersusZero(t *testing.T) {
	zero := int64(0)
	event := interaction.Event{Type: interaction.EventUsageObserved, RunID: "delivery", Usage: &interaction.UsageObservation{Source: "native", ObservationID: "id", OriginRunID: "earlier", Amount: "0.123456789012345678901", Unit: "USD", Tokens: &interaction.UsageTokens{Input: &zero}, Completeness: "partial"}}
	mapped := toWireEvent(event)
	if mapped.Usage == nil || mapped.Usage.Amount != event.Usage.Amount || mapped.Usage.OriginRunID != "earlier" || mapped.RunID != "delivery" || mapped.Usage.Tokens.Input == nil || mapped.Usage.Tokens.CacheRead != nil {
		t.Fatalf("usage transport lost evidence: %+v", mapped)
	}
	data, err := json.Marshal(mapped)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err = json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	usage := payload["usage"].(map[string]any)
	if usage["amount"] != event.Usage.Amount {
		t.Fatal("amount is not exact string", usage)
	}
}
