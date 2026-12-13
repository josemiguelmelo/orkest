# Task runtime usage and costs

Open a task to inspect its **Runtime usage and cost** panel. It shows known amounts
by starting workflow stage, individual stage visit, and run. Expand run details
for runtime/provider/model, token categories and the observations behind a value.
The panel refreshes while work proceeds and requires the same workspace read
permission as the task. Viewing costs never starts work.

A run keeps its starting stage even if you move the task while it is running.
Development → Review → Development therefore retains two Development visits.
Prompts queued within a run retain that run's starting stage. A new run can reuse
the same conversation while capturing its new starting stage.

## Reading the amounts

- **Runtime reported:** an amount emitted by the runtime. It is not reconciled to
  a provider invoice and may cover only part of the task.
- **API-equivalent estimate:** a calculation from qualified billable token
  categories and a versioned rate catalog. It does not establish an additional
  subscription charge. It is an alternative to reported amounts for the same
  usage; do not add the two views.
- Currency amounts and nonmonetary credits are displayed separately. No currency
  conversion is performed. Decimal values retain their original precision.
- **Partial coverage:** some evidence is missing, ambiguous or unsupported. The
  displayed known amount is not a complete task bill.
- **Usage unavailable:** the runtime did not expose usable evidence. Missing cost
  is never shown as zero. An explicit observed zero can be displayed as zero.
- **In progress / provisional:** more observations can arrive or be corrected.
  This status is independent of whether existing coverage is partial.

Failed, cancelled and interrupted runs retain observed usage. Continued sessions
use incremental accounting; replay does not count the same observation again.
Reports with uncertain run attribution appear as unattributed when an amount can
be established. Historical runs without reliable evidence remain unknown rather
than being assigned today's stage.

Expand a stage to page through its visits. Task and stage totals include all
known runs. Run evidence displays a safe status when accounting for a reading
fails. For unordered cumulative readings, it displays the native session total
alongside the available run evidence. Summary responses use a consistent
database snapshot. Separate reads during active work can show newer observations.

## Supported evidence and estimates

The [runtime capability inventory](../development/runtime-costs.md) distinguishes
structured decoding, source-qualified semantics and live qualification. Support
varies by runtime and native adapter version. Context-window occupancy is not
billable token usage. A runtime may expose tokens while its monetary cost remains
unavailable, especially for subscription-backed execution.

The estimate catalog covers standard OpenAI GPT-4.1 and Anthropic Claude Sonnet 4.5
API rules. The production collectors currently leave the served pricing tier
unknown, so the task page displays observed usage and available runtime-reported
amounts. The versioned estimate path is exercised with synthetic evidence.
Estimates require qualified provider, model, tier and token categories, including
cache-write TTL and context limits where applicable.

Infrastructure costs, budgets, invoice reconciliation, exports and workspace-wide
dashboards are outside this feature.
