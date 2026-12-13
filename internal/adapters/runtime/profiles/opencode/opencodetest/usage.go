package opencodetest

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// These synthetic versioned wire samples test adapter behavior, not native
// runtime support, actual billing tiers, or credentialed qualification.
//
//go:embed testdata/usage/*.json
var usageFixtures embed.FS

func fixtureUsageResult(scenario string) any {
	if scenario == "usage:unavailable" {
		return map[string]any{"stopReason": "end_turn"}
	}
	if scenario == "usage:malformed" {
		return json.RawMessage(`{"stopReason":"end_turn","usage":{"inputTokens":-1}}`)
	}
	file := "opencode-2.1.4"
	for _, candidate := range []struct{ env, file string }{
		{"ORKEST_CLAUDE_ACP_FIXTURE", "claude-code-0.99.0"},
		{"ORKEST_CODEX_ACP_FIXTURE", "codex-2.3.0"},
		{"ORKEST_COPILOT_ACP_FIXTURE", "github-copilot-1.0.105"},
		{"ORKEST_KIRO_ACP_FIXTURE", "kiro-2.37.0"},
	} {
		if os.Getenv(candidate.env) == "1" {
			file = candidate.file
		}
	}
	data, err := usageFixtures.ReadFile("testdata/usage/" + file + ".json")
	if err != nil {
		os.Exit(25)
	}
	var result map[string]any
	if json.Unmarshal(data, &result) != nil {
		os.Exit(25)
	}
	if scenario == "cancelled" {
		result["stopReason"] = "cancelled"
	}
	return result
}

func fixtureUsageUpdate(increment bool) {
	path := filepath.Join(fixtureDataDir(os.Getenv("ORKEST_CLAUDE_ACP_FIXTURE") == "1"), "usage-counter")
	data, _ := os.ReadFile(path)
	counter, _ := strconv.Atoi(string(data))
	if increment {
		counter++
		if os.WriteFile(path, []byte(strconv.Itoa(counter)), 0o600) != nil {
			os.Exit(25)
		}
	}
	// Repeat exactly the same observation to exercise semantic deduplication.
	for range 2 {
		fixtureSend(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{
			"sessionId": "fixture-session", "update": map[string]any{
				"sessionUpdate": "usage_update", "used": counter, "size": 1000,
				"cost": map[string]any{"amount": json.Number(fmt.Sprintf("%d.%02d", counter/100, counter%100)), "currency": "USD"},
			},
		}})
	}
}
