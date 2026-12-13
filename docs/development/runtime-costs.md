# Runtime usage and task costs

This contract supports issues #118–#126. Usage describes runtime observations;
reported amounts and API-equivalent estimates are distinct from a provider invoice.
Infrastructure spend, enforcement, exports and workspace dashboards are excluded.

## Attribution and accounting contract

Runs retain their starting workflow ID, stage ID, stage-entry version and stage
name, captured with run reservation. Moving or renaming stages never rewrites
history. Returning to Development creates another visit. Queued follow-up prompts
remain in the same run and inherit its attribution; dequeue time is not a new
stage snapshot. A new user-started run receives a new snapshot even when it restores
the same native session. Pre-feature history is unknown unless evidence establishes
its actual attribution. This feature adds no starts or assignment behavior.

The `usage_observed` event has a structured, optional `usage` payload. Worker,
wire and platform models are independent. The event envelope identifies its durable
run journal; `originRunId` and `originCommandId` identify the work that produced the
observation when known. A delayed session-wide observation must not inherit the
currently active command. Unknown origins remain partial/unattributed.

Two identities serve different purposes:

- Scoped journal run and sequence deduplicate transport replay.
- Native session, source, scope, epoch, observation identity and revision identify
  semantic observations and corrections. Request identities additionally include
  the run, command and durable prompt-delivery attempt, preventing command reuse
  across runs or reconciled native invocations from collapsing distinct work. A native monotonic `sourceSequence`, when
  available, permits ordered cumulative accounting. Local receive order is not
  evidence of native ordering.

Cumulative baselines belong to native session/source/scope/epoch across runs.
`baselineKnown` is evidence that the source started at a verified zero, not a
permission to treat missing history as zero. A restored pre-feature session has
an unknown initial baseline. Preserve its first observation as baseline evidence
without allocating its historical total to the next run. Counter decreases, resets,
corrections, ordering gaps and ambiguous scopes require explicit conservative
handling; never use an unconditional `max(current-previous, 0)` rule.

Distinct observations claiming the same native sequence are ambiguous. Neither
observation supplies an allocation or replaces the last unambiguous baseline.
Later ordered samples can establish an interval from that baseline; gaps across
runs retain unknown attribution. Revisions of the same observation are resolved
before normalization and do not create a sequence conflict.

`amount` is an exact decimal string with `unit`; retain currencies and credits
separately. Missing amount/count differs from explicit zero. Native input, output,
cache-read, cache-write and reasoning counts remain independently optional.
`tokenSemantics`, `pricingTier`, `cacheWriteTtl` and `billingMode` are present only
with evidence. Inclusive cache/reasoning buckets and parent/subagent totals require
qualified inclusion rules before valuation. Context occupancy (`contextUsed`,
`contextSize`) is separate and never supplies billable token counts.

Reported amounts and estimated equivalents are alternative valuations of the same
usage. Never add them together. Missing model, price, tier, token-inclusion evidence
or native usage yields unavailable/partial coverage, not a guessed amount. Failed,
cancelled and interrupted work retains whatever reliable evidence was observed.
Unattributed session evidence received through a run also keeps that run and its
stage/visit coverage partial, even if its precisely attributed token estimates are
complete. Transport origin does not assign that evidence's money to the run.

## Runtime capability inventory

Pins come from `internal/contracts/runtimecatalog/versions.json`; SDK version is
`github.com/coder/acp-go-sdk v0.13.5`. Pin changes require separate compatibility
review; collecting usage does not authorize upgrading or switching models.

| Runtime | Pin | Structured collection path | Qualification boundary |
| --- | --- | --- | --- |
| OpenCode | opencode v2.1.4 | Shared ACP prompt-response usage and session usage updates, when emitted | Native token inclusion, actual model identity, cancellation completeness and subagent inclusion remain unverified |
| Claude Code ACP | 0.99.0 | ACP per-turn `_meta.quota.model_usage`; session cumulative USD reports | Pinned source verifies cache-exclusive input and model rows including subagents; pricing tier, subscription billing and credentialed completeness need qualification |
| Codex ACP | 2.3.0 | ACP per-prompt `_meta.quota.model_usage`; context occupancy updates | Pinned source verifies prompt deltas and cache-exclusive wire input; normalize back to inclusive OpenAI input; tier and billed spend remain unknown |
| GitHub Copilot CLI | 1.0.105 | Same shared ACP path, when emitted | Credits, subscription accounting, usage availability and native fallback remain unverified |
| Kiro CLI | 2.37.0 | Same shared ACP path, when emitted | Credits, usage availability and native fallback remain unverified |

This matrix establishes a structured decoding capability, not a claim that every
pinned executable emits these fields. Missing `usage` in a prompt response produces
an unavailable observation. Present generic token usage remains partial until the runtime's
bucket inclusion and actual model identity are qualified. Pinned Claude and Codex
profiles qualify their structured quota model rows as described below, without
inventing a pricing tier or billing mode. No native-file fallback or unstructured
billing scrape is enabled without version-specific evidence.

The pinned SDK includes unstable `PromptResponse.Usage` and `UsageUpdate` fields.
Its documentation mixes turn and cumulative terminology for token counts; raw counts
are retained with conservative coverage. Session `cost` is cumulative and `used` /
`size` are context occupancy. SDK `Cost.Amount` is a binary float, so the shared ACP
adapter extracts monetary JSON lexemes before SDK conversion. The supported exact
money lexical form is nonnegative ordinary decimal notation; unsupported forms are
visibly malformed/unavailable rather than rounded. Session updates without native
sequence/precise run origin remain partial. They are retained as evidence rather
than inventing per-run allocation.

### Pinned source evidence

Offline installed image package code supplies evidence independently of model calls:

- Claude image `orkest/agentctl-claude-code:0.99.0`, package
  `/usr/local/lib/node_modules/@agentclientprotocol/claude-agent-acp/dist/acp-agent.js`:
  `sessionUsage`, `turnOutcome`, `turnQuotaMeta`, `quotaTokenCount` and the turn
  activation reset establish per-turn usage and cache-exclusive input. Quota model
  rows include subagents, internal calls and compaction; they are an alternative to
  the smaller parent-loop summary, never an additive breakdown. Restored first
  model readings use a baseline and native per-turn fallback. Runtime reset logic
  and third-party missing-counter normalization limit coverage, so reported rows
  remain partial. Native cumulative cost is emitted as `total_cost_usd` in USD.
- Codex image `orkest/agentctl-codex:2.3.0`, package
  `/usr/local/lib/node_modules/@agentclientprotocol/codex-acp/dist/index.js`:
  `toTokenCount`, `PromptTokenUsage`, `buildPromptUsage`, `buildQuotaMeta` and
  `beginPromptTokenUsage` establish prompt deltas, cache-exclusive ACP input and
  an alternative per-model summary. The profile restores inclusive OpenAI input by
  adding cache-read/write buckets exactly, leaving output/reasoning inclusion
  unchanged. `buildQuotaMeta` emits the model and token counts. It omits the
  served service tier, so the production collector leaves the estimate unavailable.
  Existing-history baseline fallback stays runtime-reported evidence.
- OpenCode image `orkest/agentctl-opencode:2.1.4`, bundled source in
  `/usr/local/lib/node_modules/@opencode/cli/bin/opencode.exe`: ACP prompt response
  derives from `usage.turn`, while session cost derives from session aggregate cost.
  The bundled cost calculator adds reasoning to output and treats cache buckets
  separately. ACP lacks a qualified per-model prompt breakdown, so no pricing
  semantics are inferred from this aggregate. Binary telemetry symbol presence
  alone does not establish runtime execution or complete source coverage.

The shared decoder prefers nonempty quota model rows over the parent summary,
validates bounded model/count data and leaves concrete qualification to each pinned
profile. Native model labels identify usage; provider is the configured provider
and must match the profile's qualified provider before billing semantics are set.
Neither model labels nor authentication imply a standard pricing tier or an API
invoice. Source evidence and live usage/continuation evidence remain distinct.

## Durability and compatibility

The optional `UsageRuntimeHost` path installs a sink before create/load, allowing
history/baseline callbacks without a prompt observer. The conversation persists to
its existing JSONL journal and synchronizes the file before returning success or
publishing. The journal sequence and envelope run stay unchanged. Terminal completion is a
journal cutoff: `eventMu` orders accepted usage before it, and observations arriving
after the cutoff or shutdown are rejected with a diagnostic without rewriting the
terminal outcome. ACP's pre-response notification watermark drains preceding
notifications before prompt completion. The feature makes no complete claim for
runtime observations arriving after its final response/cutoff. Usage observations
are accounting-only events. ACP preserves the native prompt result when its usage
sink reports a failure. A failure of the shared durable journal still follows the
existing interruption and reconciliation rules.

The platform commits raw activity, its durable cursor and the accounting job in
one transaction. Replicas claim ready jobs with PostgreSQL row locks and project
in session order. A successful claim commits its ledger, baseline and valuation
effects with job removal. Failed attempts roll back those effects. Projection has
a shorter deadline than retry bookkeeping. If cancellation breaks the transaction,
the worker records the retry after rollback, conditional on the same job and
attempt. Invalid usage or a job that exhausts retries has a safe failure reason in
the paginated run evidence. Pending and failed jobs affect cost coverage. A failed
cumulative report prevents allocation across a gap in its source stream. A failed
request delta leaves independent cumulative streams intact.

Old journal events, run checkpoints and session manifests remain readable. Usage
metadata does not enter configuration fingerprints or change runtime/model selection.
Old workers without this optional path remain usable and provide unavailable usage.
Upgrade the platform before workers to ensure new events are retained and ingested;
old platforms may advance cursors without cost accounting and cannot be assumed to
backfill that gap. Do not downgrade workers to binaries unable to restore their saved
runtime/session formats. Existing workflow-delivery mixed-version restrictions still
apply independently. Raw provider payloads, prompt text and credentials are excluded
from usage records.

## Versioned pricing

`internal/server/taskcost/pricing/catalogs` contains append-only, effective-dated
catalog versions. The initial catalog records standard GPT-4.1 and Sonnet 4.5
API rates and primary-source URLs. Its effective date is the verification date,
not an assertion that the same rates applied to earlier usage. Add new catalogs
after verifying the provider's source and inclusion/tier/cache rules; never edit
a version already referenced by persisted valuations.

Pricing uses exact rational arithmetic and renders estimates to twelve decimal
places (half away from zero); initial rate calculations terminate within that
scale. Reported values retain ordinary decimal lexemes up to 100 characters and
are never passed through binary floats. OpenAI cached input is a subset of input;
Anthropic cache read/write buckets are separate from base input. Reasoning already
included in output is never charged a second time. Unknown tiers, cache-write TTL,
models or inclusion semantics produce an unavailable estimate. The current native
collectors do not infer a standard billing tier from a subscription or model name.

Persist valuation version, exact inputs, reference, effective date and coverage
alongside the raw observation. Reads do not reprice history. Corrections use the
original rate version; an unavailable historical version must fail visibly.

## Accounting ownership and incremental ingestion

`internal/server/taskcost` owns normalization, attribution coverage, exact amount
aggregation, run projection and historical valuation decisions. PostgreSQL owns
scoped evidence reads, locks, row mapping and atomic persistence with the activity
cursor. Domain planners consume typed observations and return changed projections;
they do not depend on sqlc or PostgreSQL types.

Independent request deltas read their own revisions, projection and valuation
history. Ordinary cumulative appends read a persisted checkpoint containing the
last accepted counters and source ordering state. Unordered reports append as
partial evidence. Reports that only carry context size or utilization leave the
ordered append path available. An indexed predecessor and successor support corrections with
stable source positions and unambiguous counter history. Complex corrections,
including moved positions or conflicting native order, still replay source history
when needed for correctness. Corrections across a failed interval retain raw
activity and leave prior amounts undisturbed.

PostgreSQL maintains exact amount and evidence totals as ledger rows are added,
corrected or removed. Separate accounting and execution counters keep ledger
projection off the run lifecycle's write path. The compact task summary reads
scoped aggregate rows and the task's unresolved projection jobs. Its work grows
with the number of stage and currency groups and unresolved jobs. The task page
polls the compact summary every five seconds while totals are provisional. Visits,
runs and evidence load when opened. Visit pages use the stage-version cursor.
The original summary response still includes up to 1,000 visits by default. Its
truncation indicator is independent of evidence coverage.

A local PostgreSQL check exercised one task with 10,000 synthetic runs,
about 28,000 observations and 1,000 visits. The three compact summary queries
took about 0.9–3.8 ms each in individual plans. Across 320 repository reads
with 16 concurrent clients, the compact summary took about 25 ms at p95.
The measurements cover reads after seeding. They do not measure write throughput
or a production multi-tenant deployment. The connected fixture also exercises
aggregate updates, late corrections, coverage and restoration.

Exact-input comparisons serialize typed observations directly. They never decode
integer token counts through `float64`, including when comparing restored JSON
history. Existing raw evidence, session configuration and catalog versions retain
their formats; no migration or runtime/model change is required.

## Qualification

Deterministic fixtures must cover exact decimal decoding, absent versus zero
counts, unsupported and malformed telemetry, journal persistence/replay, unchanged
origin identity, restore without active observer, cancellation/failure, late reports,
legacy-manifest restore and a successful follow-up. Fixture telemetry is not a real
provider invoice or live runtime qualification.

For each pinned runtime, provision its executable and explicit model/provider and
credential allow-list following [testing](testing.md). Exercise first prompt,
structured evidence, cancelled/failed prompts, tool loops, compaction/subagent
scopes, restore and successful follow-up. Compare incremental ledger accounting
across platform downtime and repeated stage visits. Record supported, unsupported,
credential-blocked and unverified cases separately. Loading history alone does not
establish continuation; missing evidence never establishes a complete zero total.

### Implementation verification — 2026-12-07

- `make check` passed: architecture boundaries, Go lint/tests, generated API
  consistency, frontend lint, all 117 frontend tests, type checking and builds.
- Worker/runtime/transport/orchestration tests passed with `-race`, including
  deterministic legacy-session restore and successful follow-up coverage.
- `TestPostgresRepositoriesRuntimeUsage` passed with `-race` against PostgreSQL
  18.3. It covers concurrent replay, continued-session increments, stage reentry,
  corrections, transaction rollback, delayed ordering, conflicting native sequence
  positions, scoped reads and totals beyond 1,000 runs. SQL code was regenerated
  with the pinned `make sqlc` target.
- Task-cost Playwright tests passed on desktop and mobile Chromium. These tests
  use API fixtures; their screenshots were inspected, and they do not establish
  live runtime or backend browser integration.
- The broader `make test-postgres` suite remains failing in existing workflow
  fixtures: the ordinary-dispatch-failure assertion expects an empty diagnostic
  while the service returns `dispatch_failed`; the workflow migration round-trip
  attempts to drop `workflow_events` without removing the stage-integration table
  that references it. Both causes are present in the committed baseline.
- Live `make test-runtime-usage` was not run: runtime, executable, provider, model
  and credential allow-list settings were absent. Credentialed restoration and
  usage completeness remain unverified for this implementation.

### Remaining acceptance implementation — 2026-12-08

- `TestRuntimeUsageFixtures` runs all five pinned profiles against versioned
  synthetic ACP subprocess samples. Each profile covers normal completion, tool
  events, actual cancellation, prompt failure, malformed/missing usage, repeated
  cumulative reports, replay at load and a successful same-session follow-up.
  Claude/Codex samples include a smaller alternative parent summary; collectors
  retain the per-model rows without adding the parent counts. Generic samples
  test the decoder contract and do not claim those native binaries emit usage.
- `TestTaskCostAccountingRecovery` connects an ACP fixture to the worker journal,
  HTTP/WebSocket DTO mappings, idempotent PostgreSQL ingestion and authenticated
  task-cost APIs. Three continued runs retain separate Development → Review →
  Development visits. Each journal is consumed twice after work was accepted,
  recreating the ingestion repository between replays. Baselines, model/runtime
  pins and exact historical rate evidence survive restoration and corrections.
- The connected test also checks mixed USD/EUR/credits, separate estimates,
  unattributed amounts, unknown pre-feature history, renamed historical stages,
  another workflow with matching stage labels, bounded run pagination and actual
  Viewer/outsider/unauthenticated access through all cost routes.
- The optional browser gate renders the same recovered database values on desktop
  and mobile through production authentication, task/cost APIs and the built UI.
  Only unrelated activity/editor/resources are stubbed. Loading, zero-run empty
  and unattributed-amount states have dedicated component tests.
- The two older PostgreSQL fixture blockers recorded above were corrected: the
  dispatch test now expects `dispatch_failed`, and the historical workflow
  round-trip fixture removes its later admission-table dependency inside its
  rolled-back transaction. No production workflow or downgrade policy changed.

| Runtime | Versioned fixture scenarios above | Native usage semantics | Credentialed usage / restore / follow-up | Native compaction/subagent/cancellation completeness |
| --- | --- | --- | --- | --- |
| OpenCode 2.1.4 | Passed | Generic ACP; source evidence noted above | Not run: explicit model and credential allow-list not configured | Unverified |
| Claude Code ACP 0.99.0 | Passed | Source-qualified per-model, cache-exclusive input | Not run: executable/model/credential selection not configured | Inclusion supported by source; live completeness unverified |
| Codex ACP 2.3.0 | Passed | Source-qualified prompt deltas; inclusive input normalization | Not run: explicit model and credential allow-list not configured | Unverified |
| GitHub Copilot CLI 1.0.105 | Passed | Generic ACP fields when emitted; credits remain unverified | Not run: explicit model and credential allow-list not configured | Unverified |
| Kiro CLI 2.37.0 | Passed | Generic ACP fields when emitted | Not run: executable/model/credential selection not configured | Unverified |

The standard tier used by the connected fixture is test-only evidence. Production
profiles still leave unknown pricing tiers unavailable. This matrix does not
authorize substituting another model or treating fixture results as native/live
qualification. Issue #126 and the parent remain pending credentialed evidence or
an explicitly accepted qualification limitation.

Verification on 2026-12-08:

- `make check` passed, including required lint, generated API consistency, all
  120 frontend component tests, type checking and all builds.
- `make test-postgres` passed. The full repository/migration selection also passed
  with `go test -race ./internal/adapters/postgres -run
  'TestPostgresRepositories|TestSessionMigrations|TestExecutionProfileMigration'
  -count=1 -timeout=3m` against the dedicated PostgreSQL 18.3 test instance.
- `make test-runtime-conformance` passed, including all five usage fixture
  profiles, recovery contracts and race detection.
- `ORKEST_COST_BROWSER=1 make test-task-cost-accounting` passed against an isolated
  schema, using the freshly built frontend. Both desktop and mobile Chromium
  checks passed, followed by mixed-unit API reconciliation and historical
  valuation correction checks. Screenshots were inspected.
- `make sqlc` regenerated the query code and `git diff --check` passed. Unresolved
  session-wide evidence now propagates partial coverage to run/stage/visit
  summaries; transport-based lookups use the usage transport index.
- Live usage/recovery targets were not run because no explicit runtime/model and
  credential allow-list were configured. No fixture result closes that gap.

| Issue | Implemented evidence / remaining gate |
| --- | --- |
| #119 | Accounting contract, attribution decisions, five-runtime matrix, native source and live evidence boundaries |
| #120 | Durable journal/DTO mapping, replay origins and legacy restore/follow-up coverage |
| #121 | Versioned five-profile usage scenarios; native/live completeness remains as labeled in the matrix |
| #122 | PostgreSQL replay/concurrency/crash/reentry coverage and connected restored-session ingestion |
| #123 | Exact versioned pricing, immutable evidence and corrections after repository recreation; unknown native tiers remain unavailable |
| #124 | Authenticated summary/run/observation reads, mixed-unit reconciliation, historical labels, unknown attribution and pagination |
| #125 | Loading/empty/error/active/unattributed states, viewer restrictions, API-backed desktop/mobile cost drill-down |
| #126 | Connected deterministic recovery/API/UI gate passes; credentialed runtime qualification remains pending |

### Review-fix verification — 2026-12-13

- `make check` passed, including required lint and all 120 frontend tests. The
  workspace retains the separately excluded scheduled-job test corrections noted
  in the PR verification record.
- PostgreSQL repositories and task-cost domain tests passed with `-race` against
  the dedicated PostgreSQL instance. Row-version assertions verify that new
  request deltas and corrections leave unrelated ledger rows untouched.
- Domain regressions cover a corrected cumulative interval changing from
  9,007,199,254,740,992 to 9,007,199,254,740,993 tokens after typed JSON restoration,
  preserving its original pricing version while recalculating the exact amount.
  A 1,000-observation case verifies that an ordinary middle correction changes
  only itself and its affected successor.
- `ORKEST_COST_BROWSER=1 make test-task-cost-accounting` passed with race
  detection, including restored sessions, repeated ingestion, historical pricing
  corrections, mixed-unit API summaries and desktop/mobile Chromium.
- `make sqlc` regenerated queries. Live provider qualification remains unverified
  for the previously documented missing explicit runtime/model/credential setup.
