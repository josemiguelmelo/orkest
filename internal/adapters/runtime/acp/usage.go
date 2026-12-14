package acp

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
	agentruntime "github.com/josemiguelmelo/orkest/internal/agentctl/runtime"
)

var (
	exactAmount  = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)
	currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)
)

// usageNotification reads monetary lexemes before the SDK's float64 cost type.
// Unknown token inclusion semantics stay partial and are never guessed here.
func (c *client) usageNotification(raw json.RawMessage) (bool, error) {
	var notification struct {
		SessionID string `json:"sessionId"`
		Update    struct {
			Kind string `json:"sessionUpdate"`
			Used *int64 `json:"used"`
			Size *int64 `json:"size"`
			Cost *struct {
				Amount   json.Number `json:"amount"`
				Currency string      `json:"currency"`
			} `json:"cost"`
		} `json:"update"`
	}
	decodeErr := json.Unmarshal(raw, &notification)
	if decodeErr != nil {
		// Preserve the routing tag even if optional telemetry fields are malformed.
		var header struct {
			SessionID string `json:"sessionId"`
			Update    struct {
				Kind string `json:"sessionUpdate"`
			} `json:"update"`
		}
		if json.Unmarshal(raw, &header) != nil {
			return false, nil
		}
		notification.SessionID, notification.Update.Kind = header.SessionID, header.Update.Kind
	}
	if notification.Update.Kind != "usage_update" {
		return false, nil
	}
	c.mu.Lock()
	matches, callbacks := notification.SessionID == c.sessionID, c.callbacks
	c.mu.Unlock()
	if !matches {
		return true, nil
	}
	sink, ok := callbacks.(agentruntime.UsageCallbacks)
	if !ok {
		return true, nil
	}
	observation := interaction.UsageObservation{Source: "acp.session_usage", ObservationID: fmt.Sprintf("%x", sha256.Sum256(raw)), Scope: "session", Semantics: "cumulative", NativeSessionID: notification.SessionID, Completeness: "partial", Reason: "session_scope_without_native_order_or_precise_run_origin", ContextUsed: notification.Update.Used, ContextSize: notification.Update.Size}
	if decodeErr != nil {
		observation.ContextUsed, observation.ContextSize = nil, nil
		observation.Reason = "malformed_native_usage"
		return true, sink.Usage(observation)
	}
	if notification.Update.Cost != nil {
		amount, currency := notification.Update.Cost.Amount.String(), notification.Update.Cost.Currency
		if exactAmount.MatchString(amount) && len(amount) <= 100 && currencyCode.MatchString(currency) {
			observation.Amount, observation.Unit = amount, currency
		} else {
			observation.Reason = "malformed_reported_amount"
		}
	}
	return true, sink.Usage(observation)
}

func logUsageFailure(err error) {
	if err != nil {
		slog.Warn("runtime usage could not be recorded", "error_type", fmt.Sprintf("%T", err))
	}
}

func (c *client) promptUsage(sessionID string, raw json.RawMessage) error {
	sink, ok := c.callbacks.(agentruntime.UsageCallbacks)
	if !ok {
		return nil
	}
	if handled, err := c.promptModelUsage(sessionID, raw, sink); handled {
		return err
	}
	var result struct {
		Usage *struct {
			Input           *int64 `json:"inputTokens"`
			Output          *int64 `json:"outputTokens"`
			CacheRead       *int64 `json:"cachedReadTokens"`
			CacheWrite      *int64 `json:"cachedWriteTokens"`
			CacheWriteInput *int64 `json:"cacheWriteInputTokens"`
			Reasoning       *int64 `json:"thoughtTokens"`
		} `json:"usage"`
	}
	observation := interaction.UsageObservation{Source: "acp.prompt_response", ObservationID: "response", Scope: "request", Semantics: "delta", NativeSessionID: sessionID, Completeness: "unavailable", Reason: "runtime_did_not_report_usage"}
	if json.Unmarshal(raw, &result) != nil {
		observation.Reason = "malformed_usage_response"
		return sink.Usage(observation)
	}
	if result.Usage != nil {
		u := result.Usage
		if u.CacheWrite == nil {
			u.CacheWrite = u.CacheWriteInput
		} else if u.CacheWriteInput != nil && *u.CacheWrite != *u.CacheWriteInput {
			observation.Reason = "conflicting_cache_write_counts"
			return sink.Usage(observation)
		}
		valid := true
		for _, value := range []*int64{u.Input, u.Output, u.CacheRead, u.CacheWrite, u.Reasoning} {
			if value != nil && *value < 0 {
				valid = false
			}
		}
		if valid {
			observation.Tokens = &interaction.UsageTokens{Input: u.Input, Output: u.Output, CacheRead: u.CacheRead, CacheWrite: u.CacheWrite, Reasoning: u.Reasoning}
			observation.Completeness, observation.Reason = "partial", "native_token_inclusion_and_model_not_qualified"
		} else {
			observation.Reason = "malformed_token_count"
		}
	}
	return sink.Usage(observation)
}

// promptModelUsage consumes the pinned adapters' structured per-model alternative
// to the top-level summary. Its token semantics are qualified by the profile.
func (c *client) promptModelUsage(sessionID string, raw json.RawMessage, sink agentruntime.UsageCallbacks) (bool, error) {
	var result struct {
		Meta struct {
			Quota struct {
				Models []struct {
					Model  string `json:"model"`
					Tokens struct {
						Input           *int64 `json:"inputTokens"`
						Output          *int64 `json:"outputTokens"`
						CacheRead       *int64 `json:"cachedInputTokens"`
						CacheWrite      *int64 `json:"cachedWriteTokens"`
						CacheWriteInput *int64 `json:"cacheWriteInputTokens"`
						Reasoning       *int64 `json:"reasoningOutputTokens"`
					} `json:"token_count"`
				} `json:"model_usage"`
			} `json:"quota"`
		} `json:"_meta"`
	}
	if json.Unmarshal(raw, &result) != nil || len(result.Meta.Quota.Models) == 0 {
		return false, nil
	}
	if len(result.Meta.Quota.Models) > 100 {
		return true, sink.Usage(interaction.UsageObservation{Source: "acp.quota.model_usage", ObservationID: "invalid-model-usage", Scope: "request", Semantics: "delta", NativeSessionID: sessionID, Completeness: "unavailable", Reason: "model_usage_limit"})
	}
	for i := range result.Meta.Quota.Models {
		t := &result.Meta.Quota.Models[i].Tokens
		if t.CacheWrite == nil {
			t.CacheWrite = t.CacheWriteInput
		} else if t.CacheWriteInput != nil && *t.CacheWrite != *t.CacheWriteInput {
			return false, nil
		}
	}
	seen := make(map[string]bool)
	for _, row := range result.Meta.Quota.Models {
		if row.Model == "" || len(row.Model) > 200 || seen[row.Model] {
			return false, nil
		}
		seen[row.Model] = true
		for _, value := range []*int64{row.Tokens.Input, row.Tokens.Output, row.Tokens.CacheRead, row.Tokens.CacheWrite, row.Tokens.Reasoning} {
			if value != nil && *value < 0 {
				return false, nil
			}
		}
	}
	for _, row := range result.Meta.Quota.Models {
		observation := interaction.UsageObservation{Source: "acp.quota.model_usage", ObservationID: fmt.Sprintf("model-%x", sha256.Sum256([]byte(row.Model))), Scope: "request", Semantics: "delta", NativeSessionID: sessionID, Model: row.Model, Completeness: "partial", Reason: "native_model_usage_requires_profile_qualification", Tokens: &interaction.UsageTokens{Input: row.Tokens.Input, Output: row.Tokens.Output, CacheRead: row.Tokens.CacheRead, CacheWrite: row.Tokens.CacheWrite, Reasoning: row.Tokens.Reasoning}}
		if err := sink.Usage(observation); err != nil {
			return true, err
		}
	}
	return true, nil
}
