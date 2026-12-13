package model

import (
	"encoding/json"
	"time"
)

type (
	Scope struct {
		OrganizationID string
		WorkspaceID    string
		TaskID         string
	}
	Amount struct {
		Amount string `json:"amount"`
		Unit   string `json:"unit"`
		Source string `json:"source"`
	}
	Valuation struct {
		Source        string          `json:"source"`
		Amount        string          `json:"amount,omitempty"`
		Unit          string          `json:"unit,omitempty"`
		RateVersion   string          `json:"rateVersion,omitempty"`
		EffectiveDate string          `json:"effectiveDate,omitempty"`
		Reference     string          `json:"reference,omitempty"`
		Inputs        json.RawMessage `json:"inputs,omitempty"`
		Coverage      string          `json:"coverage"`
		Reason        string          `json:"reason,omitempty"`
	}
)

type Summary struct {
	Totals       []Amount `json:"totals"`
	Stages       []Stage  `json:"stages"`
	Unattributed []Amount `json:"unattributed"`
	Coverage     string   `json:"coverage"`
	Provisional  bool     `json:"provisional"`
	RunCount     int64    `json:"runCount"`
	Truncated    bool     `json:"truncated"`
}
type (
	Stage struct {
		WorkflowID string   `json:"workflowId"`
		StageID    string   `json:"stageId"`
		Name       string   `json:"name"`
		Totals     []Amount `json:"totals"`
		Visits     []Visit  `json:"visits"`
		VisitCount int64    `json:"visitCount"`
		Coverage   string   `json:"coverage"`
	}
	Visit struct {
		StageVersion int64    `json:"stageVersion"`
		Name         string   `json:"name"`
		Totals       []Amount `json:"totals"`
		RunCount     int64    `json:"runCount"`
		Coverage     string   `json:"coverage"`
	}
	Tokens struct {
		Input      *int64 `json:"input,omitempty"`
		Output     *int64 `json:"output,omitempty"`
		CacheRead  *int64 `json:"cacheRead,omitempty"`
		CacheWrite *int64 `json:"cacheWrite,omitempty"`
		Reasoning  *int64 `json:"reasoning,omitempty"`
	}
	Run struct {
		RunID         string    `json:"runId"`
		TaskSessionID string    `json:"taskSessionId"`
		WorkflowID    string    `json:"workflowId,omitempty"`
		StageID       string    `json:"stageId,omitempty"`
		StageVersion  int64     `json:"stageVersion"`
		StageName     string    `json:"stageName,omitempty"`
		Attribution   string    `json:"attribution"`
		Runtime       string    `json:"runtime,omitempty"`
		Provider      string    `json:"provider,omitempty"`
		Model         string    `json:"model,omitempty"`
		Tokens        *Tokens   `json:"tokens,omitempty"`
		Totals        []Amount  `json:"totals"`
		Coverage      string    `json:"coverage"`
		Provisional   bool      `json:"provisional"`
		CreatedAt     time.Time `json:"createdAt"`
	}
)

type (
	VisitPage struct {
		Visits     []Visit `json:"visits"`
		NextCursor string  `json:"nextCursor,omitempty"`
	}
	RunPage struct {
		Runs       []Run  `json:"runs"`
		NextCursor string `json:"nextCursor,omitempty"`
	}
	Observation struct {
		ID            int64           `json:"id"`
		RunID         string          `json:"runId,omitempty"`
		Source        string          `json:"source"`
		ObservationID string          `json:"observationId"`
		Revision      int64           `json:"revision"`
		Payload       json.RawMessage `json:"payload"`
		Valuations    []Valuation     `json:"valuations"`
		Coverage      string          `json:"coverage"`
		Reason        string          `json:"reason,omitempty"`
	}
	ObservationPage struct {
		Observations []Observation `json:"observations"`
		NextCursor   string        `json:"nextCursor,omitempty"`
	}
)
