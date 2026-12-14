# Helm deployment

The chart at [`deploy/helm/orkest`](../../deploy/helm/orkest) deploys Orkest with
its in-cluster Kubernetes executor. It uses the public GHCR images published by
the repository's [release workflow](../../.github/workflows/release.yml). One
`imageTag` selects the matching platform and runtime images.

The chart does not install PostgreSQL, Keycloak, an ingress controller, or storage
provisioners. Those services and a compatible RWX storage
class are supplied by the cluster. See the [example values](../../deploy/helm/orkest/values.example.yaml).

## ArgoCD

Configure the Application in your app-of-apps repository to use this repository
and chart path. For example:

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: orkest
  namespace: argocd
spec:
  project: default
  sources:
    - repoURL: https://github.com/josemiguelmelo/orkest.git
      targetRevision: main
      path: deploy/helm/orkest
      helm:
        valueFiles:
          - $values/apps/orkest/values.yaml
    - repoURL: https://github.com/OWNER/ARGOCD-CONFIG.git
      targetRevision: main
      ref: values
  destination:
    server: https://kubernetes.default.svc
    namespace: orkest
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
```

Copy `values.example.yaml` to `apps/orkest/values.yaml` in the ArgoCD
configuration repository and replace the example URLs, storage settings, and
Secret name. The second source is values-only; replace its repository with your
app-of-apps repository. Keep secret contents in a secret manager, not Git. Pin
`targetRevision` to a release tag or commit to promote chart and application
updates explicitly.

## Values and secrets

The required values are `imageTag`, `secretName`, `oidc.issuerURL`,
`ingress.host`, and `ingress.tlsSecretName`. The callback URL is derived as
`https://<ingress.host>/auth/callback`; register it with the OIDC provider. Set
`oidc.internalIssuerURL` only when the server needs a different in-cluster OIDC
address for discovery and token requests.

The Kubernetes Secret named by `secretName` must contain these keys:

| Key | Purpose |
| --- | --- |
| `DATABASE_URL` | PostgreSQL connection string |
| `OIDC_CLIENT_SECRET` | OIDC client credential |
| `ORKEST_INTEGRATION_ENCRYPTION_KEY` | Stable 32-byte hex key for encrypted credentials |
| `ORKEST_BOOTSTRAP_ADMIN_PASSWORD` | Initial local administrator password |

Provider credentials can be stored in the same Secret. Add only the needed key
names to `providerEnv`; each name is passed to the platform and mapped to the
same key in the Secret. For Codex host login, set `codexAuthEnabled: true` and
include `CODEX_AUTH_JSON` in the Secret. Do not put secret contents in Helm values.

## Storage, networking, and operations

The chart creates a 20Gi `ReadWriteMany` claim by default. Set
`storage.storageClassName` for a compatible provisioner, `storage.size` to change
capacity, or `storage.claimName` to use an existing claim. The claim is mounted at
`/var/lib/orkest`; the executor's worker paths use the `agent-executions`
subdirectory. The chart keeps its PVC when the Helm release is removed.

The platform runs as UID/GID 1000, and worker Pods use the same IDs to access the
shared claim. The platform service account has namespaced Pod, Service,
ConfigMap, and Secret get/create/delete permissions, plus list permissions for
startup reconciliation and Pod-log access. Worker Pods use a separate service
account with token automount disabled. The chart fixes the deployment at one
replica because multi-instance coordination is not qualified.

Permit platform-to-worker control traffic on TCP 8081 and worker-to-platform MCP
traffic. Keep worker Services internal. Back up PostgreSQL, the encryption key, and the complete persistent
claim together. Environment variables sourced from Secrets are read when the Pod
starts; restart the Deployment after rotating their values.

Real-cluster recovery and runtime continuation remain unqualified. See the
[Kubernetes executor reference](../reference/executors/kubernetes.md#current-qualification-limits)
for limits on toolchain composition and task-editor workloads.

The chart provisions validation Job permissions and a deny-all NetworkPolicy
for image validation Pods in the release namespace. Use an Orkest image tag
that includes Kubernetes prebuilt image validation. Use one Orkest release per
namespace, with a CNI that enforces NetworkPolicy. Keep validation Pods outside
broader allow policies, since Kubernetes combines allowed traffic across
policies. The platform and workload nodes must use the same CPU architecture.

For a private prebuilt image, set `executionImageRegistrySecret` to an existing
`kubernetes.io/dockerconfigjson` Secret in the release namespace. The platform
mounts it to resolve and inspect images. Set `executionImagePullSecrets` to the
list of existing pull Secrets for validation Pods and worker Pods. The same
Secret can be used for both settings. The platform needs HTTPS access to the
registry and its authentication endpoints.

Render before connecting the chart to ArgoCD:

```sh
helm lint deploy/helm/orkest -f deploy/helm/orkest/values.example.yaml
helm template orkest deploy/helm/orkest -n orkest -f deploy/helm/orkest/values.example.yaml
```
