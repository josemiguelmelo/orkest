package runtime_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	sharedacp "github.com/josemiguelmelo/orkest/internal/adapters/runtime/acp"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/claudecode"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/codex"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/githubcopilot"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/kiro"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/opencode"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/runtimehost"
	configmodel "github.com/josemiguelmelo/orkest/internal/agentctl/config/model"
	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
	agentruntime "github.com/josemiguelmelo/orkest/internal/agentctl/runtime"
)

// Every profile runs through the real host, ACP subprocess, collector and restore
// path. Synthetic versioned samples establish decoding behavior only.
func TestRuntimeUsageFixtures(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		profile  agentruntime.RuntimeProfile
		flag     string
		provider string
		input    int64
	}{
		{opencode.Profile{Binary: binary}, "ORKEST_ACP_FIXTURE", "openai", 100},
		{claudecode.Profile{Binary: binary}, "ORKEST_CLAUDE_ACP_FIXTURE", "anthropic", 100},
		{codex.Profile{Binary: binary}, "ORKEST_CODEX_ACP_FIXTURE", "openai", 140},
		{githubcopilot.Profile{Binary: binary}, "ORKEST_COPILOT_ACP_FIXTURE", "github-copilot", 100},
		{kiro.Profile{Binary: binary}, "ORKEST_KIRO_ACP_FIXTURE", "kiro", 100},
	} {
		t.Run(string(tc.profile.Descriptor().Runtime), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			environment := runtimehost.Environment{WorkDir: t.TempDir(), StateDir: t.TempDir(), GrantedEnv: []string{
				tc.flag + "=1", "ORKEST_FIXTURE_VERSION=" + tc.profile.Descriptor().Version, "ORKEST_USAGE_FIXTURE=1",
			}}
			host := runtimehost.New(tc.profile, sharedacp.Factory{}, environment)
			config := configmodel.RuntimeConfig{
				OrganizationID: "org", WorkspaceID: "workspace", TaskID: "task", TaskSessionID: "session", RunID: "first", Runtime: tc.profile.Descriptor().Runtime,
				Model: configmodel.ModelSelection{Provider: tc.provider, ID: "fixture-model"}, Agent: configmodel.AgentDefinition{Name: "Work", Instructions: "Fixture"},
			}
			var mu sync.Mutex
			var observations []interaction.UsageObservation
			sink := func(o interaction.UsageObservation) error {
				mu.Lock()
				defer mu.Unlock()
				observations = append(observations, o)
				return nil
			}
			check := func(command string, wantTokens bool) {
				t.Helper()
				mu.Lock()
				defer mu.Unlock()
				for _, o := range observations {
					if o.OriginCommandID != command {
						continue
					}
					if o.OriginRunID != config.RunID || o.RuntimeVersion != tc.profile.Descriptor().Version || o.NativeSessionID == "" {
						t.Fatalf("lost origin/pin: %+v", o)
					}
					if wantTokens {
						if o.Tokens == nil || o.Tokens.Input == nil || *o.Tokens.Input != tc.input || o.Completeness != "partial" {
							t.Fatalf("lost per-prompt usage or invented complete coverage: %+v", o)
						}
					} else if o.Tokens != nil || o.Completeness != "unavailable" {
						t.Fatalf("malformed/missing usage became billable: %+v", o)
					}
					return
				}
				t.Fatalf("missing observation for %s", command)
			}
			session, err := host.StartWithUsage(ctx, config, false, sink)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = session.Close() }()
			toolSeen := false
			observer := agentruntime.PromptObserver{Update: func(u interaction.Update) error { toolSeen = toolSeen || u.Kind == "tool_call"; return nil }}
			for _, scenario := range []string{"normal", "tool-loop", "malformed", "unavailable", "fail"} {
				_, err = session.Prompt(ctx, interaction.Command{ID: scenario, Text: "usage:" + scenario}, observer)
				if (err != nil) != (scenario == "fail") {
					t.Fatalf("unexpected %s outcome: %v", scenario, err)
				}
				check(scenario, scenario == "normal" || scenario == "tool-loop")
			}
			if !toolSeen {
				t.Fatal("tool loop fixture did not deliver a tool event")
			}
			ready, finished := make(chan struct{}, 1), make(chan error, 1)
			go func() {
				reason, promptErr := session.Prompt(ctx, interaction.Command{ID: "cancelled", Text: "usage:wait"}, agentruntime.PromptObserver{Update: func(interaction.Update) error { ready <- struct{}{}; return nil }})
				if promptErr == nil && reason != "cancelled" {
					promptErr = context.Canceled
				}
				finished <- promptErr
			}()
			select {
			case <-ready:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if err = session.Cancel(ctx); err != nil {
				t.Fatal(err)
			}
			select {
			case err = <-finished:
				if err != nil {
					t.Fatal(err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			check("cancelled", true)
			identity := session.SessionID()
			if err = session.Close(); err != nil {
				t.Fatal(err)
			}
			config.RunID = "followup"
			session, err = host.StartWithUsage(ctx, config, true, sink)
			if err != nil {
				t.Fatal(err)
			}
			if session.SessionID() != identity {
				t.Fatal("restoration replaced the native session")
			}
			if _, err = session.Prompt(ctx, interaction.Command{ID: "followup", Text: "usage:normal"}, agentruntime.PromptObserver{}); err != nil {
				t.Fatal(err)
			}
			check("followup", true)
			mu.Lock()
			defer mu.Unlock()
			var replayed bool
			for i, o := range observations {
				if o.Scope != "session" {
					continue
				}
				if o.Tokens != nil || o.Amount == "" || o.SourceSequence != nil {
					t.Fatalf("context/cost report acquired billable tokens or native ordering: %+v", o)
				}
				if o.Replay {
					replayed = true
					if o.OriginRunID != "" || o.BaselineKnown {
						t.Fatalf("restored cumulative history assigned to new run: %+v", o)
					}
				}
				if i+1 < len(observations) && observations[i+1].Scope == "session" && observations[i+1].Amount == o.Amount && observations[i+1].ObservationID != o.ObservationID {
					t.Fatal("repeated cumulative observation changed identity")
				}
			}
			if !replayed {
				t.Fatal("restore did not preserve cumulative baseline evidence")
			}
		})
	}
}
