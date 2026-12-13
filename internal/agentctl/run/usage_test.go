package run

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
)

func TestUsageJournalReplayPreservesLateOriginAndUnavailable(t *testing.T) {
	stateDir := t.TempDir()
	config := runConfig()
	c := newConversation(context.Background(), stateDir, nil)
	runtime := &fakeRuntimeSession{done: make(chan struct{})}
	c.bind(config, runtime)
	if err := c.recordUsage(interaction.UsageObservation{Source: "fixture", ObservationID: "native-1", OriginRunID: "earlier-run", OriginCommandID: "earlier-command", NativeSessionID: "native", Completeness: "partial", Amount: "0.12345678901234567890", Unit: "USD"}); err != nil {
		t.Fatal(err)
	}
	if err := c.recordUsage(interaction.UsageObservation{Source: "fixture", ObservationID: "native-2", Completeness: "unavailable"}); err != nil {
		t.Fatal(err)
	}
	if err := c.close(); err != nil {
		t.Fatal(err)
	}
	journal, history, err := loadJournal(stateDir, config, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = journal.Close() }()
	if len(history) != 2 || history[0].RunID != config.RunID || history[0].CommandID != "" || history[0].Usage.OriginRunID != "earlier-run" || history[0].Usage.Amount != "0.12345678901234567890" || history[1].Usage.Tokens != nil {
		t.Fatalf("lost or reassigned usage: %+v", history)
	}
	if history[0].Type != interaction.EventUsageObserved || history[0].Sequence != 1 || history[1].Sequence != 2 {
		t.Fatal(history)
	}
}

func TestUsageTerminalCutoffSerializesWithConcurrentReports(t *testing.T) {
	c := newConversation(context.Background(), t.TempDir(), nil)
	c.bind(runConfig(), &fakeRuntimeSession{done: make(chan struct{})})
	defer func() { _ = c.close() }()
	if err := c.recordUsage(interaction.UsageObservation{ObservationID: "initial"}); err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{})
	var work sync.WaitGroup
	for range 20 {
		work.Add(1)
		go func() {
			defer work.Done()
			<-ready
			err := c.recordUsage(interaction.UsageObservation{ObservationID: "racing"})
			if err != nil && !errors.Is(err, interaction.ErrConversation) {
				t.Error(err)
			}
		}()
	}
	close(ready)
	c.eventMu.Lock()
	err := c.commitEventUnderEventLock(interaction.Event{Type: interaction.EventRunCompleted})
	c.eventMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	work.Wait()
	if err = c.recordUsage(interaction.UsageObservation{ObservationID: "too-late"}); !errors.Is(err, interaction.ErrConversation) {
		t.Fatalf("accepted late telemetry: %v", err)
	}
	history, err := c.journal.Replay(0)
	if err != nil {
		t.Fatal(err)
	}
	if history[len(history)-1].Type != interaction.EventRunCompleted {
		t.Fatalf("terminal was not final journal boundary: %+v", history)
	}
	if !c.Snapshot().RunEnded {
		t.Fatal("late telemetry changed terminal outcome")
	}
}
