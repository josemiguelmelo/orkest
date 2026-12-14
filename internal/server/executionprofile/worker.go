package executionprofile

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/josemiguelmelo/orkest/internal/platform/ids"
	executionprofilemodel "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
)

type ExecutionProfileWorker struct {
	profileRepository ExecutionProfileRepository
	builder           Builder
	validator         PrebuiltValidator
	logger            *slog.Logger
	workers           int
}

func NewExecutionProfileWorker(profileRepository ExecutionProfileRepository, builder Builder, validator PrebuiltValidator, logger *slog.Logger, workers int) *ExecutionProfileWorker {
	if workers < 1 {
		workers = 1
	}
	return &ExecutionProfileWorker{profileRepository: profileRepository, builder: builder, validator: validator, logger: logger, workers: workers}
}

func (w *ExecutionProfileWorker) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 0; i < w.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.runWorker(ctx)
		}()
	}
	wg.Wait()
}

func (w *ExecutionProfileWorker) runWorker(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		if err := w.process(ctx); err != nil {
			var state interface{ SQLState() string }
			if errors.As(err, &state) {
				w.logger.Error("image build queue operation failed", "error_type", fmt.Sprintf("%T", err), "sqlstate", state.SQLState())
			} else {
				w.logger.Error("image build queue operation failed", "error_type", fmt.Sprintf("%T", err))
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *ExecutionProfileWorker) process(ctx context.Context) error {
	started := time.Now()
	owner, err := ids.NewUUID()
	if err != nil {
		return err
	}
	b, ok, err := w.profileRepository.Claim(ctx, owner, w.builder != nil, w.validator != nil)
	if err != nil || !ok {
		return err
	}
	w.logger.Info("image build claimed", "build_id", b.ID, "workspace_id", b.WorkspaceID, "state", b.Status)
	buildCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	buildID := b.ID
	done := make(chan struct{})
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-buildCtx.Done():
				return
			case <-t.C:
				if w.profileRepository.Heartbeat(buildCtx, buildID, owner) != nil {
					cancel()
					return
				}
			}
		}
	}()
	var image string
	stage := "resolve_inputs"
	if b.PrebuiltImage != "" {
		stage = "validate_prebuilt_image"
		image, b.ExecutionRuntimes, err = w.preparePrebuilt(buildCtx, b)
	} else if b.Status == "reconciling" {
		stage = "reconcile_registry_artifact"
		image, err = w.builder.Reconcile(buildCtx, b)
	} else {
		var resolved executionprofilemodel.Build
		resolved, err = w.builder.ResolveInputs(buildCtx, b)
		if err == nil {
			b = resolved
			stage = "persist_resolved_inputs"
		}
		if err == nil {
			err = w.profileRepository.PinInputs(buildCtx, b)
		}
		if err == nil {
			stage = "build_and_push_validate"
			image, err = w.builder.BuildAndPush(buildCtx, b)
		}
	}
	close(done)
	<-heartbeatDone
	status, diagnostic := "ready", ""
	if err != nil {
		failureStage, safeMessage := SafeFailure(err)
		status, diagnostic = "failed", "Image composition failed; verify input compatibility and registry access."
		if b.PrebuiltImage != "" {
			diagnostic = safeMessage
			if buildCtx.Err() != nil {
				status, diagnostic = "interrupted", "Image validation was interrupted; save the profile to retry."
			}
		} else if buildCtx.Err() != nil || b.Status == "reconciling" {
			status, diagnostic = "interrupted", "Build outcome is uncertain; reconcile registry state before explicit retry."
		}
		if failureStage == "unknown" {
			failureStage = stage
		}
		w.logger.Error("image build failed", "build_id", b.ID, "workspace_id", b.WorkspaceID,
			"stage", failureStage, "status", status, "reason", safeMessage, "error_type", fmt.Sprintf("%T", err),
			"timed_out", buildCtx.Err() != nil, "duration", time.Since(started).Round(time.Millisecond))
	} else {
		w.logger.Info("image build completed", "build_id", b.ID, "workspace_id", b.WorkspaceID,
			"status", status, "stage", stage, "duration", time.Since(started).Round(time.Millisecond))
	}
	persistCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if err := w.profileRepository.Finish(persistCtx, b, status, image, diagnostic); err != nil {
		w.logger.Error("image build result persistence failed", "build_id", b.ID, "workspace_id", b.WorkspaceID,
			"status", status, "error_type", fmt.Sprintf("%T", err))
		return err
	}
	return nil
}

func (w *ExecutionProfileWorker) preparePrebuilt(ctx context.Context, b executionprofilemodel.Build) (string, []string, error) {
	if b.ResolvedPrebuilt == "" {
		digest, err := w.validator.ResolvePrebuilt(ctx, b)
		if err != nil {
			return "", nil, err
		}
		b.ResolvedPrebuilt = digest
		if err := w.profileRepository.PinInputs(ctx, b); err != nil {
			return "", nil, Failure("persist_resolved_image", "Could not persist the resolved image digest.", err)
		}
	}
	runtimes, err := w.validator.ValidatePrebuilt(ctx, b)
	if err != nil {
		return "", nil, err
	}
	return b.ResolvedPrebuilt, runtimes, nil
}
