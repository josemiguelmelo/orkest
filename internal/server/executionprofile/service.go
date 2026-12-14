package executionprofile

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/distribution/reference"
	modelerrors "github.com/josemiguelmelo/orkest/internal/contracts/problem"
	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
	"github.com/josemiguelmelo/orkest/internal/platform/ids"
	executionprofilemodel "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
)

var ErrNotConfigured = errors.New("execution image registry is not configured")

var ErrPrebuiltNotConfigured = errors.New("prebuilt execution image validation is not configured")

type ExecutionProfileService struct {
	prebuiltEnabled   bool
	profileRepository ExecutionProfileRepository
	access            WorkspaceAccess
	imageRepository   string
	images            map[coreruntime.Runtime]string
}

func NewExecutionProfileService(profileRepository ExecutionProfileRepository, access WorkspaceAccess, imageRepository string, images map[coreruntime.Runtime]string, prebuiltEnabled bool) *ExecutionProfileService {
	return &ExecutionProfileService{profileRepository: profileRepository, access: access, imageRepository: imageRepository, images: images, prebuiltEnabled: prebuiltEnabled}
}

func (s *ExecutionProfileService) List(ctx context.Context, user, org, ws string) ([]executionprofilemodel.Profile, error) {
	if _, err := s.access.GetWorkspace(ctx, user, org, ws); err != nil {
		return nil, err
	}
	return s.profileRepository.List(ctx, ws)
}

func (s *ExecutionProfileService) Builds(ctx context.Context, user, org, ws, id string) ([]executionprofilemodel.Build, error) {
	if _, err := s.access.GetWorkspace(ctx, user, org, ws); err != nil {
		return nil, err
	}
	if _, err := s.profileRepository.Get(ctx, ws, id); err != nil {
		return nil, err
	}
	return s.profileRepository.Builds(ctx, ws, id)
}

// Save snapshots build inputs and enqueues atomically; generation is optimistic concurrency control.
func (s *ExecutionProfileService) Save(ctx context.Context, user, org, ws, id string, generation int64, input executionprofilemodel.Input) (executionprofilemodel.Profile, error) {
	w, err := s.access.GetWorkspace(ctx, user, org, ws)
	if err != nil {
		return executionprofilemodel.Profile{}, err
	}
	if w.Role != "admin" && w.Role != "owner" {
		return executionprofilemodel.Profile{}, modelerrors.ErrForbidden
	}
	input.Name = strings.TrimSpace(input.Name)
	input.ToolchainImage = strings.TrimSpace(input.ToolchainImage)
	input.PrebuiltImage = strings.TrimSpace(input.PrebuiltImage)
	if input.Name == "" || len(input.Name) > 200 || len(input.Description) > 2000 || !input.Runtime.Available() {
		return executionprofilemodel.Profile{}, modelerrors.ErrInvalid
	}
	image := input.PrebuiltImage
	source := executionprofilemodel.ImageSourcePrebuilt
	switch {
	case input.PrebuiltImage != "" && input.ToolchainImage != "":
		return executionprofilemodel.Profile{}, modelerrors.ErrInvalid
	case input.ToolchainImage != "":
		image, source = input.ToolchainImage, executionprofilemodel.ImageSourceToolchain
	}
	if input.ImageSource != "" && input.ImageSource != source {
		return executionprofilemodel.Profile{}, modelerrors.ErrInvalid
	}
	if _, err = reference.ParseNormalizedNamed(image); err != nil {
		return executionprofilemodel.Profile{}, modelerrors.ErrInvalid
	}
	input.ImageSource = source
	if source == executionprofilemodel.ImageSourcePrebuilt {
		if !s.prebuiltEnabled {
			return executionprofilemodel.Profile{}, ErrPrebuiltNotConfigured
		}
	} else {
		target, parseErr := reference.ParseNormalizedNamed(s.imageRepository)
		if parseErr != nil || !reference.IsNameOnly(target) {
			return executionprofilemodel.Profile{}, ErrNotConfigured
		}
	}

	create := id == ""
	if create {
		id, err = ids.NewUUID()
		if err != nil {
			return executionprofilemodel.Profile{}, err
		}
	} else {
		previous, getErr := s.profileRepository.Get(ctx, ws, id)
		if getErr != nil {
			return executionprofilemodel.Profile{}, getErr
		}
		if previous.Runtime != input.Runtime {
			return executionprofilemodel.Profile{}, fmt.Errorf("%w: create another profile to change runtime", modelerrors.ErrInvalid)
		}
	}
	buildID, err := ids.NewUUID()
	if err != nil {
		return executionprofilemodel.Profile{}, err
	}
	p := executionprofilemodel.Profile{ID: id, WorkspaceID: ws, Input: input, Generation: generation}
	provider, _ := coreruntime.ProviderFor(input.Runtime)
	b := executionprofilemodel.Build{
		ID: buildID, ProfileID: id, WorkspaceID: ws, Runtime: input.Runtime,
		RuntimeVersion: provider.Version(), ImageSource: source,
		ToolchainImage: input.ToolchainImage, PrebuiltImage: input.PrebuiltImage,
	}
	if source == executionprofilemodel.ImageSourceToolchain {
		b.BaseImage = s.images[input.Runtime]
		if b.BaseImage == "" {
			b.BaseImage = provider.DefaultImage()
		}
		b.Destination = s.imageRepository + ":build-" + buildID
	}
	return s.profileRepository.Save(ctx, p, b, create)
}

// Resolve is internal: callers have already authorized the workspace operation.
func (s *ExecutionProfileService) Resolve(ctx context.Context, ws, id string, runtime coreruntime.Runtime) (string, error) {
	p, err := s.profileRepository.Get(ctx, ws, id)
	if err != nil {
		return "", err
	}
	if p.Runtime != runtime || p.ExecutionImage == "" {
		return "", fmt.Errorf("%w: profile image is not ready or runtime is incompatible", modelerrors.ErrConflict)
	}
	return p.ExecutionImage, nil
}

func (s *ExecutionProfileService) ValidateProfile(ctx context.Context, ws, id string, runtime coreruntime.Runtime) error {
	p, err := s.profileRepository.Get(ctx, ws, id)
	if err != nil {
		return err
	}
	if p.Runtime != runtime {
		return modelerrors.ErrInvalid
	}
	return nil
}
