# Codex runtime

## Configuration

- Runtime `codex`, provider `openai`, explicit model ID.
- Docker installs pinned `@agentclientprotocol/codex-acp`; Local needs `codex-acp` on `PATH`.
  [Inventory](../../../internal/contracts/runtimecatalog/versions.json).
- Workspace secret: `OPENAI_API_KEY` or `CODEX_API_KEY`; headless startup disables browser login.
- Local reuses existing `~/.codex/auth.json`; `ORKEST_CODEX_AUTH_FILE` overrides.
  Docker requires an explicit daemon-visible path. Copy to private Codex home;
  refreshes never update host source.

## Runtime behavior

- Instructions/skills become developer instructions; MCP uses ACP session options.
- `ask`: `workspace-write`; `autonomous`: `agent-full-access`.
- Reserve HOME, CODEX, model-provider/auth-mode variables against caller overrides.
- Retain private Codex home/adapter state with durable task storage.
- Workspace GitHub integration credentials are exported as `GH_TOKEN` on launch
  and restore, overriding workspace GitHub token variables. This authenticates
  absolute `gh` paths and shells that reset `PATH`, including outside checkouts.
  Git HTTPS authentication remains configured separately through `GIT_CONFIG_*`.

The configured model must also be confirmed through ACP before prompts on both
create and restore. Unsupported confirmation preserves state and fails visibly.
Deterministic conformance is covered; live model confirmation and continuation
remain unverified for this provider. See [shared verification/recovery](README.md#verification-and-recovery)
and [runtime qualification](../../development/testing.md#runtime-qualification).

## Shared workspace ChatGPT login

In Workspace Settings, choose **Codex authentication** and paste the contents
of `auth.json` into **ChatGPT login**. Remove the workspace API key before
switching methods. Remove any explicitly configured executor login source
before selecting the workspace ChatGPT login.

Orkest seeds a writable workspace login on first use. Local uses its durable
data directory, Docker mounts the workspace login directory, and Kubernetes
mounts a credential subpath on the shared PVC. Only Codex workers using that
login receive it. Each worker keeps a private Codex home and session state.
Protect the executor storage and its backups as credential storage.

Codex writes renewed credentials into the shared file. Concurrent refresh
attempts can still race, as with separate local CLI processes sharing one
login. A different paste seeds a new login for new sessions. Existing
sessions retain their original login binding. Removing the setting affects
new sessions and does not revoke the existing login with OpenAI. If an
existing session's login fails, Orkest retains its work and session state.
