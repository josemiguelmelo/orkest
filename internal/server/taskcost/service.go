package taskcost

import (
	"context"
	"fmt"

	problem "github.com/josemiguelmelo/orkest/internal/contracts/problem"

	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

type CostRepository interface {
	Summary(context.Context, costmodel.Scope) (costmodel.Summary, error)
	Overview(context.Context, costmodel.Scope) (costmodel.Summary, error)
	Visits(context.Context, costmodel.Scope, string, string, *int64, int) (costmodel.VisitPage, error)
	Runs(context.Context, costmodel.Scope, string, int) (costmodel.RunPage, error)
	Observations(context.Context, costmodel.Scope, string, string, int) (costmodel.ObservationPage, error)
}

// TaskCostService reads costs after the HTTP layer has authorized task access.
type TaskCostService struct{ repository CostRepository }

func NewTaskCostService(repository CostRepository) *TaskCostService {
	return &TaskCostService{repository: repository}
}

func (s *TaskCostService) Summary(ctx context.Context, scope costmodel.Scope) (costmodel.Summary, error) {
	return s.repository.Summary(ctx, scope)
}

func (s *TaskCostService) Overview(ctx context.Context, scope costmodel.Scope) (costmodel.Summary, error) {
	return s.repository.Overview(ctx, scope)
}

func (s *TaskCostService) Visits(ctx context.Context, scope costmodel.Scope, workflowID, stageID string, after *int64, limit int) (costmodel.VisitPage, error) {
	if workflowID == "" || stageID == "" || limit < 1 || limit > 100 {
		return costmodel.VisitPage{}, fmt.Errorf("invalid visit page: %w", problem.ErrInvalid)
	}
	return s.repository.Visits(ctx, scope, workflowID, stageID, after, limit)
}

func (s *TaskCostService) Runs(ctx context.Context, scope costmodel.Scope, cursor string, limit int) (costmodel.RunPage, error) {
	if limit < 1 || limit > 100 {
		return costmodel.RunPage{}, fmt.Errorf("limit must be between 1 and 100: %w", problem.ErrInvalid)
	}
	return s.repository.Runs(ctx, scope, cursor, limit)
}

func (s *TaskCostService) Observations(ctx context.Context, scope costmodel.Scope, runID, cursor string, limit int) (costmodel.ObservationPage, error) {
	if limit < 1 || limit > 100 {
		return costmodel.ObservationPage{}, fmt.Errorf("limit must be between 1 and 100: %w", problem.ErrInvalid)
	}
	return s.repository.Observations(ctx, scope, runID, cursor, limit)
}
