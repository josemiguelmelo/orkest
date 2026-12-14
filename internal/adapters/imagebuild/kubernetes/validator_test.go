package kubernetes

import (
	"context"
	"io"
	"net/http"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	kube "github.com/josemiguelmelo/orkest/internal/adapters/executors/engine/kubernetes"
	"github.com/josemiguelmelo/orkest/internal/server/executionprofile"
	profile "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
)

type fakeAPI struct {
	t             *testing.T
	policyMissing bool
	job           map[string]any
	deleted       bool
}

func (f *fakeAPI) Do(_ context.Context, method, path string, body any) (map[string]any, int, error) {
	f.t.Helper()
	switch {
	case strings.HasSuffix(path, "/networkpolicies/"+probeName):
		if f.policyMissing {
			return nil, http.StatusNotFound, nil
		}
		return nil, http.StatusOK, nil
	case method == http.MethodPost && strings.HasSuffix(path, "/jobs"):
		f.job = body.(map[string]any)
		return map[string]any{"metadata": map[string]any{"uid": "job-uid"}}, http.StatusCreated, nil
	case method == http.MethodGet && strings.Contains(path, "/pods?labelSelector="):
		if !strings.HasSuffix(path, "batch.kubernetes.io%2Fcontroller-uid%3Djob-uid") {
			f.t.Fatalf("unexpected validation Pod selector: %s", path)
		}
		return map[string]any{"items": []any{map[string]any{
			"metadata": map[string]any{"name": "validation-pod"},
			"status":   map[string]any{"phase": "Succeeded"},
		}}}, http.StatusOK, nil
	case method == http.MethodDelete && strings.Contains(path, "/jobs/"):
		options := body.(map[string]any)
		if options["propagationPolicy"] != "Background" || options["preconditions"].(map[string]string)["uid"] != "job-uid" {
			f.t.Fatalf("unsafe cleanup options: %v", options)
		}
		f.deleted = true
		return nil, http.StatusOK, nil
	}
	f.t.Fatalf("unexpected Kubernetes request: %s %s", method, path)
	return nil, 0, nil
}

func (f *fakeAPI) PodLogs(_ context.Context, path string) (io.ReadCloser, error) {
	f.t.Helper()
	if !strings.HasSuffix(path, "/pods/validation-pod/log?container=probe&limitBytes=4096") {
		f.t.Fatalf("unexpected Pod log request: %s", path)
	}
	return io.NopCloser(strings.NewReader("opencode\nunknown-runtime\n")), nil
}

func TestPrebuiltValidationUsesPinnedImage(t *testing.T) {
	ctx := context.Background()
	api := &fakeAPI{t: t}
	validator := NewValidator(kube.EngineConfig{
		Client: api, Namespace: "agents", InstallationID: "test", UID: 1234, GID: 5678,
		ImagePullSecrets: []string{"registry"}, ServiceAccount: "workers",
	})
	artifact, err := mutate.ConfigFile(empty.Image, &v1.ConfigFile{
		OS: "linux", Architecture: runtime.GOARCH, Config: v1.Config{Entrypoint: []string{"/usr/local/bin/agentctl"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	validator.image = func(_ context.Context, ref name.Reference) (v1.Image, error) {
		refs = append(refs, ref.Name())
		return artifact, nil
	}
	build := profile.Build{ID: "build", Owner: "claim", PrebuiltImage: "registry.example.com/worker:latest"}
	build.ResolvedPrebuilt, err = validator.ResolvePrebuilt(ctx, build)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := artifact.Digest()
	if err != nil {
		t.Fatal(err)
	}
	pinned := "registry.example.com/worker@" + digest.String()
	runtimes, err := validator.ValidatePrebuilt(ctx, build)
	if err != nil {
		t.Fatal(err)
	}
	if len(runtimes) != 1 || runtimes[0] != "opencode" || len(refs) != 2 || refs[0] != build.PrebuiltImage || refs[1] != pinned {
		t.Fatalf("registry refs = %v, runtimes = %v", refs, runtimes)
	}
	spec := api.job["spec"].(map[string]any)
	template := spec["template"].(map[string]any)
	pod := template["spec"].(map[string]any)
	probe := pod["containers"].([]map[string]any)[0]
	if probe["image"] != pinned || pod["automountServiceAccountToken"] != false ||
		pod["imagePullSecrets"].([]map[string]string)[0]["name"] != "registry" ||
		pod["securityContext"].(map[string]any)["runAsUser"] != int64(1234) ||
		template["metadata"].(map[string]any)["labels"].(map[string]string)["orkest.image-validation"] != "true" ||
		spec["activeDeadlineSeconds"] != 180 || spec["ttlSecondsAfterFinished"] != 300 || !api.deleted {
		t.Fatalf("unexpected validation Job or cleanup: %v, deleted=%v", api.job, api.deleted)
	}
}

func TestPrebuiltProbeRequiresNetworkPolicy(t *testing.T) {
	api := &fakeAPI{t: t, policyMissing: true}
	validator := NewValidator(kube.EngineConfig{Client: api})
	_, err := validator.runProbe(context.Background(), profile.Build{})
	stage, _ := executionprofile.SafeFailure(err)
	if err == nil || stage != "isolate_prebuilt_image" || api.job != nil {
		t.Fatalf("probe without isolation: stage=%q, job=%v, error=%v", stage, api.job, err)
	}
}
