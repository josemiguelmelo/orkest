package interaction

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	MaxPromptBytes = 256 * 1024
	MaxCommands    = 4096
)

var (
	ErrCommandLimit            = errors.New("conversation command limit reached")
	ErrCancellation            = errors.New("provider cancellation delivery failed")
	ErrConversation            = errors.New("conversation unavailable")
	ErrConversationBusy        = fmt.Errorf("%w: prompt already running", ErrConversation)
	ErrConversationInterrupted = fmt.Errorf("%w: reconciliation required", ErrConversation)
	ErrCommand                 = errors.New("invalid or conflicting command identity")
	ErrQuestion                = errors.New("question identity or answer does not match a pending request")
	ErrPermission              = errors.New("permission identity or option does not match a pending request")
)

// CommandStatus describes durable acceptance separately from runtime delivery.
type CommandStatus struct {
	CommandID string       `json:"commandId"`
	Status    CommandState `json:"status"`
}

type Command struct {
	// UsageAttempt is derived from the durable delivery event. It distinguishes
	// a reconciled continuation from the earlier interrupted native invocation.
	UsageAttempt string

	ID   string
	Text string
}

// CommandState records the durable lifecycle of an accepted command.
type CommandState string

const (
	CommandQueued      CommandState = "queued"
	CommandRunning     CommandState = "running"
	CommandCompleted   CommandState = "completed"
	CommandFailed      CommandState = "failed"
	CommandInterrupted CommandState = "interrupted"
	CommandDiscarded   CommandState = "discarded"
)

// EncodeCommandPrompt preserves the durable marker already stored in runtime
// session history while keeping command identity owned by agentctl.
func EncodeCommandPrompt(commandID, text string) string {
	identity, _ := json.Marshal(commandID)
	return "[Orkest command " + string(identity) + "]\n\n" + text
}
