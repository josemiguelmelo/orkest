package kubernetes

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"time"

	kube "github.com/josemiguelmelo/orkest/internal/adapters/executors/engine/kubernetes"
	"github.com/josemiguelmelo/orkest/internal/adapters/imagebuild"
	"github.com/josemiguelmelo/orkest/internal/server/executionprofile"
	profile "github.com/josemiguelmelo/orkest/internal/server/executionprofile/model"
)

func (v *Validator) runProbe(ctx context.Context, build profile.Build) (string, error) {
	client := v.config.Client
	namespace := v.config.Namespace
	policyPath := "/apis/networking.k8s.io/v1/namespaces/" + namespace + "/networkpolicies/" + probeName
	if _, err := request(ctx, client, http.MethodGet, policyPath, nil); err != nil {
		return "", executionprofile.Failure("isolate_prebuilt_image", "Install the Orkest image validation NetworkPolicy and grant the platform permission to read it.", err)
	}
	jobs := "/apis/batch/v1/namespaces/" + namespace + "/jobs"
	identity := sha256.Sum256([]byte(v.config.InstallationID + "/" + build.ID + "/" + build.Owner))
	name := fmt.Sprintf("%s-%x", probeName, identity[:12])
	job, err := request(ctx, client, http.MethodPost, jobs, v.probeJob(name, build.ResolvedPrebuilt))
	if err != nil {
		return "", executionprofile.Failure("start_prebuilt_validation", "Could not create the Kubernetes image validation Job. Check platform permissions and namespace policy.", err)
	}
	metadata, _ := job["metadata"].(map[string]any)
	uid, _ := metadata["uid"].(string)
	if uid == "" {
		return "", errors.New("validation Job returned no UID")
	}
	jobPath := jobs + "/" + name
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, _, _ = client.Do(cleanup, http.MethodDelete, jobPath, map[string]any{
			"apiVersion": "v1", "kind": "DeleteOptions", "propagationPolicy": "Background",
			"preconditions": map[string]string{"uid": uid},
		})
	}()
	pods := "/api/v1/namespaces/" + namespace + "/pods"
	selector := url.QueryEscape("batch.kubernetes.io/controller-uid=" + uid)
	return v.waitForProbe(ctx, jobPath, pods, selector)
}

func (v *Validator) waitForProbe(ctx context.Context, jobPath, pods, selector string) (string, error) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		output, done, err := v.probeResult(ctx, pods, selector)
		if err != nil || done {
			return output, err
		}
		job, err := request(ctx, v.config.Client, http.MethodGet, jobPath, nil)
		if err != nil {
			return "", executionprofile.Failure("observe_prebuilt_validation", "Could not read the Kubernetes validation Job status.", err)
		}
		status, _ := job["status"].(map[string]any)
		conditions, _ := status["conditions"].([]any)
		for _, item := range conditions {
			condition, _ := item.(map[string]any)
			if condition["type"] == "Failed" && condition["status"] == "True" {
				return "", executionprofile.Failure("validate_prebuilt_image", "The Kubernetes validation Job failed. Check image pull access, scheduling and agentctl compatibility.", errors.New("validation Job failed"))
			}
		}
		select {
		case <-ctx.Done():
			return "", executionprofile.Failure("validate_prebuilt_image", "Kubernetes image validation timed out or was interrupted.", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (v *Validator) probeResult(ctx context.Context, pods, selector string) (string, bool, error) {
	list, err := request(ctx, v.config.Client, http.MethodGet, pods+"?labelSelector="+selector, nil)
	if err != nil {
		return "", false, executionprofile.Failure("observe_prebuilt_validation", "Could not list Kubernetes validation Pods.", err)
	}
	items, _ := list["items"].([]any)
	for _, item := range items {
		pod, _ := item.(map[string]any)
		status, _ := pod["status"].(map[string]any)
		switch status["phase"] {
		case "Succeeded":
			metadata, _ := pod["metadata"].(map[string]any)
			name, _ := metadata["name"].(string)
			output, err := v.probeLogs(ctx, pods+"/"+url.PathEscape(name)+"/log?container=probe&limitBytes=4096")
			return output, true, err
		case "Failed":
			return "", true, executionprofile.Failure("validate_prebuilt_image", "The image failed the agentctl or writable path checks, or the validation Pod was terminated.", errors.New("validation Pod failed"))
		}
	}
	return "", false, nil
}

func (v *Validator) probeLogs(ctx context.Context, path string) (string, error) {
	logs, ok := v.config.Client.(kube.LogAPI)
	if !ok {
		return "", errors.New("validation requires access to Kubernetes Pod logs")
	}
	body, err := logs.PodLogs(ctx, path)
	if err != nil {
		return "", executionprofile.Failure("read_prebuilt_validation", "Could not read Kubernetes image validation results.", err)
	}
	defer func() { _ = body.Close() }()
	output, err := io.ReadAll(io.LimitReader(body, 4096))
	return string(output), err
}

func request(ctx context.Context, client kube.API, method, path string, body any) (map[string]any, error) {
	resource, status, err := client.Do(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("unexpected Kubernetes API response HTTP %d", status)
	}
	return resource, nil
}

func (v *Validator) probeJob(name, image string) map[string]any {
	labels := map[string]string{"orkest.image-validation": "true", "orkest.installation": v.config.InstallationID}
	pullSecrets := make([]map[string]string, 0, len(v.config.ImagePullSecrets))
	for _, secret := range v.config.ImagePullSecrets {
		pullSecrets = append(pullSecrets, map[string]string{"name": secret})
	}
	resources := map[string]string{"cpu": "1", "memory": "512Mi", "ephemeral-storage": "512Mi"}
	pod := map[string]any{
		"restartPolicy": "Never", "automountServiceAccountToken": false, "enableServiceLinks": false,
		"terminationGracePeriodSeconds": 5,
		"nodeSelector":                  map[string]string{"kubernetes.io/os": "linux", "kubernetes.io/arch": runtime.GOARCH},
		"securityContext": map[string]any{
			"runAsNonRoot": true, "runAsUser": v.config.UID, "runAsGroup": v.config.GID, "fsGroup": v.config.GID,
			"seccompProfile": map[string]string{"type": "RuntimeDefault"},
		},
		"volumes": []map[string]any{
			{"name": "work", "emptyDir": map[string]string{"sizeLimit": "128Mi"}},
			{"name": "state", "emptyDir": map[string]string{"sizeLimit": "128Mi"}},
		},
		"containers": []map[string]any{{
			"name": "probe", "image": image, "imagePullPolicy": "Always",
			"command":    []string{"/bin/sh", "-c", imagebuild.PrebuiltProbe()},
			"workingDir": "/workspace",
			"env": []map[string]string{
				{"name": "HOME", "value": "/agentctl-state"},
				{"name": "XDG_DATA_HOME", "value": "/agentctl-state/data"},
				{"name": "XDG_CACHE_HOME", "value": "/agentctl-state/cache"},
			},
			"volumeMounts": []map[string]string{
				{"name": "work", "mountPath": "/workspace"},
				{"name": "state", "mountPath": "/agentctl-state"},
			},
			"resources": map[string]any{"limits": resources},
			"securityContext": map[string]any{
				"allowPrivilegeEscalation": false,
				"capabilities":             map[string]any{"drop": []string{"ALL"}},
			},
		}},
	}
	if len(pullSecrets) > 0 {
		pod["imagePullSecrets"] = pullSecrets
	}
	if v.config.ServiceAccount != "" {
		pod["serviceAccountName"] = v.config.ServiceAccount
	}
	return map[string]any{
		"apiVersion": "batch/v1", "kind": "Job",
		"metadata": map[string]any{"name": name, "labels": labels},
		"spec": map[string]any{
			"backoffLimit": 0, "activeDeadlineSeconds": 180, "ttlSecondsAfterFinished": 300,
			"template": map[string]any{"metadata": map[string]any{"labels": labels}, "spec": pod},
		},
	}
}
