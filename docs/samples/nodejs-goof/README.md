# Node.js Goof evaluation sample

[All samples](../README.md) · [Bearer runbook](bearer-runbook.md) ·
[Capability inventory](../../../.zazz/evaluation/nodejs-goof-capabilities.md) ·
[Independent XSS answer key](xss-answer-key.md)

## Current report (2026-12-31, Google Gemini)

A full scan of Node.js Goof at `add14ba` with the scanner on `stage` at `986f079b0` and Google Gemini `gemini-decision-1`. These are judgments from reading the source. Nothing was run.

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 20 | 40 | 8 | 2 | 0 | 2 | 28 | 0 |

- **Answer key:** all 8 keyed positives are Vulnerable; no keyed control is a finding.
- **Changed vs 2026-12-24:** one additional Review XSS record at `routes/index.js:223-227` (`GET /edit/:id`); all Vulnerable, Exposed, and Protected records are unchanged.
- **Usage:** 23 requests, 116,175 input tokens, no failures.

## Previous report (2026-12-24, Google Gemini)

A full scan of Node.js Goof at `add14ba` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-sample-runs-20261224.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 20 | 39 | 8 | 2 | 0 | 2 | 27 | 0 |

- **Answer key:** all 8 keyed positives are Vulnerable. Two of them share one record. No keyed control is a finding.
- **Outside the key, not decided by us:** the XSS at `routes/index.js:313`, and the error page at `app.js:80`, which is Exposed and is on only in development mode, the default of Express.
- **Exposed:** also the log at `routes/index.js:71`, which writes the e-mail address of the user.
- The two escaped outputs in `views/edit.ejs` are keyed safe and stay in Review.
- **Usage:** 23 requests, 114,702 input tokens, no failures. 17 records were not sent to the model.

## Previous report (2026-11-21, gpt-6-luna)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the prototype pollution scanner
(`6006eaa`, [results](../../../.zazz/evaluation/pollution-write-shapes-results.md#ac8-live-judgment)). The reference checkout stayed clean. These are static source judgments, not
runtime exploit confirmation.

- 19 entries, 36 analysis records: **7 Vulnerable, 27 Review, 2 Protected**.
- 12 requests, 12 completed assessments, 63,118 input tokens. No provider failures. All 12 saved
  traces replay with the same request digest and outcome.
- **Answer key:** 8 of 8 expected positives found (two share one record); no keyed control is a finding.
- New: the Lodash 4.17.4 merge at `routes/index.js:360` is a Confirmed vulnerability,
  prototype pollution (CWE-1321). The command injection at `routes/index.js:174` is a Confirmed
  vulnerability.
- The two escaped outputs in `views/edit.ejs` are keyed safe and were Protected in the previous
  report. In this run the model answered that they were exposed, against the recorded encoding,
  so they are Review: not a finding and not Protected.

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/nodejs-goof/findings.json).

## Previous report (rebuilt 2026-11-19)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 19 entries, 32 analysis records: **5 Confirmed, 23 Review, 4 Protected**.
- 11 requests, 11 completed assessments, 65,120 input tokens. No provider failures. 8 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 5 of 6 expected positives found, 1 Review; no keyed control is a finding.
- The command injection at `routes/index.js:174` is Review: the model found the bypass of the `/\!\[alt text\]\((http.*)\s\".*/` guard but did not cite the offered chain, and a guarded path needs a cited bypass (D-8).

## Previous report (rebuilt 2026-11-15)

[HTML](https://zazzcode.github.io/zazzles/nodejs-goof/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json)

All analyzers were run at pinned revision `add14ba59e98` with OpenAI `gpt-6-luna`, including
standalone input validation and upload/URL acquisition. The target remained clean. These are static
source judgments.

- **Records:** 31. **Judged:** 31, in 31 requests (134,978 input tokens).
- **Outcomes among judged records:** 5 confirmed vulnerabilities, 0 poor practice, 4 protected, 0 not applicable, 22 inconclusive (Review).
- **Unassessed records shown:** 0; provider/decoder failures: 0.
- **Zip Slip:** uploaded archive extraction at `routes/index.js:270` stays under the verified adm-zip contract.

Sections below this one describe earlier published snapshots; where their counts differ, this section is current.

Added 2026-11-01 from [Snyk Labs Node.js Goof](https://github.com/snyk-labs/nodejs-goof),
package version `1.0.1`, revision `add14ba59e98240d9e00a235dd7d42cd61ae9912`.
The local reference checkout is `<DEV_ROOT>/nodejs-goof`; see the
[workspace convention](../../../.zazz/docs/zazzles-agent-orientation.md#portable-workspace-and-dev_root).
The checkout was clean when inspected. Its README, package manifest, route registrations,
handlers and templates supplied the initial case inventory.



## Prototype pollution source key

`GOOF-PP-01` expects one prototype-write candidate at `routes/index.js:360` on the pinned sample.
The request message supplies the keys to a Lodash merge and the lockfile resolves Lodash to
`4.17.4`. The offline candidate carries a complete raw path. The published judged counts above
predate this analyzer. [Offline verification](../../../.zazz/evaluation/prototype-pollution-results.md).

## Command-injection acceptance scan (2026-11-07)

The report linked above is now a full source-transmitting scan with OpenAI Decisions `gpt-6-luna` at scanner
revision `6f5cb711fe06…` (no family filter; the target stayed clean at pin `add14ba59e98…`). It has 19 entries
and 34 records. The original full pass used
34 provider requests (255,630 input tokens). **Command injection:** `POST /create` → `routes/index.js:174` `exec('identify ' + url)`, where `url` is the capture group of a regex over `req.body.content`, is a completed, gated `confirmed_vulnerability` (shell syntax, CWE-78).
Observation-only and unsupported records remain visible and unassessed; no application is declared safe and no
runtime exploitation is claimed. See the [acceptance results](../../../.zazz/evaluation/command-injection-results.md)
and [metadata](metadata.json). Earlier sections below describe previous published snapshots and are superseded by the counts here.

A later scoped NoSQL follow-up established the unmodified Express URL ID and default ObjectId casting
for `GET /destroy/:id` and `POST /update/:id`. Two fresh Luna judgments (24,847 input tokens) marked
those injection claims Protected; the other 32 judgments replayed exactly, including the confirmed
command case. The current report has **4 Findings, 27 Review and 3 Protected** records. This was not
a new full paid scan. Protection of ID lookup does not establish authorization or ownership checks.

## Previous published report

[HTML](https://zazzcode.github.io/zazzles/nodejs-goof/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json)

The current source scan has **19 route entries and 33 use records** across XSS, input validation,
Mongoose NoSQL and logging. It includes the mounted `/users` routes. Two records are Findings
(reflected login XSS, now a source-complete static Luna judgment; stored todo Markdown output,
orange construction finding). Twenty-nine are Review and two are Protected: the edit template's
escaped todo-content text and quoted attribute. Account-details fields remain Review because the
whole request object also controls rendering options. No route or application is declared safe.

Five explicitly approved `gpt-6-luna` decisions are saved with raw request/response bodies and scored
answers in the [decision evaluation](decisions/20261101-five-case-01/README.md). Other uses are
unassessed. The [independent answer key](xss-answer-key.md) defines expected source properties;
model answers never replace it. No target runtime/exploit or remediation was performed.

## Initial comparator baseline

The [pre-XSS comparison](../../../.zazz/evaluation/nodejs-goof-results.md) and
[Bearer summary](bearer/20261101-goof-baseline-02/SUMMARY.md) retain the historical 43 findings / 12
rules, including the false XSS record at fixed script creation. The initial zazzles evidence scan
had zero routes/uses because CommonJS was unsupported. Historical per-increment reports are
snapshots; earlier account-details protection labels were superseded by the current Review status.

## Saved results

Curated Bearer runs belong under `docs/samples/nodejs-goof/bearer/<run-id>/`.
Each run MUST contain these files before being listed here as a completed baseline:

| File | Purpose |
|---|---|
| `bearer-nodejs-goof.json` | Unmodified Bearer findings, grouped by severity |
| `bearer-nodejs-goof.log` | Debug diagnostics, including worker/file failures |
| `bearer-nodejs-goof.execution.json` | Exact command, duration, exit status and validity |
| `metadata.json` | Tool/rules/target identities, binary hash and environment policy |
| `nodejs-goof.scope.json` | Included source paths and SHA256 hashes, exclusions and revision |
| `bearer-version.txt`, `bearer-scan-help.txt` | Inspected binary version and supported flags |
| `SUMMARY.md` | Reviewed rule/severity totals, case matches, omissions and limitations |

The sample directory is published by the repository's sample Pages workflow. Review logs and
metadata before copying them here. Do not retain or publish Goof source snapshots: the runbook
deletes its temporary snapshot after the scan. Raw run output and machine-local paths stay in
`<DEV_ROOT>/zazzcode/zazzles/_test-findings/`. Preserve raw diagnostics there if a public log needs redaction and record
the redaction in `SUMMARY.md`. Include the upstream Apache-2.0 license when publishing source
excerpts. Do not overwrite prior runs or create empty findings as a substitute for a pending run.

Zazzles `findings.json`, HTML and SARIF reports are separate artifacts under `zazzles/<run-id>/`. The sample refresh script handles all three current zazzles reports; it does not ingest Bearer JSON.
