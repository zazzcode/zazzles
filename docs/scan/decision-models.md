<a id="required-decision-model-assessment"></a>

# Decision models

[Code Scan documentation](README.md) · [Getting started](getting-started.md) · [Running scans](running-scans.md) · [Interpreting results](interpreting-results.md)

Code Scan sends source evidence and closed questions to a decision model, which answers each one by
choosing from a fixed list. This page covers what such a model does, how to choose a provider and set its
key, how to set speed, and what happens when requests fail.

## What a decision model does

A decision model is a different kind of model from a chat or reasoning model. It does not write
an answer. Each request carries the evidence and a set of named questions, and each question
lists its allowed answers. The model returns one choice per question. OpenAI Decisions, Google
Gemini Decisions and TypeSafe Jev all work this way.

- **It is fast, and you pay mostly for the input.** The answer is a label, not generated text.
- **Its answers can be checked.** The scanner rejects an answer that is not on the list and records the
  assessment as failed.
- **It decides only what it is asked.** The scanner finds the operation, follows the values and collects
  the code. The model judges narrow points, such as whether a guard rejects untrusted input before a
  query runs. The scanner then checks the answer against the evidence before it can change a result. A
  confident answer never fills a gap in the evidence.

<a id="core-security-judgment"></a>

A complete security assessment needs a decision model. Without one, Code Scan still lists entries,
collects evidence, reports what its own rules settle, and exports saved reports. That is useful for
development and troubleshooting, and leaves the other records without an assessment.

<a id="read-outcomes-separately"></a>

[How a result is decided](interpreting-results.md#how-a-result-is-decided) ·
[What the model's answer shows](interpreting-results.md#model-answers) ·
[Why it works this way](../technical-approach.md#source-backed-analysis-with-constrained-semantic-judgment)

## Credentials and local environment

Choose one provider and one model for the whole scan:

| Provider | Key | Scan with | Model |
|---|---|---|---|
| Google Gemini Decisions (recommended) | `GEMINI_API_KEY` | `--judge gemini` | `gemini-decision-1`, the only one accepted |
| OpenAI Decisions | `OPENAI_API_KEY` | `--judge openai` | `gpt-6-luna` unless you set another |
| TypeSafe Jev | `TYPESAFE_API_KEY` | `--judge jev` | No default. Set one, such as `jev-1.14.0` |

**Why Gemini is recommended.** On 2026-12-16 both models judged the same 602 requests from 11 sample applications. They gave
the same result for five of six. Where they differed, Gemini confirmed 12 of 19 real weaknesses and OpenAI 5, and Gemini
confirmed no safe code while OpenAI confirmed 6. Gemini also called two real weaknesses Protected, OpenAI none. The guidance in this version
corrects one. The other is still not shown: a check of a file ending that a null byte gets around
([issue 274](https://github.com/zazzcode/zazzles/issues/274)). These applications were also used to develop Code Scan, and mistakes that both models make were not counted.

OpenAI stays supported. The Jev adapter was tested with local stubs only.
Get a key from the provider: [Google AI Studio](https://aistudio.google.com/api-keys) ·
[TypeSafe console](https://console.typesafe.ai/) · [TypeSafe models](https://docs.typesafe.ai/models)

**Keep the key safe.** Put it in a password manager or in your ignored `.env`, never in a chat, a tracked
file, a log or a command argument. [.env.sample](../../.env.sample) has empty fields. The scanner reads
environment variables and does not load `.env` itself
([how to load it](getting-started.md#local-environment-file)).

**Set the model** with `JUDGE_DECISION_MODEL` or `--judge-model`. If you use both, they must be equal.

- The value is one model, not a list. A `gpt-` name with Gemini, or a `gemini-` name with another
  provider, is rejected before the scan. The provider can still reject a name that passes this check.
- A key does not select a provider, and several keys can be set. Without `--judge` no request is sent.
- There is no fallback to another provider or model.
- `SCAN_OPENAI_MODEL`, `SCAN_GEMINI_MODEL` and `SCAN_JEV_MODEL` are old settings. A judged scan with one
  of them set stops with an error.

**Switch provider** by changing `JUDGE_DECISION_MODEL` and `--judge`. A line that you delete from
`.env` stays set in a shell that loaded it before: unset it. If the two do not fit, for example
`JUDGE_DECISION_MODEL=gpt-6-luna` from an older `.env.sample` and `--judge gemini`, the scan stops with
an error before it sends anything.

## Scope a live run

A judged scan sends excerpts of the source to the provider. Before you start, check the target folder, the
selection and whether this source may be sent:

```bash
(
  set -a
  . ./.env
  set +a
  ./bin/scan --analyze --judge gemini --entry server.ts --route /rest/user/login \
    --output-dir "$HOME/zazzles-findings" /path/to/app
)
```

Every finding in the selection is judged. To scan less, scan one route, GraphQL resolver or entry
([choose what to scan](running-scans.md#common-entry-selection-and-tagged-checks)).

<a id="model-bound-source-and-request-size"></a>

**What is sent.** The code of the operation, the path of the values, the guards and the code around
them, in requests of at most 64 KiB. Comments and Python docstrings are blanked out, so text in them
cannot act as an instruction. Code, text values in it and template content are sent. README files of
the application are not. The local report keeps the original source. [What is left out of a large
request](interpreting-results.md#request-size-and-omitted-evidence)

`--trace-dir` saves each exact request and response as a file. These files contain the source that
was sent, so protect them like the source.

## Rate and spending configuration

Set a spending limit in your account at the provider. The scanner has no money budget and knows no prices.

You can scan without any of these settings. A flag wins over the variable.

| Flag | Variable | Default | Effect |
|---|---|---|---|
| `--judge-concurrency` | `JUDGE_CONCURRENCY` | 4 | Requests at the same time. `1` sends one after the other |
| `--judge-rpm` | `JUDGE_RPM` | 0, off | Requests per minute |
| `--judge-tpm` | `JUDGE_TPM` | 0, off | Estimated input tokens per minute |

- **They change how long a scan takes, not what is judged or what it costs.** One exception: a
  `JUDGE_TPM` below the estimate of a request leaves that request unsent. The order of the report and
  the requests are the same at every concurrency.
- **Set RPM and TPM just under the limits of your account.** One window of a minute is shared by all
  requests, with retries and discovery. A low RPM slows a scan more than concurrency can speed it
  up.
- **The token estimate is the request's bytes divided by 3, plus 512.** It is raised to the reported
  number when that is larger. Measured requests have about 4 bytes per token, so the estimate is on
  the safe side. A request whose estimate is over `JUDGE_TPM` is never sent, and its record stays
  without an assessment.

<a id="request-granularity"></a>

**How many requests a scan sends.** Usually one for each record that an answer can settle.

- Equal records under several entries share one answer. Each keeps its own result and names the origin in
  `deduplicated_from`. Nothing is kept for the next scan.
- A large XSS record can need several requests.
- A record gets at most one follow-up, when the answer named one missing definition that the source
  defines exactly once.
- A record whose result no answer can change is not sent, and neither are outbound observations. The
  record gives the reason, such as `blocker_unresolvable`.
- Route discovery has its own limit, `--discovery-limit`.

Records about SQL, commands, paths and other operations are judged before standalone input validation.
The `Decision-model limits` line of the report counts every attempt and retry.

### Judged-scan reliability

A judged scan is meant to run to the end, including in CI. It stops early for only two reasons:
the decision-model account fails, or the decision model stops responding.

- **Transient failures are retried.** HTTP 408, 429, 500, 502, 503, 504 and 529, timeouts and
  dropped connections are retried up to 3 times. Each retry waits for the provider's `Retry-After`
  when it is at most 60 s, otherwise 2 s, 4 s, then 8 s. Retries pass through RPM and TPM pacing.
- **Other failures affect one candidate.** A different status (such as 400 or 404), a request whose
  retries are exhausted, or an undecodable answer marks only that candidate `failed`, with the
  reason. The scan continues.
- **Account failure stops the scan.** HTTP 401, 402 or 403, or a 429 that reports exhausted quota or
  billing, stops new requests at once. Check the selected account and its key, without printing the
  key, and its limits.
- **An outage stops the scan.** Five requests in a row that fail after their retries, with no
  success between them, stop new requests as "decision model not responding".

A stopped scan keeps every completed answer and marks each record it did not send `not_run`. The
reason of such a record names the stop, for example `not sent: the scan stopped after decision model
account or credentials rejected (judge HTTP 401)`. Stopping does not make a scan a limited test run,
and no output shows a limited-run notice because of it. The scan prints
`scan: judge stopped: <reason>` to stderr and exits 1. Requests that were already sent still finish
and are recorded. A scan that ran to the end exits 0, even when some assessments are incomplete; it
then prints `scan: warning: some assessments are incomplete` and each record gives its reason.

## Reference

### Component provenance

The scanner chooses the questions and the guidance for each record from the facts in the source. A
report names the chosen parts with version and digest in `analysis_components`. They can be present
without an assessment. When a needed part is missing or does not fit, no request is sent and the
record stays open.

A changed question, guidance, evidence or model needs a new answer. Exporting an old report keeps
its old answers. [Question versions of each
family](../../.zazz/architecture/analysis-packs.md#current-implementation-status) ·
[Replay](../../.zazz/architecture/trace-judgment.md#replay)
