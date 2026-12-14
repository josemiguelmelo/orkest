# Image build adapters

- `executionprofile.Builder`: the consumer-owned port in `internal/server/executionprofile`;
  `cmd/server` selects BuildKit or Docker implementations.
- Both use `Prepare` in `internal/adapters/imagebuild` for validated Dockerfiles/runtime resources.
- Docker storage resolves inputs/validates outputs; metadata stays outside context;
  check exporter digests before promotion. The Docker store also implements
  `executionprofile.PrebuiltValidator` for prebuilt profiles.

```mermaid
flowchart LR
    Save[Save profile] -->|same transaction| Job[(Build job)]
    Job -->|claim lease| Worker[Build worker]
    Worker -->|toolchain| Backend[BuildKit or Docker adapter]
    Worker -->|prebuilt| Pin[Resolve and persist published digest]
    Pin --> Validate
    Backend -->|publish digest| Registry[(Registry)]
    Registry -->|pull and validate| Validate[Docker image validation]
    Validate -->|matching generation only| Ready[Ready profile image]
```

## Jobs and recovery

- Profile changes/jobs commit together. `SKIP LOCKED` claims, 90-second leases renewed
  every 20 seconds, 30-minute timeout. Configured workers run per process; multiple
  processes can build different profiles concurrently.
- BuildKit: build/push → Docker pull exported digest → runtime/writable-directory validation.
- Docker: validate locally → push → verify published digest.
- Prebuilt: pull and pin the digest, then check agentctl entrypoint and execution, writable paths, and which supported runtimes are installed at their pinned versions. A prebuilt image needs at least one match. Promotion records the runtime list with its digest. A reclaimed attempt validates the saved digest. If it lost the lease before pinning, it resolves the source again.
- Ready only after validation; generation checks prevent stale promotion.
  Discard raw output; sanitize persisted errors.
- Expired composition lease: inspect/validate the attempt's published image before retry. Unresolved
  outcomes become interrupted, requiring explicit retry.
- Shutdown joins builder without stopping agents. Client disconnection proves no daemon termination.

To exercise the prebuilt path against a registry, set `ORKEST_TEST_PREBUILT_IMAGE` to a published OpenCode agentctl image and run `go test -tags=docker ./internal/adapters/imagebuild/docker -run "^TestDockerPrebuiltExecutionImage$"`.

See [builder operations](../operations/image-builds.md) and [testing](testing.md).
