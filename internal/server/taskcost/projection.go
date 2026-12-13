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

func ProjectUsageRun(result costmodel.Run, usage []UsageProjection, status string, pending, failed bool) costmodel.Run {
	result.Attribution, result.Coverage = "unknown", "unavailable"
	result.Totals = []costmodel.Amount{}
	result.Provisional = pending || (status != "completed" && status != "failed")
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
	if pending || failed || (result.Attribution == "unknown" && len(usage) > 0) {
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

func EvidenceCoverage(complete bool) string {
	if complete {
		return "complete"
	}
	return "partial"
}

func NewUsageSummary(runs, active, unavailable, partial, usable, pending, failed int64) costmodel.Summary {
	result := costmodel.Summary{Totals: []costmodel.Amount{}, Stages: []costmodel.Stage{}, Unattributed: []costmodel.Amount{}, Coverage: "unavailable", RunCount: runs, Provisional: active > 0 || pending > 0}
	if usable > 0 {
		result.Coverage = "complete"
	}
	if pending > 0 || failed > 0 || (usable > 0 && (unavailable > 0 || partial > 0)) {
		result.Coverage = "partial"
	}
	return result
}
