package acp

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

type usageRecorder struct {
	recordedCallbacks
	usage []interaction.UsageObservation
}

func (r *usageRecorder) Usage(value interaction.UsageObservation) error {
	r.usage = append(r.usage, value)
	return r.err
}

func TestUsageMoneyPreservesNativeDecimalAndContextIsSeparate(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	raw := json.RawMessage(`{"sessionId":"s","update":{"sessionUpdate":"usage_update","used":123,"size":1000,"cost":{"amount":0.123456789012345678901234567890,"currency":"USD"}}}`)
	if _, err := c.handleRequest(context.Background(), "session/update", raw); err != nil {
		t.Fatal(err)
	}
	if len(recorder.usage) != 1 {
		t.Fatal(recorder.usage)
	}
	got := recorder.usage[0]
	if got.Amount != "0.123456789012345678901234567890" || got.Unit != "USD" || got.Tokens != nil || got.ContextUsed == nil || *got.ContextUsed != 123 {
		t.Fatalf("lost native evidence: %+v", got)
	}
	if got.OriginRunID != "" || got.SourceSequence != nil || got.Completeness != "partial" {
		t.Fatalf("invented correlation/coverage: %+v", got)
	}
	if _, err := c.handleRequest(context.Background(), "session/update", raw); err != nil {
		t.Fatal(err)
	}
	if recorder.usage[1].ObservationID != got.ObservationID {
		t.Fatal("replay identity changed")
	}
}

func TestUsageUnavailableMalformedAndPersistenceFailure(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	for _, raw := range []string{`{}`, `{"usage":{"inputTokens":-1}}`, `{"usage":{"inputTokens":0,"outputTokens":0}}`} {
		if err := c.promptUsage("s", json.RawMessage(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if recorder.usage[0].Tokens != nil || recorder.usage[0].Completeness != "unavailable" || recorder.usage[1].Tokens != nil {
		t.Fatal(recorder.usage)
	}
	if recorder.usage[2].Tokens.Input == nil || *recorder.usage[2].Tokens.Input != 0 || recorder.usage[2].Completeness != "partial" {
		t.Fatal("real zero was lost or completeness fabricated")
	}
	recorder.err = errors.New("disk unavailable")
	if err := c.promptUsage("s", json.RawMessage(`{}`)); !errors.Is(err, recorder.err) {
		t.Fatal(err)
	}
	raw := json.RawMessage(`{"sessionId":"s","update":{"sessionUpdate":"usage_update","cost":{"amount":2.00,"currency":"USD"}}}`)
	if _, err := c.handleRequest(context.Background(), "session/update", raw); err != nil {
		t.Fatalf("usage persistence changed the ACP update outcome: %v", err)
	}
}

func TestUsageRejectsOtherSessionAndMalformedMoney(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	for _, raw := range []string{`{"sessionId":"other","update":{"sessionUpdate":"usage_update","used":1,"size":1}}`, `{"sessionId":"s","update":{"sessionUpdate":"usage_update","cost":{"amount":-1,"currency":"USD"}}}`} {
		if _, err := c.handleRequest(context.Background(), "session/update", json.RawMessage(raw)); err != nil {
			t.Fatal(err)
		}
	}
	if len(recorder.usage) != 1 || recorder.usage[0].Amount != "" || recorder.usage[0].Reason != "malformed_reported_amount" {
		t.Fatal(recorder.usage)
	}
}

func TestPromptModelUsageReplacesInclusiveParentSummary(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	raw := json.RawMessage(`{"usage":{"inputTokens":100,"outputTokens":20},"_meta":{"quota":{"model_usage":[{"model":"claude-sonnet-4-5","token_count":{"inputTokens":130,"outputTokens":40,"cachedInputTokens":50,"cachedWriteTokens":10,"reasoningOutputTokens":0}}]}}}`)
	if err := c.promptUsage("s", raw); err != nil {
		t.Fatal(err)
	}
	if len(recorder.usage) != 1 || recorder.usage[0].Source != "acp.quota.model_usage" || recorder.usage[0].Model != "claude-sonnet-4-5" || *recorder.usage[0].Tokens.Input != 130 {
		t.Fatalf("parent summary double counted or native rows lost: %+v", recorder.usage)
	}
}

func TestMalformedOptionalUsageDoesNotDisappear(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	raw := json.RawMessage(`{"sessionId":"s","update":{"sessionUpdate":"usage_update","cost":{"amount":"invalid","currency":"USD"}}}`)
	if _, err := c.handleRequest(context.Background(), "session/update", raw); err != nil {
		t.Fatal(err)
	}
	if len(recorder.usage) != 1 || recorder.usage[0].Amount != "" || recorder.usage[0].Reason != "malformed_native_usage" {
		t.Fatal(recorder.usage)
	}
}

func TestCodexQuotaCacheWriteSpelling(t *testing.T) {
	recorder := &usageRecorder{}
	c := &client{sessionID: "s", callbacks: recorder}
	raw := json.RawMessage(`{"_meta":{"quota":{"model_usage":[{"model":"gpt-4.1","token_count":{"inputTokens":100,"outputTokens":20,"cachedInputTokens":40,"cacheWriteInputTokens":0,"reasoningOutputTokens":0}}]}}}`)
	if err := c.promptUsage("s", raw); err != nil {
		t.Fatal(err)
	}
	if len(recorder.usage) != 1 || recorder.usage[0].Tokens.CacheWrite == nil || *recorder.usage[0].Tokens.CacheWrite != 0 {
		t.Fatal("lost Codex cache-write field", recorder.usage)
	}
}

func TestPromptUsageCacheWriteAliases(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		valid     bool
	}{
		{"native alias", `{"usage":{"inputTokens":10,"cacheWriteInputTokens":4}}`, true},
		{"matching aliases", `{"usage":{"inputTokens":10,"cachedWriteTokens":4,"cacheWriteInputTokens":4}}`, true},
		{"conflicting aliases", `{"usage":{"inputTokens":10,"cachedWriteTokens":4,"cacheWriteInputTokens":5}}`, false},
		{"negative alias", `{"usage":{"inputTokens":10,"cacheWriteInputTokens":-1}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &usageRecorder{}
			c := &client{sessionID: "s", callbacks: recorder}
			if err := c.promptUsage("s", json.RawMessage(tc.raw)); err != nil {
				t.Fatal(err)
			}
			got := recorder.usage[0]
			if tc.valid {
				if got.Tokens == nil || got.Tokens.CacheWrite == nil || *got.Tokens.CacheWrite != 4 {
					t.Fatalf("lost cache-write evidence: %+v", got)
				}
			} else if got.Tokens != nil || got.Completeness != "unavailable" {
				t.Fatalf("accepted invalid cache-write evidence: %+v", got)
			}
		})
	}
}

func TestPromptPreservesNativeSuccessWhenUsageFails(t *testing.T) {
	local, fixture := net.Pipe()
	defer func() { _ = local.Close() }()
	defer func() { _ = fixture.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	fixtureErr := make(chan error, 1)
	go func() {
		var request struct {
			ID json.RawMessage `json:"id"`
		}
		if err := json.NewDecoder(fixture).Decode(&request); err != nil {
			fixtureErr <- err
			return
		}
		fixtureErr <- json.NewEncoder(fixture).Encode(map[string]any{
			"jsonrpc": "2.0", "id": request.ID, "result": map[string]string{"stopReason": "end_turn"},
		})
	}()
	recorder := &usageRecorder{}
	recorder.err = errors.New("usage sink unavailable")
	connection, err := (Factory{}).Connect(ctx, local, local, recorder)
	if err != nil {
		t.Fatal(err)
	}
	reason, err := connection.Prompt(ctx, "session", "work")
	if err != nil || reason != "end_turn" || len(recorder.usage) != 1 {
		t.Fatalf("native outcome changed: reason=%q err=%v usage=%d", reason, err, len(recorder.usage))
	}
	if err = <-fixtureErr; err != nil {
		t.Fatal(err)
	}
}
