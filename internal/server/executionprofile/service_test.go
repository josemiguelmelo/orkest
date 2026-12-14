package executionprofile

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	modelerrors "github.com/josemiguelmelo/orkest/internal/contracts/problem"
	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
	executionprofilemodel "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
	workspacemodel "github.com/josemiguelmelo/orkest/internal/server/workspace/model"
)

type memoryRepo struct {
	ExecutionProfileRepository
	profile  executionprofilemodel.Profile
	build    executionprofilemodel.Build
	claimed  bool
	finishes int
}

func (r *memoryRepo) Get(_ context.Context, ws, id string) (executionprofilemodel.Profile, error) {
	if ws != r.profile.WorkspaceID || id != r.profile.ID {
		return executionprofilemodel.Profile{}, modelerrors.ErrNotFound
	}
	return r.profile, nil
}

func (r *memoryRepo) Save(_ context.Context, p executionprofilemodel.Profile, b executionprofilemodel.Build, _ bool) (executionprofilemodel.Profile, error) {
	r.profile = p
	r.build = b
	return p, nil
}

func (r *memoryRepo) Claim(_ context.Context, owner string, _, _ bool) (executionprofilemodel.Build, bool, error) {
	if r.claimed {
		return executionprofilemodel.Build{}, false, nil
	}
	r.claimed = true
	r.build.Owner = owner
	return r.build, true, nil
}

func (*memoryRepo) Heartbeat(context.Context, string, string) error { return nil }

func (*memoryRepo) PinInputs(context.Context, executionprofilemodel.Build) error { return nil }

func (r *memoryRepo) Finish(_ context.Context, b executionprofilemodel.Build, status, image, diagnostic string) error {
	if b.ID != r.build.ID || b.Owner != r.build.Owner {
		return errors.New("lost identity")
	}
	r.finishes++
	r.profile.ExecutionImage, r.profile.ExecutionRuntimes = image, b.ExecutionRuntimes
	r.build.Status = status
	r.build.ExecutionImage = image
	r.build.BuildError = diagnostic
	return nil
}

type workspaceAccess struct{ role string }

func (a workspaceAccess) GetWorkspace(context.Context, string, string, string) (workspacemodel.Workspace, error) {
	return workspacemodel.Workspace{Role: a.role}, nil
}

type builderFake struct {
	builds, reconciles int
	fail               bool
}

func (*builderFake) ResolveInputs(_ context.Context, b executionprofilemodel.Build) (executionprofilemodel.Build, error) {
	return b, nil
}

func (b *builderFake) BuildAndPush(context.Context, executionprofilemodel.Build) (string, error) {
	b.builds++
	if b.fail {
		return "", errors.New("sensitive registry error")
	}
	return "registry/image@sha256:123", nil
}

func (b *builderFake) Reconcile(context.Context, executionprofilemodel.Build) (string, error) {
	b.reconciles++
	return "registry/image@sha256:123", nil
}

func TestProfileAuthorizationAndScope(t *testing.T) {
	ctx := context.Background()
	r := &memoryRepo{profile: executionprofilemodel.Profile{ID: "p", WorkspaceID: "w", Input: executionprofilemodel.Input{Runtime: coreruntime.OpenCode}}}
	input := executionprofilemodel.Input{Name: "Java", Runtime: coreruntime.OpenCode, ToolchainImage: "example.com/team/java:21"}
	for _, role := range []string{"viewer", "member"} {
		s := NewExecutionProfileService(r, workspaceAccess{role}, "example.com/outputs", nil, false)
		if _, err := s.Save(ctx, "u", "o", "w", "", 0, input); !errors.Is(err, modelerrors.ErrForbidden) {
			t.Fatalf("%s allowed build: %v", role, err)
		}
	}
	s := NewExecutionProfileService(r, workspaceAccess{"admin"}, "example.com/outputs", nil, false)
	if _, err := s.Resolve(ctx, "other", "p", coreruntime.OpenCode); !errors.Is(err, modelerrors.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := s.Resolve(ctx, "w", "p", coreruntime.OpenCode); !errors.Is(err, modelerrors.ErrConflict) {
		t.Fatal("unprepared profile allowed", err)
	}
	if _, err := s.Save(ctx, "u", "o", "w", "", 0, input); err != nil {
		t.Fatal(err)
	}
	if r.build.ID == "" || r.build.BaseImage == "" || r.build.RuntimeVersion == "" {
		t.Fatal("missing captured build inputs")
	}
}

func TestWorkerReconcilesExpiredAttemptWithoutRebuilding(t *testing.T) {
	r := &memoryRepo{build: executionprofilemodel.Build{ID: "b", Status: "reconciling"}}
	builder := &builderFake{}
	w := NewExecutionProfileWorker(r, builder, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), 1)
	if err := w.process(context.Background()); err != nil {
		t.Fatal(err)
	}
	if builder.builds != 0 || builder.reconciles != 1 || r.build.Status != "ready" {
		t.Fatalf("unexpected recovery: %+v %+v", builder, r.build)
	}
}

func TestWorkerFailureIsSanitizedAndNotRetried(t *testing.T) {
	r := &memoryRepo{build: executionprofilemodel.Build{ID: "b", Status: "building"}}
	builder := &builderFake{fail: true}
	w := NewExecutionProfileWorker(r, builder, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), 1)
	if err := w.process(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := w.process(context.Background()); err != nil {
		t.Fatal(err)
	}
	if builder.builds != 1 || r.build.Status != "failed" || r.build.BuildError == "sensitive registry error" {
		t.Fatal("unsafe failure handling", r.build)
	}
}

type concurrentWorkerRepo struct {
	ExecutionProfileRepository
	mu       sync.Mutex
	builds   []executionprofilemodel.Build
	finished int
}

func (r *concurrentWorkerRepo) Claim(_ context.Context, owner string, _, _ bool) (executionprofilemodel.Build, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.builds) == 0 {
		return executionprofilemodel.Build{}, false, nil
	}
	b := r.builds[0]
	r.builds = r.builds[1:]
	b.Owner = owner
	b.Status = "building"
	return b, true, nil
}

func (*concurrentWorkerRepo) Heartbeat(context.Context, string, string) error { return nil }

func (*concurrentWorkerRepo) PinInputs(context.Context, executionprofilemodel.Build) error {
	return nil
}

func (r *concurrentWorkerRepo) Finish(context.Context, executionprofilemodel.Build, string, string, string) error {
	r.mu.Lock()
	r.finished++
	r.mu.Unlock()
	return nil
}

type concurrentBuilder struct {
	started chan struct{}
	release chan struct{}
}

func (*concurrentBuilder) ResolveInputs(_ context.Context, b executionprofilemodel.Build) (executionprofilemodel.Build, error) {
	return b, nil
}

func (b *concurrentBuilder) BuildAndPush(context.Context, executionprofilemodel.Build) (string, error) {
	b.started <- struct{}{}
	<-b.release
	return "registry/image@sha256:123", nil
}

func (*concurrentBuilder) Reconcile(context.Context, executionprofilemodel.Build) (string, error) {
	return "", nil
}

func TestWorkerRunsConfiguredBuildsConcurrently(t *testing.T) {
	r := &concurrentWorkerRepo{builds: []executionprofilemodel.Build{{ID: "one"}, {ID: "two"}}}
	builder := &concurrentBuilder{started: make(chan struct{}, 2), release: make(chan struct{})}
	w := NewExecutionProfileWorker(r, builder, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), 2)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	for i := 0; i < 2; i++ {
		select {
		case <-builder.started:
		case <-time.After(3 * time.Second):
			cancel()
			t.Fatal("configured workers did not start two builds concurrently")
		}
	}
	close(builder.release)
	deadline := time.After(3 * time.Second)
	for {
		r.mu.Lock()
		finished := r.finished
		r.mu.Unlock()
		if finished == 2 {
			break
		}
		select {
		case <-deadline:
			cancel()
			t.Fatal("both builds did not finish")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("worker pool did not stop after cancellation")
	}
}

type validatorFake struct {
	digest   string
	resolves int
	checked  string
}

func (v *validatorFake) ResolvePrebuilt(context.Context, executionprofilemodel.Build) (string, error) {
	v.resolves++
	return v.digest, nil
}

func (v *validatorFake) ValidatePrebuilt(_ context.Context, b executionprofilemodel.Build) ([]string, error) {
	v.checked = b.ResolvedPrebuilt
	return []string{"opencode", "codex"}, nil
}

func TestPrebuiltProfilePreparationWithoutBuilder(t *testing.T) {
	ctx := context.Background()
	r := &memoryRepo{}
	s := NewExecutionProfileService(r, workspaceAccess{"admin"}, "", nil, true)
	input := executionprofilemodel.Input{Name: "Prebuilt", PrebuiltImage: "example.com/agentctl:latest"}
	p, err := s.Save(ctx, "u", "o", "w", "", 0, input)
	if err != nil || p.ImageSource != "prebuilt" || r.build.BaseImage != "" || r.build.Destination != "" {
		t.Fatalf("prebuilt save: %+v, %v", r.build, err)
	}
	input.ToolchainImage = "example.com/tools:latest"
	if _, err := s.Save(ctx, "u", "o", "w", "", 0, input); !errors.Is(err, modelerrors.ErrInvalid) {
		t.Fatalf("accepted both image inputs: %v", err)
	}

	v := &validatorFake{digest: "example.com/agentctl@sha256:original"}
	w := NewExecutionProfileWorker(r, nil, v, slog.New(slog.NewTextHandler(io.Discard, nil)), 1)
	if err := w.process(ctx); err != nil {
		t.Fatal(err)
	}
	if v.resolves != 1 || v.checked != v.digest || r.build.ExecutionImage != v.digest || r.build.Status != "ready" {
		t.Fatalf("validation did not promote the pinned digest: %+v, %+v", v, r.build)
	}
	for _, runtime := range []coreruntime.Runtime{coreruntime.OpenCode, coreruntime.Codex} {
		if digest, err := s.Resolve(ctx, "w", p.ID, runtime); err != nil || digest != v.digest {
			t.Fatalf("detected runtime %s resolved to %q: %v", runtime, digest, err)
		}
	}
	if _, err := s.Resolve(ctx, "w", p.ID, coreruntime.Kiro); !errors.Is(err, modelerrors.ErrConflict) {
		t.Fatalf("undetected runtime resolved: %v", err)
	}
	r.build.ResolvedPrebuilt = r.build.ExecutionImage
	r.build.Status, r.claimed = "reconciling", false
	v.digest = "example.com/agentctl@sha256:replacement"
	if err := w.process(ctx); err != nil {
		t.Fatal(err)
	}
	if v.resolves != 1 || v.checked != r.build.ResolvedPrebuilt || r.build.ExecutionImage != r.build.ResolvedPrebuilt {
		t.Fatalf("recovery used a moved tag: %+v, %+v", v, r.build)
	}
}
