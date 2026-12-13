package interaction

import "time"

// UsageObservation preserves native accounting evidence independently of its valuation.
// Amount is an exact decimal string; omitted values never mean zero.
type UsageObservation struct {
	Source          string       `json:"source"`
	ObservationID   string       `json:"observationId"`
	Revision        int64        `json:"revision"`
	SourceSequence  *int64       `json:"sourceSequence,omitempty"`
	Scope           string       `json:"scope"`
	Epoch           string       `json:"epoch,omitempty"`
	Semantics       string       `json:"semantics"`
	OriginRunID     string       `json:"originRunId,omitempty"`
	OriginCommandID string       `json:"originCommandId,omitempty"`
	NativeSessionID string       `json:"nativeSessionId"`
	Runtime         string       `json:"runtime"`
	RuntimeVersion  string       `json:"runtimeVersion,omitempty"`
	Provider        string       `json:"provider,omitempty"`
	Model           string       `json:"model,omitempty"`
	ObservedAt      time.Time    `json:"observedAt"`
	Replay          bool         `json:"replay,omitempty"`
	BaselineKnown   bool         `json:"baselineKnown,omitempty"`
	Completeness    string       `json:"completeness"`
	Reason          string       `json:"reason,omitempty"`
	TokenSemantics  string       `json:"tokenSemantics,omitempty"`
	PricingTier     string       `json:"pricingTier,omitempty"`
	CacheWriteTTL   string       `json:"cacheWriteTtl,omitempty"`
	BillingMode     string       `json:"billingMode,omitempty"`
	Tokens          *UsageTokens `json:"tokens,omitempty"`
	Amount          string       `json:"amount,omitempty"`
	Unit            string       `json:"unit,omitempty"`
	ContextUsed     *int64       `json:"contextUsed,omitempty"`
	ContextSize     *int64       `json:"contextSize,omitempty"`
}

// UsageTokens contains independently optional native categories. Inclusion rules
// require source qualification before pricing; context occupancy is excluded.
type UsageTokens struct {
	Input      *int64 `json:"input,omitempty"`
	Output     *int64 `json:"output,omitempty"`
	CacheRead  *int64 `json:"cacheRead,omitempty"`
	CacheWrite *int64 `json:"cacheWrite,omitempty"`
	Reasoning  *int64 `json:"reasoning,omitempty"`
}
