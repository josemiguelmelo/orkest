package kubernetes

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"slices"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	kube "github.com/josemiguelmelo/orkest/internal/adapters/executors/engine/kubernetes"
	"github.com/josemiguelmelo/orkest/internal/adapters/imagebuild"
	"github.com/josemiguelmelo/orkest/internal/server/executionprofile"
	profile "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
)

const probeName = "orkest-image-validation"

type Validator struct {
	config kube.EngineConfig
	image  func(context.Context, name.Reference) (v1.Image, error)
}

var _ executionprofile.PrebuiltValidator = (*Validator)(nil)

func NewValidator(config kube.EngineConfig) *Validator {
	return &Validator{config: config, image: registryImage}
}

type httpsTransport struct{}

func (httpsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" {
		return nil, errors.New("execution image registries must use HTTPS")
	}
	return remote.DefaultTransport.RoundTrip(req)
}

func registryImage(ctx context.Context, ref name.Reference) (v1.Image, error) {
	return remote.Image(ref, remote.WithContext(ctx), remote.WithAuthFromKeychain(authn.DefaultKeychain),
		remote.WithTransport(httpsTransport{}), remote.WithPlatform(v1.Platform{OS: "linux", Architecture: runtime.GOARCH}))
}

func (v *Validator) ResolvePrebuilt(ctx context.Context, build profile.Build) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	pinned, err := v.resolve(ctx, build.PrebuiltImage)
	if err != nil {
		return "", executionprofile.Failure("resolve_prebuilt_image", "Could not resolve the execution image. Check the registry reference, HTTPS connectivity and platform registry credentials.", err)
	}
	return pinned, nil
}

func (v *Validator) resolve(ctx context.Context, image string) (string, error) {
	ref, err := name.ParseReference(image)
	if err != nil {
		return "", err
	}
	artifact, err := v.image(ctx, ref)
	if err != nil {
		return "", err
	}
	digest, err := artifact.Digest()
	if err != nil {
		return "", err
	}
	return ref.Context().Digest(digest.String()).Name(), nil
}

func (v *Validator) ValidatePrebuilt(ctx context.Context, build profile.Build) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	ref, err := name.NewDigest(build.ResolvedPrebuilt)
	if err != nil {
		return nil, executionprofile.Failure("inspect_prebuilt_image", "The execution image must be pinned by digest.", err)
	}
	config, err := v.inspect(ctx, ref)
	if err != nil {
		return nil, executionprofile.Failure("inspect_prebuilt_image", "Could not inspect the pinned Linux execution image for the platform architecture.", err)
	}
	if !slices.Equal(config.Config.Entrypoint, []string{"/usr/local/bin/agentctl"}) {
		return nil, executionprofile.Failure("prebuilt_entrypoint", "The image must use /usr/local/bin/agentctl as its entrypoint.", errors.New("incompatible agentctl entrypoint"))
	}
	output, err := v.runProbe(ctx, build)
	if err != nil {
		return nil, err
	}
	runtimes := imagebuild.DetectedRuntimes(output)
	if len(runtimes) == 0 {
		return nil, executionprofile.Failure("detect_prebuilt_runtimes", "The prebuilt image contains no compatible pinned Orkest runtime.", errors.New("no compatible runtime detected"))
	}
	return runtimes, nil
}

func (v *Validator) inspect(ctx context.Context, ref name.Digest) (*v1.ConfigFile, error) {
	artifact, err := v.image(ctx, ref)
	if err != nil {
		return nil, err
	}
	config, err := artifact.ConfigFile()
	if err != nil {
		return nil, err
	}
	if config.OS != "linux" || config.Architecture != runtime.GOARCH {
		return nil, errors.New("image platform does not match Linux platform architecture")
	}
	return config, nil
}
