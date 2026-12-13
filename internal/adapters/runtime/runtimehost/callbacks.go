package runtimehost

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	configmodel "github.com/josemiguelmelo/orkest/internal/agentctl/config/model"

	"github.com/josemiguelmelo/orkest/internal/agentctl/interaction"
	agentruntime "github.com/josemiguelmelo/orkest/internal/agentctl/runtime"
)

type sessionCallbacks struct {
	usageQualifier agentruntime.UsageProfile
	usageSink      func(interaction.UsageObservation) error
	usageConfig    configmodel.RuntimeConfig
	usageVersion   string
	usageRestoring bool
	usageReplay    bool
	usageCommandID string
	usageAttempt   string

	mu             sync.Mutex
	secrets        []string
	observer       *agentruntime.PromptObserver
	cancelObserver context.CancelFunc
	promptContext  context.Context
	replay         *historyCollector
	observerFailed bool
}

func (c *sessionCallbacks) SecretValues() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.secrets...)
}

func (c *sessionCallbacks) AddSecretValues(values ...string) {
	c.mu.Lock()
	c.secrets = append(c.secrets, values...)
	c.mu.Unlock()
}

func (c *sessionCallbacks) Update(update interaction.Update) error {
	c.mu.Lock()
	observer := c.observer
	cancel := c.cancelObserver
	secrets := append([]string(nil), c.secrets...)
	c.mu.Unlock()
	if observer == nil || observer.Update == nil {
		return nil
	}
	for _, secret := range secrets {
		if secret != "" {
			update.Text = strings.ReplaceAll(update.Text, secret, "[redacted]")
		}
	}
	if update.Kind == "tool_call" || update.Kind == "tool_call_update" {
		update = interaction.BoundToolUpdate(interaction.RedactToolUpdate(update, secrets))
	}
	err := observer.Update(update)
	if err != nil && cancel != nil {
		c.mu.Lock()
		c.observerFailed = true
		c.mu.Unlock()
		cancel()
	}
	return err
}

func (c *sessionCallbacks) Permission(ctx context.Context, p interaction.Permission) (string, error) {
	c.mu.Lock()
	observer := c.observer
	cancel := c.cancelObserver
	promptContext := c.promptContext
	c.mu.Unlock()
	if observer == nil || observer.Permission == nil {
		return "", errors.New("no active approval handler")
	}
	permissionCtx, stop := context.WithCancel(ctx)
	detach := context.AfterFunc(promptContext, stop)
	defer func() { detach(); stop() }()
	selected, err := observer.Permission(permissionCtx, p)
	if err != nil && cancel != nil {
		c.mu.Lock()
		c.observerFailed = true
		c.mu.Unlock()
		cancel()
	}
	return selected, err
}

func (c *sessionCallbacks) Observation(observation agentruntime.HistoryObservation) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.replay != nil {
		c.replay.Add(observation)
	}
}

func (c *sessionCallbacks) Question(ctx context.Context, question interaction.Question) (interaction.QuestionAnswer, error) {
	c.mu.Lock()
	observer, promptContext := c.observer, c.promptContext
	secrets := append([]string(nil), c.secrets...)
	c.mu.Unlock()
	if observer == nil || observer.Question == nil || promptContext == nil {
		return interaction.QuestionAnswer{}, errors.New("no active question handler")
	}
	var schema any
	if json.Unmarshal(question.Schema, &schema) != nil {
		return interaction.QuestionAnswer{}, errors.New("invalid input form")
	}
	if questionContainsSecret(question.Message, secrets) || questionContainsSecret(schema, secrets) {
		return interaction.QuestionAnswer{}, errors.New("question contains protected runtime values")
	}
	questionCtx, stop := context.WithCancel(ctx)
	detach := context.AfterFunc(promptContext, stop)
	defer func() { detach(); stop() }()
	return observer.Question(questionCtx, question)
}

func questionContainsSecret(value any, secrets []string) bool {
	switch value := value.(type) {
	case string:
		for _, secret := range secrets {
			if secret != "" && strings.Contains(value, secret) {
				return true
			}
		}
	case map[string]any:
		for key, nested := range value {
			if questionContainsSecret(key, secrets) || questionContainsSecret(nested, secrets) {
				return true
			}
		}
	case []any:
		for _, nested := range value {
			if questionContainsSecret(nested, secrets) {
				return true
			}
		}
	}
	return false
}

func (c *sessionCallbacks) beginReplay(sessionID string, coverageVerified bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.replay = newHistoryCollector(sessionID, coverageVerified)
	c.usageReplay = true
}

// finishReplay seals the evidence after LoadSession has delivered its replay.
// Later live observations cannot alter the restored checkpoint.
func (c *sessionCallbacks) finishReplay() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.usageReplay = false
	if c.replay != nil {
		c.replay.Add(agentruntime.HistoryObservation{Kind: agentruntime.HistoryReplayDone})
	}
}

func (c *sessionCallbacks) recoveryDecision(command interaction.Command) agentruntime.RecoveryDecision {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.replay.Decide(command)
}

func (c *sessionCallbacks) attachObserver(ctx context.Context, cancel context.CancelFunc, observer agentruntime.PromptObserver) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observer = &observer
	c.cancelObserver = cancel
	c.promptContext = ctx
	c.observerFailed = false
}

func (c *sessionCallbacks) detachObserver() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observer = nil
	c.cancelObserver = nil
	c.promptContext = nil
}

func (c *sessionCallbacks) hasObserverFailure() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.observerFailed
}

// Usage deliberately bypasses prompt observers: restoration and delayed native
// reports must survive even when no prompt is currently attached.
func (c *sessionCallbacks) Usage(observation interaction.UsageObservation) error {
	c.mu.Lock()
	sink, config, version := c.usageSink, c.usageConfig, c.usageVersion
	replay, restored, commandID := c.usageReplay, c.usageRestoring, c.usageCommandID
	qualifier := c.usageQualifier
	attempt := c.usageAttempt
	c.mu.Unlock()
	if sink == nil {
		return nil
	}
	observation.Runtime = string(config.Runtime)
	observation.RuntimeVersion = version
	if observation.Model != "" {
		observation.Provider = config.Model.Provider
	}
	if qualifier != nil {
		qualifier.QualifyUsage(&observation)
	}
	observation.Replay = replay
	if observation.ObservedAt.IsZero() {
		observation.ObservedAt = time.Now().UTC()
	}
	// A response is correlated by the serial native prompt call. Session-wide
	// reports have no precise run origin after restoration and remain unattributed.
	if observation.Scope == "request" && commandID != "" && !replay {
		observation.OriginRunID = config.RunID
		observation.OriginCommandID = commandID
		identity, _ := json.Marshal([]string{config.RunID, commandID, attempt, observation.ObservationID})
		observation.ObservationID = fmt.Sprintf("%x", sha256.Sum256(identity))
	} else if observation.Scope == "session" && !restored && !replay {
		observation.OriginRunID = config.RunID
		observation.BaselineKnown = true
	}
	return sink(observation)
}
