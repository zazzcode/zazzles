# OSS OopsSec Store sample

[All samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/oss-oopssec-store/findings.html) · [JSON](findings.json) ·
[SARIF](findings.sarif) · [Provenance](metadata.json) ·
[Detection guide](../../../.zazz/evaluation/oss-oopssec-store-detection-guide.md)

**Other scanners, 2026-12-22:** [Semgrep CE](semgrep/20261222-wide-rules-01/results.json) ·
[OpenGrep](opengrep/20261222-wide-rules-01/results.json) ·
[Bearer](bearer/20261222-extended-rules-01/results.json) ·
[CodeQL, out of the box](codeql/20261222-security-extended-01/results.json) ·
[CodeQL, tuned](codeql/20261222-tuned-01/results.json) ·
[what they found](../../scan/scanner-comparison.md#runs-of-2026-12-22)

## Current report (2026-12-31, Google Gemini)

A full scan of [kOaDT/oss-oopssec-store](https://github.com/kOaDT/oss-oopssec-store) at `2d530ef` with the scanner on `stage` at `986f079b0` and Google Gemini
`gemini-decision-1` (identical record/outcome counts and accuracy to the 2026-12-23 `676776b3d` baseline). These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-runs-20261223.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 133 | 131 | 23 | 2 | 0 | 0 | 106 | 0 |

- **Answer key:** 13 of 13 known vulnerabilities detected, with 1 false positive. Only a Vulnerable or Exposed record counts. [Every false positive](../../../.zazz/evaluation/code-scan-runs-20261223.md#every-false-positive)
- **Exposed:** the logs at `app/api/auth/login/route.ts:16` and `app/api/gift-cards/route.ts:74`.
- Records in Review are not findings: Code Scan did not decide them.
- **Shared code and middleware:** 6 cards with 10 places in functions that two or more entries reach.
- **Usage:** 30 requests, 211,914 input tokens, no failures. 100 records were not sent to the model.

## Previous report (2026-11-27, Google Gemini)

A full scan of [kOaDT/oss-oopssec-store](https://github.com/kOaDT/oss-oopssec-store) at
`2d530ef` with scanner `81d4731` (`stage` through PR #56) and Google Gemini `gemini-decision-1`.
The reference checkout stayed clean. These are static source judgments, not runtime exploit
confirmation. [Run record](../../../.zazz/evaluation/gemini-sample-runs-20261127.md#oss-oopssec-store)

- 131 entries, 128 analysis records: **25 Vulnerable, 103 Review, 0 Protected**.
- **Answer key:** 13 of 13 expected positives are Confirmed vulnerability records; no keyed control is a finding.
- The findings sit at the same 19 locations as the previous report. Its two Poor practice records
  are now Confirmed vulnerability records. The open-redirect, SSRF, SQL and client-XSS records of
  that status outside the key were not source-reviewed for this report.
- **Usage:** 29 completed assessments, 185,844 input tokens, zero failures. 99 records were not
  sent: 87 validation records whose policy gate lacks evidence, 9 outbound observations and 3
  records whose blocker has no question the model could answer.

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/oss-oopssec-store/findings.json).

## Previous report (rebuilt 2026-11-19, gpt-6-luna)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 131 entries, 128 analysis records: **23 Confirmed, 105 Review, 0 Protected**.
- 27 requests, 29 completed assessments (2 shared by equivalent entry contexts), 184,464 input tokens. No provider failures. 3 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 13 of 13 expected positives found; no keyed control is a finding.
- Additional Confirmed records from the open-redirect, SSRF, SQL and client-XSS analyzers are outside the key and were not source-reviewed for this report.

## Previous report (published 2026-11-16)

Fresh full static analysis of [kOaDT/oss-oopssec-store](https://github.com/kOaDT/oss-oopssec-store)
at `2d530ef3c0e668022c93fd2c03b52eef4691a6c3` (v2.25.0), a Next.js 15 App Router app
with Prisma, better-sqlite3, pino and zod. The reference checkout stayed clean during evaluation.

- 129 entries, 116 analysis records: **15 Confirmed, 101 Review, 0 Protected**.
  HTML displays 99 Review rows because two outbound observations are grouped into related records;
  canonical JSON retains all 116 records.
- 107 completed OpenAI `gpt-6-luna` assessments: 15 Confirmed and 92 inconclusive.
  All implemented analyzers were included, including standalone input validation (466,404 input tokens).
- 9 observation-only outbound records remain unassessed. No provider failures. 29 separate practice observations.

Every required positive in the supported answer key is Confirmed: four SQL cases (including both
better-sqlite3 operations), file reads/listing, screenshot SSRF, password and gift-card recipient-email
logging, and four client XSS cases. Counts are per operation, so 13 required answer-key cases yield
15 Confirmed records. The gift-card logging case is the owner-added `OOPS-LOG-02`.

The fresh run `run-2413679240` used 107 paid requests and replayed 107/107 exactly. Publication only
replaces the JSON root with the public sample label and exports HTML/SARIF offline. No target execution.
Metadata records the original JSON hash and assessment usage.

## Limits and controls

MCP destination flow, analytics stored XSS, guarded upload/file paths, the database-backed markdown
path and the unlinked server HTML output remain Review. Constant HTML, React-encoded input,
react-markdown defaults and the fixed-prefix iframe produce no XSS record. Practice observations
are model-free and separate from vulnerability findings.

XXE, authentication/authorization, cryptography, CSRF, races, prompt injection and dependency
vulnerabilities are outside the implemented analyzers. Raw-SQL-to-Prisma stored links, broader
React context/props and the remaining Next.js practice checks are deferred. These source judgments
do not establish runtime exploitation or exhaustive coverage. See the
[Next.js support limits](../../scan/nextjs-support.md) and [reference policy](../reference-policy.md).

Source excerpts belong to the upstream authors. The upstream MIT license is preserved in
[UPSTREAM-LICENSE.txt](UPSTREAM-LICENSE.txt).
