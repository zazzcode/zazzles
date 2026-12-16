<a id="required-decision-model-assessment"></a>

# Decision models

[Documentation index](../README.md) · [Getting started](getting-started.md) · [Interpret results](interpreting-results.md)

Code Scan sends source evidence and closed questions to a decision model, which answers each one by
choosing from a fixed list. This page explains what a decision model does, how to choose a provider
and set credentials, how to control requests and spending, and how to read the answers. Request
size, provenance and other internals are in the [Reference](#reference) section at the end.

## What a decision model does

A decision model is a different kind of model from a chat or reasoning model. It does not write
an answer. Each request carries the evidence and a set of named questions, and each question
lists its allowed answers. The model returns one choice per question. OpenAI Decisions, Google
Gemini Decisions and TypeSafe Jev all work this way.

Because the answer is a choice label rather than generated text, a request returns as soon as the
model has decided, and its cost comes almost entirely from the input evidence. That is what makes
it practical to assess eligible candidates. The answers are also easy to check: the scanner
rejects an answer that is not on the question's list and records the assessment as failed.

The trade-off is that the model can only decide what it is asked. Zazzles turns each security
concern into closed questions: yes-or-no, or a short fixed set such as sufficient, insufficient,
uncertain and not applicable. The scanner supplies the source evidence each question needs and
does all the tracing; the model makes narrow judgments, such as whether a guard rejects untrusted
input before a query runs. Evidence validation then checks the answer against the cited source
before it can change a result. A confident answer never fills a gap in the evidence.
[Technical approach](../technical-approach.md#source-backed-analysis-with-constrained-semantic-judgment) ·
[How Code Scan decides a result](interpreting-results.md#how-a-result-is-decided)

## Credentials and local environment

Select one model for the whole scan. Every supported analyzer uses this selection:

| Scanner provider | Environment variable | Selection |
|---|---|---|
| OpenAI Decisions | `OPENAI_API_KEY` | `JUDGE_DECISION_MODEL=gpt-6-luna`, `--judge openai` |
| Google Gemini Decisions | `GEMINI_API_KEY` | `JUDGE_DECISION_MODEL=gemini-decision-1`, `--judge gemini` |
| Jev (stub-tested adapter) | `TYPESAFE_API_KEY` | Explicit catalog model in `JUDGE_DECISION_MODEL`, `--judge jev` |

Obtain a key through the selected provider's account/console. Keep it in a password manager or local
ignored `.env`, never chat, tracked files, logs, or command arguments. The tracked
[.env.sample](../../.env.sample) has empty credential fields. Preserve an existing `.env` rather than
replacing it. See [environment loading](getting-started.md#local-environment-file): zazzles reads process
environment variables and does not automatically load the file.

Use a single active `JUDGE_DECISION_MODEL` assignment, not a list. If `--judge-model` is also given,
it must match. The CLI rejects conflicting `gpt-` and `gemini-` prefixes. The Gemini adapter
accepts only `gemini-decision-1`. Other model names can pass local checks and still be rejected
by the selected provider. Without the environment setting,
explicit CLI selection still works; OpenAI defaults to `gpt-6-luna`, Gemini to `gemini-decision-1`,
and Jev requires an explicit model. Keys do not select a provider and can coexist. No `--judge`
means no model requests, even with a configured model/key.

For the primary OpenAI setup, use your OpenAI API account key as `OPENAI_API_KEY` and set
`JUDGE_DECISION_MODEL=gpt-6-luna`. Manage spending in your API account. No local pricing or
rate configuration is required to start scanning.

For Google Gemini Decisions, set `GEMINI_API_KEY` and `JUDGE_DECISION_MODEL=gemini-decision-1`,
then run with `--judge gemini`. Create the credential in [Google AI Studio](https://aistudio.google.com/api-keys).

For Jev, set `TYPESAFE_API_KEY` and an explicit model such as `JUDGE_DECISION_MODEL=jev-1.14.0`,
then run with `--judge jev`. Zazzles verifies the adapter through local stubs.
[TypeSafe console](https://console.typesafe.ai/) · [TypeSafe model catalog](https://docs.typesafe.ai/models)

To switch, edit the one model assignment and use the matching `--judge`. A subshell inherits
exported variables. Explicitly unset stale settings before loading the new configuration.
Deleting a line from `.env` leaves any previously exported value in the shell.
Never overwrite an existing `.env` to switch providers. Alternative provider-specific model
settings (`SCAN_OPENAI_MODEL`, `SCAN_GEMINI_MODEL`, `SCAN_JEV_MODEL`) must remain unset.

## Rate and spending configuration

Manage API spending and quotas in the provider account. For ordinary OpenAI Luna scans,
use `--judge openai`. Optional RPM/TPM settings pace requests.

A scan judges every finding that needs it. Family selection and evidence gates still apply.
Equivalent contexts can share a completed decision, and observations that make no request send
none. To scan less, scan one route, GraphQL resolver or entry. Each record gets at most one
[follow-up](#model-resolved-facts); discovery has its own allowance. Check the outcome for each use and the
recorded transport attempts to see what ran.

### Judged-scan reliability

A judged scan is meant to run to the end, including in CI. It stops early for only two reasons:
the decision-model account fails, or the decision model stops responding.

- **Transient failures are retried.** HTTP 408, 429, 500, 502, 503, 504 and 529, timeouts and
  dropped connections are retried up to 3 times. Each retry waits for the provider's `Retry-After`
  when it is at most 60 s, otherwise 2 s, 4 s, then 8 s. Retries pass through RPM and TPM pacing and
  count as one request. Each request can make up to four HTTP attempts.
- **Other failures affect one candidate.** A different status (such as 400 or 404), a request whose
  retries are exhausted, or an undecodable answer marks only that candidate `failed`, with the
  reason. The scan continues.
- **Account failure stops the scan.** HTTP 401, 402 or 403, or a 429 that reports exhausted quota or
  billing, stops new requests at once.
- **An outage stops the scan.** Five requests in a row that fail after their retries, with no
  success between them, stop new requests as "decision model not responding".

A stopped scan keeps every completed answer, marks the rest `not_run` with the stop reason, prints
`scan: judge stopped: <reason>` to stderr and exits 1. A scan that ran to the end exits 0, even when
some assessments are incomplete; it then prints `scan: warning: some assessments are incomplete`
and each record gives its reason. The `Decision-model limits` line reports `retries N` when any were
sent.

Optional `--judge-rpm` / `JUDGE_RPM` and `--judge-tpm` / `JUDGE_TPM` pace requests against
provider quotas. Both default to zero (disabled), and flags override environment settings.
Discovery and assessment share one rolling rate window. TPM reserves a conservative local
estimate of one input token per 3 request bytes plus 512, and raises it to the reported input usage
when that is larger; it is not a provider tokenizer. Observed requests run about 4 bytes per token,
so set `JUDGE_TPM` just under the account's TPM limit. Oversized requests stop explicitly, and waits can be canceled. With pacing disabled,
the scanner skips rate-window bookkeeping. Spending is managed in the provider console; the
scanner has no dollar budget or token-price configuration.

`--judge-concurrency N` (or `JUDGE_CONCURRENCY`, default 4) sets how many assessment requests are in flight at
once. The value must be a positive integer, and the flag overrides the environment. `1` sends one
request at a time, as earlier releases did. Concurrency changes wall clock only: request bytes,
report order, equivalent-context reuse and token cost are the same at every setting. Before any
request starts, the scanner plans every request in priority order, so the same candidates are
judged whatever the response timing. RPM and TPM pacing still apply to every
request, so a low RPM limits throughput more than concurrency does.

When the scan stops for an account failure or an outage, up to `N − 1` other requests may already
be in flight. Those requests still complete, and their answers and usage are recorded. The
`Decision-model limits` line in the report counts every attempt, including these.

## Scope a live run

Confirm the target root, entry file, selected route, and allowed source evidence before running:

```bash
(
  set -a
  . ./.env
  set +a
  ./bin/scan --analyze --json --entry server.ts \
    --route /rest/user/login --judge openai --judge-model gpt-6-luna \
    /path/to/app
)
```

For Gemini, set `JUDGE_DECISION_MODEL=gemini-decision-1` in your local environment and replace
`--judge openai --judge-model gpt-6-luna` with `--judge gemini`.

This sends bounded source evidence to the selected provider and judges every finding in the
selected scope that needs it. A failed assessment or oversized payload is retained in the report with
its reason and a stderr warning, and the scan exits 0; a setup failure before scanning can produce no report. See
[judged-scan reliability](#judged-scan-reliability) for the exit status. Optional `--checks` files specify business and protection requirements; they are
not expected model answers.

## Read outcomes separately

Model choices include sufficient, insufficient, uncertain, and not applicable for the named question.
The raw answers, execution state, and evidence completeness are retained. A supported potential
vulnerability alone remains Review in current presentation. Existing deterministic poor-practice
findings do not disappear because the model was not run or could not establish exploitability.

For authentication/permissions, verify the selected account and key locally without printing it.
For quota/rate failures, inspect that provider's account limits. For an exit-1 JSON report, read the
assessment reason rather than treating it as an empty or protected scan. Saved HTML/SARIF exports
need neither credentials nor another model call.

## Core security judgment

Decision-model assessment is required and core to Zazzles' security-assessment workflow. The scanner
builds source-backed traces and records guards for the judge. Evaluating whether the controls
enforce the required protection helps reduce false positives and preserve inconclusive cases
for review. OpenAI Luna Decisions and Google Gemini Decisions are the main providers.
The Jev adapter is verified with local stubs. A blocker closes only when the model answers a
specific scanner question and the cited evidence verifies against the request.
[Model-resolved facts](#model-resolved-facts)

Inventory, evidence extraction, deterministic practice checks, saved-report rendering and local tests
can run without an API key. Those are useful inspection/development modes; they do not complete the
model-assessed security workflow. Assessment completion remains separate from independent review
and runtime confirmation.

## Reference

### Model-bound source and request size

The model receives source-backed trace, operand, guard and invocation evidence, not application
README files or exercise answer keys. Parsed code comments and Python docstrings are masked at their
original positions in the model-facing projection; executable code, runtime strings and relevant
template content remain. Canonical local reports retain original source text and snapshot hashes.
This reduces instruction-like training prose without deleting runtime behavior.

The request builder shares overlapping source excerpts while preserving every evidence role, original
span, snapshot hash and trace/control reference. Requests that would exceed the existing 64 KiB bound
use an explicit compact column schema and shared source/gap records. This is lossless representation
compaction; it does not remove blockers or make missing coverage complete. A request that still
exceeds the bound remains unassessed. Changed projection/envelope inputs invalidate exact replay;
raw historical responses remain intact.

### Component provenance

Registered families compose scanner-owned interpretation material selected by the static analyzer
from verified source facts. Fresh schema-4 JSON reports identify the selected pack/components,
versions and digests; a selection alone does not mean a model assessment ran. Current protocols
are `sql-components-v4`, `nosql-components-v2`, `validation-components-v2`, `xss-components-v4`,
`command-components-v5`, `path-components-v3`, `ssrf-components-v2`, `code-components-v2`, `upload-components-v2`,
`redirect-components-v1`, `log-components-v2`, `deserialization-components-v1`,
`pollution-components-v1`, `exposure-components-v1`, `mass-assignment-components-v1`,
`authorization-components-v9`, `account-components-v2` and `configuration-components-v7`. A component shared by several families is
referenced per family, so a protocol change re-judges only its own family. Mandatory evidence and
consistency gates remain in Go.

Missing required material, conflicting selection or size limits prevent a model request and retain
an explicit unresolved assessment. No generic guidance fallback supplies missing protection.
Exact-request replay binds selected content/provenance as well as evidence, questions and model.
Changed requests need fresh assessment; exporting an older report preserves its historical answers
and does not assign it new component identities. See the
[technical approach](../technical-approach.md#analysis-knowledge-and-components).

### Model-resolved facts

Path, SQL, command and XSS requests can carry `resolve_*` questions about one point the scanner
could not resolve: whether a value passes through an unresolved span, whether a listed stored
write carries request data, which flow witnesses a traversal verdict, which path a command guard
bypass uses, and which one missing helper, value or middleware definition would help. Each
citation companion offers evidence chains built from the request; the scanner verifies the chosen
chain before the answer counts.

- A verified answer can move a record from Review to a finding. The finding keeps the ordinary
  status and shows a **Model-resolved** mark with provider, model, question version and cited IDs.
- A model-resolved fact never makes a record Protected unless the scanner already holds the
  coverage fact (a stored-origin key whose store is closed).
- A record whose blocker has no such question is not sent: no answer could change it. The run
  summary counts these records (`blocker_unresolvable`).
- At most one follow-up per record, for a completed Review record (`needs_evidence`) whose answer
  named one missing item. Every such record gets its follow-up, except: a record whose decision was
  shared from an equivalent context (`not_sent`), a record whose guard contract already describes the
  item (`answered_by_contract`), a record whose item the scanned snapshot does not define exactly
  once (`unresolved`), and a record left when the judge stopped (`failed`). The run summary reports
  follow-ups beside assessment requests. Reports written before 2026-12-15 may record `follow_up_cap_reached` for a
  record over the share used then.

Resolution answers are optional in the provider response: a missing or off-list answer is no
resolution and leaves the record as the family answers alone determine.

### Outbound observations

Outbound observations have no implemented security assessment. Assessing one returns `not_run` with
an explicit reason, no question version or request digest and zero model HTTP calls. Preview returns
a non-assessable error without a request body. SQL validation/construction questions cannot establish
destination security. Static `analysis_components` metadata describes observation scope only.

A requested scan with an unassessed outbound observation remains incomplete, warns on stderr and
saves its Review record. Zero-call observations consume no request slots. Use `--skip-family outbound` to exclude
that unimplemented assessment explicitly; excluded records remain Review without making the scan incomplete. Structural-only scans do not request model completion. Saved historical
generic answers, versions and statuses remain intact on export; they are not rewritten or replayed
onto new evidence. Full SSRF, exfiltration and browser-security assessment require separate contracts.

### Request granularity

The scanner normally groups applicable questions for one eligible context into one request.
A split assessment sends separate requests for its evidence groups. Primary security sinks (SQL, NoSQL, command, path,
XSS and logging) run before standalone input-validation checks, preserving order within each tier.

Within a scan, equivalent provider payloads share a completed decision after candidate and route
coordinates are normalized. Callable, sink, transfers, input controls/stages, converters, gaps,
selected components, questions and model remain part of the equivalence key. Derived siblings keep
separate candidate/entry IDs and exact request digests, record `deduplicated_from`, rerun scanner
policy independently, and have no billed usage assigned. `--trace-dir` saves a replayable exact
trace for each sibling. There is no persistent answer cache or cross-analyzer batch.

Use `--only-family deserialization` to assess CWE-502 alone, or `--skip-family outbound,xss`
to exclude families. The [analyzer families](running-scans.md#analyzer-families) list the names.
Use one flag per scan. `JUDGE_ONLY_FAMILY` and `JUDGE_SKIP_FAMILY` provide defaults. Excluded model assessments remain unrun; existing deterministic practice findings are retained,
with scope and deduplication accounting in report limitations. All analyzers use the same scan-wide
provider/model with no automatic fallback. Optional Google probability/confidence metadata never
closes static blockers.
