# Kubernetes agentctl executor

`ORKEST_EXECUTOR=kubernetes` launches one directly managed Pod and one internal
ClusterIP Service per run. Docker remains the default; Local remains available
for trusted single-user development. A Helm chart is available at
[`deploy/helm/orkest`](../../../deploy/helm/orkest); see the [Helm deployment
guide](../../operations/helm.md) for ArgoCD configuration and values.

## Requirements

- Run the Orkest platform inside the target Kubernetes cluster. The initial
  implementation uses the platform Pod's service-account token and CA bundle.
  Kubeconfig-based remote clusters are not supported.
- Set `ORKEST_KUBERNETES_NAMESPACE`, `ORKEST_KUBERNETES_INSTALLATION_ID`, and
  `ORKEST_KUBERNETES_DATA_PVC`. The PVC must already exist and provide durable,
  shared ReadWriteMany storage. Mount that same PVC in the platform at
  `ORKEST_DATA_DIR/agent-executions`; optionally set
  `ORKEST_KUBERNETES_DATA_SUBPATH` to the PVC-relative prefix used by both.
- Set platform and worker UID/GID to the same non-root values with write access
  to the PVC. `ORKEST_KUBERNETES_UID` and `ORKEST_KUBERNETES_GID` default to the
  platform process IDs. Task directories are mode 0700.
- The worker MCP endpoint is derived as
  `http://<platform-service>.<namespace>.svc:<port>`. Set
  `ORKEST_KUBERNETES_PLATFORM_SERVICE_NAME` and
  `ORKEST_KUBERNETES_PLATFORM_SERVICE_PORT` to match the in-cluster platform
  Service (defaults: `orkest`, `8080`). The Service must route to the platform's
  `HTTP_ADDR`. `ORKEST_AGENT_MCP_URL` is ignored for Kubernetes.
- Give the platform service account only namespaced Pod, Service, Secret
  lifecycle and Pod-log permissions. Worker Pods disable service-account token
  automount and have no Kubernetes API permissions. Keep worker Services out of
  ingress and public load balancers; allow platform-to-worker TCP 8081 and
  worker-to-platform MCP traffic in cluster network policy.
- The [Helm chart](../../../deploy/helm/orkest) creates the namespaced platform
  Role/RoleBinding and a separate worker service account with token automount
  disabled. For manual deployments, start from the [namespace RBAC example](kubernetes-rbac.yaml).
- Configure runtime images with the existing `AGENTCTL_*_IMAGE` variables. The
  platform's image pull credentials must be available to the namespace. Runtime
  image overrides and execution-image digests are selected per run.

Provider environment values named by `ORKEST_AGENT_PROVIDER_ENV` are copied into
a run-scoped Kubernetes Secret and exposed to that Pod by Secret key reference.
The Secret is removed after confirmed Pod termination. For Codex host login,
configure `ORKEST_KUBERNETES_CODEX_AUTH_SECRET` and
`ORKEST_KUBERNETES_CODEX_AUTH_SECRET_KEY` to mount an existing Secret key
read-only for Codex workers only. The host-path `ORKEST_CODEX_AUTH_FILE` option
is not used by Kubernetes. Codex API-key environment configuration continues to
work.

`ORKEST_KUBERNETES_IMAGE_PULL_SECRETS` accepts a comma-separated list of
operator-owned pull Secret names. Requests and limits default to 250m/512Mi and
2 CPU/4Gi; override them with `ORKEST_KUBERNETES_CPU_REQUEST`,
`ORKEST_KUBERNETES_MEMORY_REQUEST`, `ORKEST_KUBERNETES_CPU_LIMIT`, and
`ORKEST_KUBERNETES_MEMORY_LIMIT`.

## Lifecycle and storage

The executor prepares selected repositories on the shared PVC using the existing
checkout providers. A worker receives only that task's `work` and `agentctl-state`
subpaths at `/workspace` and `/agentctl-state`. Direct conversations keep the
same storage scope as other executors. Pods use `restartPolicy: Never`; platform
shutdown does not delete a worker. A stable Service DNS name is persisted as the
worker endpoint.

Cancellation requests graceful Pod deletion with a UID precondition, waits for
API-confirmed disappearance, then removes the owned Service and run Secret. PVC
contents are retained. An API error or timeout is reported as unresolved
ownership; it does not authorize starting a replacement. If a node is unreachable,
an operator must fence it before resuming work against the same files.

## Current qualification limits

The Kubernetes agent engine has deterministic fake-API coverage for worker Pod
readiness, lifecycle, Secret handling, PVC paths, ownership conflicts and
uncertain create cleanup. It has not yet been qualified against a real cluster,
shared-volume provisioner, all five runtimes, platform restart, or live session
continuation. Operators must provision the documented network rules for
platform-to-worker control traffic and worker-to-platform MCP traffic.

Prebuilt execution profiles use the registry API and a short-lived Kubernetes
validation Job. Apply the Job permissions and validation NetworkPolicy from
[kubernetes-rbac.yaml](kubernetes-rbac.yaml) in the workload namespace. Use a
CNI that enforces NetworkPolicy and ensure other policies do not grant the
validation Pods ingress or egress. The Job uses the workload UID/GID and
image-pull settings, temporary volumes, and no workspace credentials or
service-account token. The deadline bounds probes after platform loss, and the
Job TTL removes finished Jobs and their Pods.

The platform must reach the registry over HTTPS. For private registries, mount
a Docker-format credential file at `$DOCKER_CONFIG/config.json` in the
platform Pod for digest resolution and image configuration inspection.
Configure `ORKEST_KUBERNETES_IMAGE_PULL_SECRETS` for the kubelet to pull the
same image for validation and execution. Image references are pinned to a Linux
manifest for the platform binary's architecture. Use a workload node pool
with that architecture. Live registry and cluster verification is documented
in [image builds](../../operations/image-builds.md).

Toolchain composition remains Docker-backed and is disabled on Kubernetes.
Kubeconfig-based remote clusters and end-to-end failure/recovery
qualification remain unsupported or unverified. The Kubernetes engine does not
implement task-editor workloads; editor starts remain unavailable because the
required protected sharing, private gateway routing, denied egress and confirmed
termination guarantees are not provided by this agent-only integration.

The executor does not create namespaces, PVCs, network policies, or Helm
resources. The Helm chart can create the namespaced RBAC and PVC; network policies
and a compatible RWX storage class remain operator responsibilities.

A pasted [workspace Codex login](../runtimes/codex.md#shared-workspace-chatgpt-login)
uses a writable workspace credential subpath on the executor's shared PVC.
It does not use or update the executor's legacy read-only Codex Secret.
