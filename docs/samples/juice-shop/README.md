# OWASP Juice Shop sample

[Project home](https://github.com/juice-shop/juice-shop) · [Dependency Audit report for the lockfile-bearing Juice Shop revision](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html)

[All samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [JSON](findings.json) ·
[SARIF](findings.sarif) · [Provenance](metadata.json) ·
[Results](../../../.zazz/evaluation/fix-juiceshop-gaps-results.md) ·
[Scanner comparison](../../scan/scanner-comparison.md#owasp-juice-shop)

**Other scanners, 2026-12-22:** [Semgrep CE](semgrep/20261222-wide-rules-01/results.json) ·
[OpenGrep](opengrep/20261222-wide-rules-01/results.json) ·
[Bearer](bearer/20261222-extended-rules-01/results.json) ·
[CodeQL, out of the box](codeql/20261222-security-extended-01/results.json) ·
[CodeQL, tuned](codeql/20261222-tuned-01/results.json) ·
[what they found](../../scan/scanner-comparison.md#runs-of-2026-12-22)

## Current report (2026-12-31, Google Gemini)

A full scan of [Juice Shop](https://github.com/juice-shop/juice-shop) at `f189f52` with the scanner on `stage` at `986f079b0` and Google Gemini `gemini-decision-1`. These are judgments from reading the source. Nothing was run.

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 231 | 381 | 50 | 5 | 2 | 5 | 312 | 7 |

- **Answer key:** 44 of 75 known vulnerabilities detected, with **4 false positives** (down from 5 on 2026-12-23: `lib/utils.ts:117` moved from Vulnerable to Review because caller control is not established).
- **Added Review records:** two unresolvable XSS records in `routes/dataErasure.ts:107-118` and `:123-126` (not sent to the model).
- **Usage:** 96 requests, 469,747 input tokens, no failures.

## Previous report (2026-12-23, Google Gemini)

A full scan of [Juice Shop](https://github.com/juice-shop/juice-shop) at `f189f52` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-runs-20261223.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 231 | 379 | 51 | 5 | 2 | 5 | 309 | 7 |

- **Answer key:** 44 of 75 known vulnerabilities detected, with 5 false positives. Only a Vulnerable or Exposed record counts. The earlier reports counted `JS-CODE-02`, a Poor practice, and so had 45. [Every false positive](../../../.zazz/evaluation/code-scan-runs-20261223.md#every-false-positive)
- **Exposed:** the log at `server.ts:366`, the metrics at `routes/metrics.ts:92` (two entries), `server.ts:710`, and the photo wall at `routes/memory.ts:25`, which the earlier report had as Vulnerable.
- Records in Review are not findings: Code Scan did not decide them.
- **Shared code and middleware:** 8 cards with 16 places in functions that two or more entries reach.
- **Usage:** 96 requests, 470,359 input tokens, no failures. 284 records were not sent to the model.

## Previous report (2026-12-03, Google Gemini)

Code Scan analyzed Juice Shop `f189f52` with scanner `8034c7c1`. The report combines
fresh Gemini decisions for insecure configuration and information exposure with exact replay
of the other provider judgments. It shows **347 records** across 193 entries.

| View | Vulnerable | Poor practice | Protected | Not applicable | Review |
| --- | ---: | ---: | ---: | ---: | ---: |
| Raw JSON records | 51 | 1 | 5 | 5 | 285 |
| Problems on the HTML page | 40 | 1 | 5 | 5 | 156 |

The Protected records cover the explicit address read, address delete, and card delete,
the delivery-status NoSQL selector, and the bounded public file read. The five Not applicable
records cover two shared participation writes, two verified document inserts, and the rendered
OpenAPI document. Select **Show Not applicable results** to inspect those records in HTML.
[Result statuses](../../scan/interpreting-results.md#result-statuses)

- **Photo-wall disclosure, a Confirmed vulnerability.** The public photo-wall endpoint returns a related account
  record that includes a password digest and TOTP secret. OpenAI also confirmed it in
  a focused rerun.
- **Webhook evidence.** The 70 outbound observations carry source provenance and group
  into one Review row. One more Review row groups 42 contexts that log the configured
  URL. Its role as a credential depends on the integration's deployed configuration.
- **Answer keys.** Gemini found 41 of 41 existing positives, including one Poor practice
  record, and 45 of 75 extended cases. The photo-wall case is assessed separately.
- **Usage.** Nine fresh requests completed with 24,596 input tokens and zero failures.
  Another 74 provider decisions were replayed offline.

[Provider outcomes and source review](../../../.zazz/evaluation/fix-juiceshop-gaps-results.md#directory-and-document-reruns) · [Provenance](metadata.json)

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/juice-shop/findings.json).

## Previous report (2026-11-27, Google Gemini, owner references and listed-directory references)

A full scan of revision `f189f52` with scanner `docs-cleanup` at `fdde6a7`
([detection generalization 22](../../../.zazz/specifications/scan/detection-generalization/22-owner-reference-fields.md) and
[23](../../../.zazz/specifications/scan/detection-generalization/23-listed-directory-references.md)) and Google Gemini
`gemini-decision-1` produced 305 records across 194 entries. The report presents **54 Confirmed, 1 practice finding,
6 Protected and 244 Review**. [Results](../../../.zazz/evaluation/detection-generalization-results/23.md#juice-shop-full-scan)

- **What changed:** the `/support/logs` listing (`JS-CONF-03`) now carries the places the source writes or serves files
  in `logs` (the access-log stream, its audit file and the log-file route) and is Confirmed. No other record changed
  outcome against the previous report.
- **Answer key:** all 41 positives of Code Scan's own key are found: 40 Confirmed and `JS-CODE-02` as a practice
  finding. Of the comparison's extended 75 rows this report finds 45, as `gpt-6-luna` does.
- **False positives:** the same three locations (`server.ts:294`, `routes/fileServer.ts:32`, `server.ts:307`).
- **Usage:** 84 completed assessments, 409,018 input tokens, zero failures.

## Previous report (2026-11-27, Google Gemini, owner references)

A full scan of revision `f189f52` with scanner `docs-cleanup` at `d1099f8`
([detection generalization 22](../../../.zazz/specifications/scan/detection-generalization/22-owner-reference-fields.md)) and Google Gemini `gemini-decision-1` produced 305 records across 194 entries. The report presents
**53 Confirmed, 1 practice finding, 6 Protected and 245 Review**. [Results](../../../.zazz/evaluation/detection-generalization-results/22.md#ac7-juice-shop-acceptance)

- **What changed:** the census now marks `UserId` as the foreign key of a `belongsTo(UserModel)` association
  (`owner_reference`). The four mass-assignment rows the previous Gemini report left in Review (`JS-MASS-02` to `05`)
  are Confirmed at 0.94 to 0.96. The three routes whose middleware sets `UserId` from the token stay non-findings. No
  other record changed outcome.
- **Answer key:** 40 of the 41 positives of Code Scan's own key are found: 39 Confirmed and `JS-CODE-02` as a practice
  finding. Only the `/support/logs` listing (`JS-CONF-03`) stays in Review. Of the comparison's extended 75 rows this
  report finds 44, against 45 for `gpt-6-luna`.
- **False positives:** the same three locations as the previous Gemini report (`server.ts:294`,
  `routes/fileServer.ts:32`, `server.ts:307`).
- **Usage:** 84 completed assessments, 407,054 input tokens, zero failures.

## Previous report (2026-11-27, Google Gemini, before owner references)

A full scan of revision `f189f52` with scanner `81d4731` (`stage` through PR #56) and Google
Gemini `gemini-decision-1` produced 305 records across 194 entries. The report presents
**49 Confirmed, 1 practice finding, 6 Protected and 249 Review**. These are static source
judgments, not runtime exploit confirmation. [Run record](../../../.zazz/evaluation/gemini-sample-runs-20261127.md#owasp-juice-shop)

- **Answer key:** 36 of the 41 positives of Code Scan's own key are found: 35 Confirmed and the
  `b2bOrder` code execution (`JS-CODE-02`) as a practice finding. Sensitive logging (`JS-LOG-01`)
  and the profile-image SSRF (`JS-SSRF-01`), practice findings in the previous report, are now
  Confirmed. Five rows stay in Review: the `/support/logs` directory listing (`JS-CONF-03`,
  `server.ts:302`, weakness left unknown) and the four mass-assignment rows of the generated
  `server.ts:529` routes (`JS-MASS-02` to `05`). Of the comparison's extended 75-row key this
  report finds 40 ([scanner comparison](../../../.zazz/evaluation/scanner-comparison.md#owasp-juice-shop)).
- **False positives:** three locations. The `.well-known` listing (`server.ts:294`) is still
  Confirmed. The null-byte file read (`routes/fileServer.ts:32`) is now a Confirmed path
  traversal, although the owner's decision of 2026-11-24 is that it cannot leave its directory.
  The Swagger UI at `server.ts:307` is reported as information exposure; it serves the published
  B2B API description. Liking another user's review (`routes/likeProductReviews.ts:35`, `:50`) is
  no longer a finding, and the `orderHistory.ts:36` NoSQL record is in Review.
- **Not covered:** the committed signing key (`lib/insecurity.ts:21`). No analyzer covers secrets.
- **Usage:** 84 completed assessments, 406,475 input tokens, zero failures. 221 records were not
  sent to the model; they stay in Review or carry a model-free result.

The report is the canonical JSON the scanner wrote to standard output in that run, with the root
replaced by the public sample label.

## Previous report (2026-11-24, gpt-6-luna)

A full scan of revision `f189f52` with scanner `3318e27` (PR #50) and OpenAI `gpt-6-luna` produced
305 records across 194 entries. The report presents **51 Confirmed, 3 practice findings,
3 Protected and 248 Review**. These are static source judgments, not runtime exploit confirmation.

- **Answer key:** all 41 positives of Code Scan's own key are found. The comparison's extended
  Juice Shop key has 75 rows, of which this report finds 45
  ([what it misses](../../../.zazz/evaluation/scanner-comparison.md#what-code-scan-misses)). 38 are Confirmed and 3 are practice findings:
  sensitive logging (`JS-LOG-01`), the profile-image SSRF (`JS-SSRF-01`) and the `b2bOrder` code
  execution (`JS-CODE-02`).
- **False positives:** four locations in the
  [source review](../../../.zazz/evaluation/scanner-false-positives.json) of 2026-11-25: liking
  another user's review (`routes/likeProductReviews.ts:35` and `:50`), the `.well-known` listing
  (`server.ts:294`), and a NoSQL finding whose value is always a string (`routes/orderHistory.ts:36`).
- **New since the previous report:** insecure configuration, information exposure, weak password
  hashing, account enumeration, mass assignment, missing authorization, and path, code and SSRF
  cases that were in Review or had no record.
- **Not covered:** the committed signing key (`lib/insecurity.ts:21`). No analyzer covers secrets.
- **Usage:** 84 requests, 381,728 input tokens, zero failures. 221 records were not sent to the
  model; they stay in Review or carry a model-free result.

The report is the canonical JSON the scanner wrote to standard output in that run, with the root
replaced by the public sample label. Later fixes on PR #50 left the offline Juice Shop report
byte-identical, so its requests are unchanged.

## Previous report (rebuilt 2026-11-19)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 175 entries, 251 analysis records: **23 Confirmed, 227 Review, 0 Protected, 1 practice**.
- 28 requests, 28 completed assessments, 211,937 input tokens. No provider failures. 34 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 15 of 15 expected positives found; no keyed control is a finding.
- New Confirmed records outside the key match known challenge routes (`$where` NoSQL in `trackOrder.ts` and `showProductReviews.ts`, review update/like routes, the `redirect.ts` allowlist, the `dataErasure.ts` layout). They are not source-reviewed here.

## Previous report (rebuilt 2026-11-15)

[HTML](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json)

All analyzers were run at pinned revision `f189f521266f` with OpenAI `gpt-6-luna`. Express middleware
stages, URL and upload inputs, and Node `http`/`https` SSRF are included. The target remained clean.
These are static source judgments.

- **Records:** 246. **Judged:** 153, in 153 requests (758,312 input tokens).
- **Outcomes among judged records:** 22 confirmed vulnerabilities, 1 poor practice, 0 protected, 0 not applicable, 130 inconclusive (Review).
- **Unassessed records shown:** 93; provider/decoder failures: 0.
- **Notable:** middleware-chain and URL/upload acquisition expand validation and XSS coverage (for example dataErasure). Multipart `uploadToMemory.single('file')` remains unresolved. The large NoSQL request at `order.ts:164` is still assessed with shared input facts.

Sections below this one describe earlier published snapshots; where their counts differ, this section is current.

## Command-injection acceptance scan (2026-11-07)

The report linked above is now a full source-transmitting scan with OpenAI Decisions `gpt-6-luna` at scanner
revision `6f5cb711fe06…` (no family filter; the target stayed clean at pin `f189f521266f…`). It has 167 entries
and 208 records: 10 Findings, 198 Review and 0 Protected, from
117 provider requests (926,572 input tokens). No direct command-injection positive is expected or reported: the source-reviewed boundaries (profile SSTI, b2bOrder `vm`/notevil RCE, the build-time `npm root -g` constant) produced no command record, and they are not reported as Protected ([review](../../../.zazz/evaluation/juice-shop/command-injection-review.md)).
Observation-only and unsupported records remain visible and unassessed; no application is declared safe and no
runtime exploitation is claimed. See the [acceptance results](../../../.zazz/evaluation/command-injection-results.md)
and [metadata](metadata.json). Earlier sections below describe previous published snapshots and are superseded by the counts here.

## Previous published snapshot

[All samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) ·
[Source-reviewed reference](xss-answer-key.md) · [Provenance](metadata.json)

Refreshed 2026-11-01 from the [upstream application](https://github.com/juice-shop/juice-shop), revision
`f189f521266f42c6bd05884468292000cee852ed`, using the `xss-response` working sources and binary identified in metadata.
The original checkout remains unchanged. Remediation exercises use an independent copy.

The current report contains 152 server/API entries, 9 browser/client entries, and 197 use records: 7 Findings and 190 Review records. One XSS construction finding is the browser query → Angular trust bypass → search template flow. Other client/API-origin and collection/dialog links remain Review. No Protected records are asserted by this extraction snapshot.

All implemented analyzer families remain visible; this is not an XSS-only route filter. HTML has
separate Server/API and Browser/client-side sections and a Hide protected results control. The
filter changes presentation only; JSON/SARIF retain all evidence. Counts are per use, categories
overlap, and no-findings does not mean an application is safe.

This refresh is offline. Historical model judgments were not carried onto changed evidence/rules;
their earlier versions remain in Git history. No live model calls were made for this target in this
session. Source-reviewed expected properties are in the reference above, not inferred from finding
counts or comments. See the [static baseline/copy policy](../reference-policy.md).

Upstream source excerpts are attributed under the [included license](UPSTREAM-LICENSE.txt).
