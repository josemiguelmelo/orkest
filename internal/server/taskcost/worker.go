package taskcost

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var ErrInvalidUsage = errors.New("invalid runtime usage")

const ProjectionTimeout = 12 * time.Second

type ProjectionRetry struct {
	Delay   time.Duration
	Failure string
}

func PlanProjectionRetry(attempts int32, err error) ProjectionRetry {
	switch {
	case errors.Is(err, ErrInvalidUsage):
		return ProjectionRetry{Failure: "invalid_usage"}
	case attempts >= 7 && errors.Is(err, context.DeadlineExceeded):
		return ProjectionRetry{Failure: "projection_timeout"}
	case attempts >= 7:
		return ProjectionRetry{Failure: "projection_retry_exhausted"}
	default:
		return ProjectionRetry{Delay: time.Second << max(attempts, 0)}
	}
}

type ProjectionRepository interface {
	ProjectNextUsage(context.Context) (bool, error)
}

func RunProjectionWorker(ctx context.Context, repository ProjectionRepository, logger *slog.Logger) {
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 20*time.Second)
		processed, err := repository.ProjectNextUsage(attempt)
		cancel()
		if err != nil && ctx.Err() == nil {
			logger.Warn("runtime usage projection failed", "error_type", fmt.Sprintf("%T", err))
		}
		if processed {
			continue
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
