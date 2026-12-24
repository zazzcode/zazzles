# ThreatByte Python sample

[Project home](https://github.com/anotherik/ThreatByte) · [Dependency Audit report for this revision](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html)

[Samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif)

## Current report (2026-12-24, Google Gemini)

A full scan of [anotherik/ThreatByte](https://github.com/anotherik/ThreatByte) at `ede28f2` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-sample-runs-20261224.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 24 | 66 | 6 | 0 | 3 | 44 | 13 | 0 |

- **Answer key:** all 5 keyed positives are Vulnerable. No keyed control is a finding. This [key is short](../../scan/scanner-comparison.md#short-keys): it holds only kinds of weakness that Code Scan checks.
- **Outside the key:** the path traversal at `server/routes.py:264`, where the file name of the client is joined without a check. We read the source: it is real. The previous report had it too.
- **Changed:** two more records, both open redirect in Review, at `server/routes.py:256` and `:260`.
- Records in Review are not findings: Code Scan did not decide them.
- **Usage:** 62 requests, 299,022 input tokens, no failures. 4 records were not sent to the model.

## Results of other scanners (2026-12-24)

| Scanner | Known found | False positives | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 3 | 15 | 38 | 31 | [Results](semgrep/20261224-balanced-rules-01/results.json) · [Provenance](semgrep/20261224-balanced-rules-01/metadata.json) |
| OpenGrep | 3 | 16 | 49 | 40 | [Results](opengrep/20261224-balanced-rules-01/results.json) · [Provenance](opengrep/20261224-balanced-rules-01/metadata.json) |
| Bearer | 1 | 3 | 8 | 7 | [Results](bearer/20261224-balanced-rules-01/results.json) · [Provenance](bearer/20261224-balanced-rules-01/metadata.json) |
| CodeQL, out of the box | 1 | 4 | 9 | 9 | [Results](codeql/20261224-security-extended-01/results.json) · [Provenance](codeql/20261224-security-extended-01/metadata.json) |
| CodeQL, tuned | 3 | 3 | 68 | 43 | [Results](codeql/20261224-tuned-01/results.json) · [Provenance](codeql/20261224-tuned-01/metadata.json) |

They ran with the [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced) of the scanner comparison:
[setup](../../../.zazz/evaluation/scanner-test-configuration.md#runs-of-2026-12-24-on-vuln-nextjs-and-threatbyte) ·
[every place with its verdict](../../../.zazz/evaluation/added-scanner-places-20261224.json). 
CodeQL ran on GitHub in our [public copy](https://github.com/zazzcode/ThreatByte).

- **Semgrep CE and OpenGrep** find the SQL injection and two of the three XSS cases. They miss the third and the outgoing request to an address of the client. Most of their false positives are database queries that pass their values apart from the text.
- **CodeQL** finds the SQL injection. Tuned, it also finds two of the three XSS cases. It reports them where the template is rendered and not in the template, and they count.
- **Older results** of 2026-11-01, with few rules and never scored, stay as `semgrep/baseline.json` and `bearer/baseline.json`.

## Previous report (2026-11-27, Google Gemini)

A full scan of [anotherik/ThreatByte](https://github.com/anotherik/ThreatByte) at `ede28f2` with scanner
`docs-cleanup` at `d1099f8` (detection generalization 22, which does not touch Python) and Google Gemini
`gemini-decision-1`. The reference checkout stayed clean. These are static source judgments, not runtime exploit
confirmation. [Run record](../../../.zazz/evaluation/gemini-sample-runs-20261127.md#threatbyte)

- 24 entries, 64 analysis records: **6 Vulnerable, 3 Poor practice, 44 Protected and 11 Review**.
- **Answer key:** all 5 keyed positives are Confirmed vulnerability records, including the dashboard XSS (`TB-XSS-04`) that the previous report
  had as Poor practice; no keyed control is a finding. The escaped-output control is now Protected.
- **New outside the key:** two unrestricted-upload findings. `server/routes.py:264` saves the client's file name with
  no type check and serves it back (`send_from_directory`); it is real. `server/routes.py:217` saves any bytes as
  `<id>.png`, served as an image; it is left undecided. Both were read in this session.
- **Usage:** 60 completed assessments, 290,573 input tokens, zero failures.

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/ThreatByte/findings.json).

## Previous report (rebuilt 2026-11-19, gpt-6-luna)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 24 entries, 62 analysis records: **5 Confirmed, 22 Review, 34 Protected, 1 practice**.
- 58 requests plus 1 follow-up, 58 completed assessments, 298,903 input tokens. No provider failures. 1 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 5 of 5 expected positives found; no keyed control is a finding.
- Every keyed positive is found (the dashboard XSS as a construction-practice finding) and no protected control is red.

## Previous report (rebuilt 2026-11-15)

[HTML](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json)

Fresh **all-family** OpenAI `gpt-6-luna` assessment after the shared Python input refactor,
including standalone input validation, at pinned target revision `ede28f27e7e5`.
Canonical JSON and both exported views preserve the same source evidence and model decisions.

- **Records / completed assessments:** 62 / 62.
- **Provider requests:** 62 (302,537 input tokens); no fallback or automatic retries.
- **Report outcomes:** 6 confirmed_vulnerability, 20 needs_evidence, 3 poor_practice, 33 protected_for_claim.
- **Unassessed / failed:** 0 / 0.
- **Verification:** every decision replays against fresh source; JSON/HTML/SARIF statuses agree.

These are static source judgments, with existing Review gaps retained. Future routine Python
comparisons use `--skip-family input-validation`; this full run includes it.
See [Python refactor verification](../../../.zazz/evaluation/python-input-refactor-results.md).

Sections below this one describe earlier published snapshots; where their counts differ, this section is current.

