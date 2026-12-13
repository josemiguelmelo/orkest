package runtimehost

import (
	"errors"
	"testing"

	configmodel "github.com/josemiguelmelo/orkest/internal/agentctl/config/model"
	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

func TestUsageWithoutObserverRetainsReplayAndAmbiguousOrigin(t *testing.T) {
	var observations []interaction.UsageObservation
	callbacks := &sessionCallbacks{usageConfig: configmodel.RuntimeConfig{RunID: "current", Runtime: "opencode"}, usageRestoring: true, usageSink: func(u interaction.UsageObservation) error { observations = append(observations, u); return nil }}
	callbacks.beginReplay("native", false)
	if err := callbacks.Usage(interaction.UsageObservation{Scope: "session", NativeSessionID: "native"}); err != nil {
		t.Fatal(err)
	}
	callbacks.finishReplay()
	if err := callbacks.Usage(interaction.UsageObservation{Scope: "session", NativeSessionID: "native"}); err != nil {
		t.Fatal(err)
	}
	callbacks.usageCommandID = "followup"
	if err := callbacks.Usage(interaction.UsageObservation{Scope: "request", ObservationID: "response", NativeSessionID: "native"}); err != nil {
		t.Fatal(err)
	}
	if !observations[0].Replay || observations[1].Replay || observations[0].OriginRunID != "" || observations[1].OriginRunID != "" || observations[2].OriginRunID != "current" || observations[2].OriginCommandID != "followup" || observations[2].ObservationID == "" {
		t.Fatal(observations)
	}
	callbacks.usageSink = func(interaction.UsageObservation) error { return errors.New("disk") }
	if callbacks.Usage(interaction.UsageObservation{}) == nil {
		t.Fatal("ignored persistence failure")
	}
}

func TestRequestUsageIdentityIncludesRunAndDurableAttempt(t *testing.T) {
	var observations []interaction.UsageObservation
	callbacks := &sessionCallbacks{usageConfig: configmodel.RuntimeConfig{RunID: "first"}, usageCommandID: "same-command", usageSink: func(u interaction.UsageObservation) error { observations = append(observations, u); return nil }}
	observation := interaction.UsageObservation{Scope: "request", ObservationID: "native-response"}
	if err := callbacks.Usage(observation); err != nil {
		t.Fatal(err)
	}
	if err := callbacks.Usage(observation); err != nil {
		t.Fatal(err)
	}
	callbacks.usageConfig.RunID = "second"
	if err := callbacks.Usage(observation); err != nil {
		t.Fatal(err)
	}
	callbacks.usageAttempt = "continued-delivery-sequence"
	if err := callbacks.Usage(observation); err != nil {
		t.Fatal(err)
	}
	if observations[0].ObservationID != observations[1].ObservationID || observations[0].ObservationID == observations[2].ObservationID || observations[2].ObservationID == observations[3].ObservationID {
		t.Fatal("unstable or colliding scoped identity", observations)
	}
}
