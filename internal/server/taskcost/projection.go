package taskcost

import (
	"math/big"
	"sort"

	runmodel "github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

func SumAmounts(values []costmodel.Amount) []costmodel.Amount {
	sums := map[string]*big.Rat{}
	meta := map[string]costmodel.Amount{}
	for _, value := range values {
		n, ok := new(big.Rat).SetString(value.Amount)
		if !ok {
			continue
		}
		key := value.Unit + "\x00" + value.Source
		if sums[key] == nil {
			sums[key] = new(big.Rat)
			meta[key] = value
		}
		sums[key].Add(sums[key], n)
	}
	keys := make([]string, 0, len(sums))
	for key := range sums {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]costmodel.Amount, 0, len(keys))
	for _, key := range keys {
		v := meta[key]
		v.Amount = DecimalString(sums[key])
		result = append(result, v)
	}
	return result
}

func projectionAmounts(values []costmodel.Valuation) []costmodel.Amount {
	result := []costmodel.Amount{}
	for _, v := range values {
		if v.Amount != "" && v.Unit != "" {
			result = append(result, costmodel.Amount{Amount: v.Amount, Unit: v.Unit, Source: v.Source})
		}
	}
	return result
}

func ProjectUsageRun(result costmodel.Run, usage []UsageProjection, status string, pending, failed, unallocated bool) costmodel.Run {
	result.Attribution, result.Coverage = "unknown", "unavailable"
	result.Totals = []costmodel.Amount{}
	result.Provisional = pending || usageRunActive(runmodel.LaunchStatus(status))
	if result.WorkflowID != "" {
		result.Attribution = "run_start"
	}

	if len(usage) > 0 {
		result.Coverage = "complete"
	}
	var tokens runmodel.UsageTokens
	for _, u := range usage {
		if u.Coverage != "complete" {
			result.Coverage = "partial"
		}
		if u.Normalized.Runtime != "" {
			if result.Runtime != "" && result.Runtime != u.Normalized.Runtime {
				result.Runtime = "multiple"
			} else {
				result.Runtime = u.Normalized.Runtime
			}
		}
		if u.Normalized.Provider != "" {
			if result.Provider != "" && result.Provider != u.Normalized.Provider {
				result.Provider = "multiple"
			} else {
				result.Provider = u.Normalized.Provider
			}
		}
		if u.Normalized.Model != "" {
			if result.Model != "" && result.Model != u.Normalized.Model {
				result.Model = "multiple"
			} else {
				result.Model = u.Normalized.Model
			}
		}
		result.Totals = append(result.Totals, projectionAmounts(u.Valuations)...)
		usable := false
		for _, v := range u.Valuations {
			if v.Amount != "" && v.Unit != "" {
				usable = true
			}
		}
		if !usable {
			result.Coverage = "partial"
		}
		if u.Normalized.Tokens != nil {
			sumUsageTokens(&tokens, u.Normalized.Tokens)
		}
	}
	if tokens.Input != nil || tokens.Output != nil || tokens.CacheRead != nil || tokens.CacheWrite != nil || tokens.Reasoning != nil {
		result.Tokens = &costmodel.Tokens{Input: tokens.Input, Output: tokens.Output, CacheRead: tokens.CacheRead, CacheWrite: tokens.CacheWrite, Reasoning: tokens.Reasoning}
	}
	if pending || failed || unallocated || (result.Attribution == "unknown" && len(usage) > 0) {
		result.Coverage = "partial"
	}
	result.Totals = SumAmounts(result.Totals)
	return result
}

func sumUsageTokens(target, addition *runmodel.UsageTokens) {
	pairs := []struct {
		target   **int64
		addition *int64
	}{{&target.Input, addition.Input}, {&target.Output, addition.Output}, {&target.CacheRead, addition.CacheRead}, {&target.CacheWrite, addition.CacheWrite}, {&target.Reasoning, addition.Reasoning}}
	for _, p := range pairs {
		if p.addition == nil {
			continue
		}
		value := *p.addition
		if *p.target != nil {
			value += **p.target
		}
		*p.target = &value
	}
}

type CoverageFacts struct {
	WithoutEvidence int64
	Incomplete      int64
	Unallocated     int64
	WithJobs        int64
}

func (facts CoverageFacts) Coverage() string {
	if facts.WithoutEvidence > 0 || facts.Incomplete > 0 || facts.Unallocated > 0 || facts.WithJobs > 0 {
		return "partial"
	}
	return "complete"
}

type SummaryFacts struct {
	ObservedRuns, Pending, Failed                     int64
	Observations, Complete, Unavailable, WithoutStage int64
}

func usageRunActive(status runmodel.LaunchStatus) bool {
	return status != runmodel.LaunchCompleted && status != runmodel.LaunchFailed
}

type StageAmount struct {
	WorkflowID   string
	StageID      string
	Value        costmodel.Amount
	TaskTotal    bool
	Unattributed bool
}

type StageVisit struct {
	WorkflowID string
	StageID    string
	Visit      costmodel.Visit
}

const SummaryVisitLimit = 1000

func BuildCostSummary(facts SummaryFacts, runCounts map[string]int64, stages []costmodel.Stage, amounts []StageAmount, visits []StageVisit) costmodel.Summary {
	result := costmodel.Summary{
		Totals: []costmodel.Amount{}, Stages: stages, Unattributed: []costmodel.Amount{},
		Coverage: "unavailable", Provisional: facts.Pending > 0,
	}
	for status, count := range runCounts {
		result.RunCount += count
		result.Provisional = result.Provisional || count > 0 && usageRunActive(runmodel.LaunchStatus(status))
	}
	if facts.Observations > facts.Unavailable {
		result.Coverage = (CoverageFacts{
			WithoutEvidence: result.RunCount - facts.ObservedRuns,
			Incomplete:      facts.Observations - facts.Complete,
			Unallocated:     facts.WithoutStage,
		}).Coverage()
	}
	if facts.Pending > 0 || facts.Failed > 0 {
		result.Coverage = "partial"
	}
	type stageKey struct{ workflowID, stageID string }
	indexes := make(map[stageKey]int, len(stages))
	for i, stage := range stages {
		indexes[stageKey{stage.WorkflowID, stage.StageID}] = i
	}
	for _, amount := range amounts {
		if amount.TaskTotal {
			result.Totals = append(result.Totals, amount.Value)
			if amount.Unattributed {
				result.Unattributed = append(result.Unattributed, amount.Value)
			}
		} else if i, ok := indexes[stageKey{amount.WorkflowID, amount.StageID}]; ok {
			result.Stages[i].Totals = append(result.Stages[i].Totals, amount.Value)
		}
	}
	result.Truncated = len(visits) > SummaryVisitLimit
	for _, row := range visits[:min(len(visits), SummaryVisitLimit)] {
		if i, ok := indexes[stageKey{row.WorkflowID, row.StageID}]; ok {
			result.Stages[i].Visits = append(result.Stages[i].Visits, row.Visit)
		}
	}
	result.Totals = SumAmounts(result.Totals)
	result.Unattributed = SumAmounts(result.Unattributed)
	for i := range result.Stages {
		result.Stages[i].Totals = SumAmounts(result.Stages[i].Totals)
	}
	return result
}
