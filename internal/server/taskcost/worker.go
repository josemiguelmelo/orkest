package taskcost

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var ErrInvalidUsage = errors.New("invalid runtime usage")

type ProjectionRepository interface {
	ProjectNextUsage(context.Context) (bool, error)
}

func RunProjectionWorker(ctx context.Context, repository ProjectionRepository, logger *slog.Logger) {
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 15*time.Second)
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
