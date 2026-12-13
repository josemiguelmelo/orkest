package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sharedacp "github.com/josemiguelmelo/orkest/internal/adapters/runtime/acp"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/claudecode"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/codex"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/githubcopilot"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/kiro"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/profiles/opencode"
	"github.com/josemiguelmelo/orkest/internal/adapters/runtime/runtimehost"
	codexhost "github.com/josemiguelmelo/orkest/internal/adapters/runtime/runtimehost/codex"
	configmodel "github.com/josemiguelmelo/orkest/internal/agentctl/config/model"
	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
	"github.com/josemiguelmelo/orkest/internal/agentctl/run"
	agentruntime "github.com/josemiguelmelo/orkest/internal/agentctl/runtime"
	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
)

// TestRuntimeUsageContinuation uses only explicitly selected pinned runtimes and
// models. It sends real prompts; absent credentials never substitute fixtures.
func TestRuntimeUsageContinuation(t *testing.T) {
	runtimeName := os.Getenv("ORKEST_USAGE_TEST_RUNTIME")
	if runtimeName == "" {
		t.Skip("set ORKEST_USAGE_TEST_RUNTIME, ORKEST_USAGE_TEST_BINARY and explicit model/provider for live usage qualification")
	}
	binary, provider, model := os.Getenv("ORKEST_USAGE_TEST_BINARY"), os.Getenv("ORKEST_TEST_MODEL_PROVIDER"), os.Getenv("ORKEST_TEST_MODEL_ID")
	if binary == "" || provider == "" || model == "" {
		t.Fatal("live usage qualification requires explicit binary, provider and model")
	}
	var profile agentruntime.RuntimeProfile
	var preparation runtimehost.RuntimePreparationStrategy = runtimehost.NoopRuntimePreparationStrategy{}
	switch runtimeName {
	case "opencode":
		profile = opencode.Profile{Binary: binary}
	case "claude-code":
		profile = claudecode.Profile{Binary: binary}
	case "codex":
		profile = codex.Profile{Binary: binary}
		preparation = codexhost.Preparation{}
	case "github-copilot":
		profile = githubcopilot.Profile{Binary: binary}
	case "kiro":
		profile = kiro.Profile{Binary: binary}
	default:
		t.Fatal("unknown usage runtime")
	}
	environment := []string{"PATH=" + os.Getenv("PATH")}
	for _, name := range strings.Split(os.Getenv("ORKEST_TEST_PROVIDER_ENV"), ",") {
		if name == "" {
			continue
		}
		value, ok := os.LookupEnv(name)
		if !ok || value == "" {
			t.Fatalf("required provider environment variable %s is missing", name)
		}
		environment = append(environment, name+"="+value)
	}
	work, state := t.TempDir(), t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	host := runtimehost.NewWithPreparation(profile, sharedacp.Factory{}, runtimehost.Environment{WorkDir: work, StateDir: state, GrantedEnv: environment}, preparation)
	config := configmodel.RunConfig{RuntimeConfig: configmodel.RuntimeConfig{
		OrganizationID: "usage-test-org", WorkspaceID: "usage-test-workspace", TaskID: "usage-test-task", TaskSessionID: "usage-test-session", RunID: "usage-run-first", Runtime: coreruntime.Runtime(runtimeName),
		Agent: configmodel.AgentDefinition{Name: "Usage qualification", Instructions: "Follow the user. For these memory tests, do not use tools or ask questions."},
		Model: configmodel.ModelSelection{Provider: provider, ID: model},
	}}
	first := run.NewRunController(ctx, host, state, nil)
	defer func() { _ = first.Close() }()
	if err := first.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := first.Launch(); err != nil {
		t.Fatal(err)
	}
	marker := fmt.Sprintf("usage-marker-%d", time.Now().UnixNano())
	firstEvents := usagePrompt(t, ctx, first, "usage-first", "Remember this marker for our next message: "+marker+". Reply only acknowledged.")
	assertUsageEvidence(t, firstEvents, config.RunID, "usage-first")
	identity := first.Status().SessionID
	path := filepath.Join(work, "usage-untracked.txt")
	if err := os.WriteFile(path, []byte("preserved"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	config.RunID = "usage-run-followup"
	restored := run.NewRunController(ctx, host, state, nil)
	defer func() { _ = restored.Close() }()
	if err := restored.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := restored.RestoreSession(); err != nil {
		t.Fatal(err)
	}
	if restored.Status().SessionID != identity {
		t.Fatal("restore replaced the native session")
	}
	followup := usagePrompt(t, ctx, restored, "usage-followup", "Reply only with the marker I asked you to remember.")
	assertUsageEvidence(t, followup, config.RunID, "usage-followup")
	var reply strings.Builder
	for _, event := range followup {
		if event.Update != nil {
			reply.WriteString(event.Update.Text)
		}
	}
	if !strings.Contains(reply.String(), marker) {
		t.Fatal("restored session did not remember the marker in its successful follow-up")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "preserved" {
		t.Fatal("working state was not preserved")
	}
	// Subscribe replays the durable journal, as after platform downtime. Identity
	// and exact evidence must survive without another model request.
	replayed, _, stop, err := restored.Subscribe(0)
	if err != nil {
		t.Fatal(err)
	}
	stop()
	assertUsageEvidence(t, replayed, config.RunID, "usage-followup")
	t.Logf("live pinned %s %s: first prompt, durable usage evidence, restore, successful follow-up and journal replay passed; billing completeness remains source-dependent", runtimeName, profile.Descriptor().Version)
}

func usagePrompt(t *testing.T, ctx context.Context, controller *run.RunController, command, text string) []interaction.Event {
	t.Helper()
	history, events, stop, err := controller.Subscribe(0)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err = controller.Prompt(command, text); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("activity closed before prompt completion")
			}
			history = append(history, event)
			if event.CommandID == command {
				switch event.Type {
				case interaction.EventPromptCompleted:
					return history
				case interaction.EventPromptFailed, interaction.EventPromptInterrupted:
					t.Fatalf("live prompt did not complete: %s (%s)", event.Type, event.Error)
				}
			}
		case <-ctx.Done():
			t.Fatal("live prompt timed out")
		}
	}
}

func assertUsageEvidence(t *testing.T, events []interaction.Event, runID, command string) {
	t.Helper()
	found, tokens := false, false
	for _, event := range events {
		if event.Type != interaction.EventUsageObserved || event.Usage == nil || event.Usage.OriginCommandID != command {
			continue
		}
		found = true
		u := event.Usage
		if event.RunID != runID || u.OriginRunID != runID || u.ObservationID == "" || u.NativeSessionID == "" || u.Completeness == "" {
			t.Fatal("usage evidence lost durable identity, origin or coverage")
		}
		tokens = tokens || u.Tokens != nil
		t.Logf("usage source=%s coverage=%s tokens=%t reported-amount=%t reason=%s", u.Source, u.Completeness, u.Tokens != nil, u.Amount != "", u.Reason)
	}
	if !found {
		t.Fatal("completed prompt has no explicit usage/unavailable observation")
	}
	if os.Getenv("ORKEST_USAGE_TEST_REQUIRE_TOKENS") == "true" && !tokens {
		t.Fatal("runtime did not supply the required structured token evidence")
	}
}
