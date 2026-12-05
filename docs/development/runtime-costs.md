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
  semantic observations and corrections. A native monotonic `sourceSequence`, when
  available, permits ordered cumulative accounting. Local receive order is not
  evidence of native ordering.

Cumulative baselines belong to native session/source/scope/epoch across runs.
`baselineKnown` is evidence that the source started at a verified zero, not a
permission to treat missing history as zero. A restored pre-feature session has
an unknown initial baseline. Preserve its first observation as baseline evidence
without allocating its historical total to the next run. Counter decreases, resets,
corrections, ordering gaps and ambiguous scopes require explicit conservative
handling; never use an unconditional `max(current-previous, 0)` rule.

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

## Runtime capability inventory

Pins come from `internal/contracts/runtimecatalog/versions.json`; SDK version is
`github.com/coder/acp-go-sdk v0.13.5`. Pin changes require separate compatibility
review; collecting usage does not authorize upgrading or switching models.

| Runtime | Pin | Structured collection path | Qualification boundary |
| --- | --- | --- | --- |
| OpenCode | opencode v2.1.4 | Shared ACP prompt-response usage and session usage updates, when emitted | Native token inclusion, actual model identity, cancellation completeness and subagent inclusion remain unverified |
| Claude Code ACP | 0.99.0 | Same shared ACP path, when emitted | Subscription/API billing distinction, token inclusion and native fallback remain unverified |
| Codex ACP | 2.3.0 | Same shared ACP path, when emitted | Subscription/API billing distinction, token inclusion and native fallback remain unverified |
| GitHub Copilot CLI | 1.0.105 | Same shared ACP path, when emitted | Credits, subscription accounting, usage availability and native fallback remain unverified |
| Kiro CLI | 2.37.0 | Same shared ACP path, when emitted | Credits, usage availability and native fallback remain unverified |

This matrix establishes a structured decoding capability, not a claim that every
pinned executable emits these fields. Missing `usage` in a prompt response produces
an unavailable observation. Present token usage remains partial until the runtime's
bucket inclusion and actual model identity are qualified. No native-file fallback
or unstructured billing scrape is enabled without version-specific evidence.

The pinned SDK includes unstable `PromptResponse.Usage` and `UsageUpdate` fields.
Its documentation mixes turn and cumulative terminology for token counts; raw counts
are retained with conservative coverage. Session `cost` is cumulative and `used` /
`size` are context occupancy. SDK `Cost.Amount` is a binary float, so the shared ACP
adapter extracts monetary JSON lexemes before SDK conversion. The supported exact
money lexical form is nonnegative ordinary decimal notation; unsupported forms are
visibly malformed/unavailable rather than rounded. Session updates without native
sequence/precise run origin remain partial. They are retained as evidence rather
than inventing per-run allocation.

## Durability and compatibility

The optional `UsageRuntimeHost` path installs a sink before create/load, allowing
history/baseline callbacks without a prompt observer. The conversation persists to
its existing JSONL journal and synchronizes the file before returning success or
publishing. The journal sequence and envelope run stay unchanged. Usage observations
are accounting-only events and do not alter run lifecycle or recovery eligibility.
The platform must atomically ingest evidence/accounting effects with its durable
activity cursor before acknowledging consumption.

Old journal events, run checkpoints and session manifests remain readable. Usage
metadata does not enter configuration fingerprints or change runtime/model selection.
Old workers without this optional path remain usable and provide unavailable usage.
Upgrade the platform before workers to ensure new events are retained and ingested;
old platforms may advance cursors without cost accounting and cannot be assumed to
backfill that gap. Do not downgrade workers to binaries unable to restore their saved
runtime/session formats. Existing workflow-delivery mixed-version restrictions still
apply independently. Raw provider payloads, prompt text and credentials are excluded
from usage records.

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
