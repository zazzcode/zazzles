# Vulnerable Flask App (Erlik 2) sample

[Samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/vulnerable-flask-app/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif)

## Current report (2026-12-24, Google Gemini)

A full scan of the [application](https://github.com/ikpehlivan/Vulnerable-Flask-App) at `a67cbe5` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run. [Run record](../../../.zazz/evaluation/code-scan-sample-runs-20261224.md) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 19 | 32 | 11 | 0 | 0 | 1 | 20 | 0 |

- **Answer key:** all 4 keyed positives are Vulnerable. No keyed control is a finding.
- **Outside the key:** in `vulnerable-flask-app.py`, the template injection at line 51, the commands at 58 and 119, the XSS of their output at 59 and 120, and the path traversals at 77 and 129. We read the source: all seven are real.
- Records in Review are not findings: Code Scan did not decide them.
- **Usage:** 15 requests, 56,222 input tokens, no failures. 17 records were not sent to the model.

## Previous report (2026-11-19, gpt-6-luna)

Fresh full scan at the same pin with OpenAI `gpt-6-luna` on the model-assisted evidence resolution
scanner (`50d4a8f`, [results](../../../.zazz/evaluation/model-resolution-results.md)). The reference checkout stayed clean. These are static
source judgments, not runtime exploit confirmation.

- 19 entries, 30 analysis records: **8 Vulnerable, 22 Review, 0 Protected**.
- 11 requests, 11 completed assessments, 45,750 input tokens. No provider failures. 2 records are not sent because their scanner blocker has no question the model could answer.
- **Answer key:** 4 of 4 expected positives found; no keyed control is a finding.
- Every keyed positive is a Confirmed vulnerability and no keyed control is a finding.

The files of this report are kept as [test data](../../../scan/testdata/saved-reports/vulnerable-flask-app/findings.json).

## Previous report (rebuilt 2026-11-15)

[HTML](https://zazzcode.github.io/zazzles/vulnerable-flask-app/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json)

Fresh **all-family** OpenAI `gpt-6-luna` assessment after the shared Python input refactor,
including standalone input validation, at pinned target revision `a67cbe590698`.
Canonical JSON and both exported views preserve the same source evidence and model decisions.

- **Records / completed assessments:** 30 / 30.
- **Provider requests:** 30 (98,624 input tokens); no fallback or automatic retries.
- **Report outcomes:** 8 confirmed_vulnerability, 22 needs_evidence.
- **Unassessed / failed:** 0 / 0.
- **Verification:** every decision replays against fresh source; JSON/HTML/SARIF statuses agree.

These are static source judgments, with existing Review gaps retained. Future routine Python
comparisons use `--skip-family input-validation`; this full run includes it.
See [Python refactor verification](../../../.zazz/evaluation/python-input-refactor-results.md).

Sections below this one describe earlier published snapshots; where their counts differ, this section is current.

