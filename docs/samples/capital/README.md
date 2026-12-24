# c{api}tal sample

[All samples](../README.md) · [HTML](https://zazzcode.github.io/zazzles/capital/findings.html) · [JSON](findings.json) · [SARIF](findings.sarif) · [Provenance](metadata.json) · [Scanner comparison](../../scan/scanner-comparison.md#runs-of-2026-12-22) ·
[Run record](../../../.zazz/evaluation/scanner-runs-20261222.md)

[c{api}tal](https://github.com/Checkmarx/capital) is a vulnerable blog API by Checkmarx, built with FastAPI and React. The scans are of
revision `70c0bfd`. Its licence is [AGPL-3.0](UPSTREAM-LICENSE.txt); the source lines in the report stay under it. The [Dependency Audit](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) has a separate report.

## Current report (2026-12-24, Google Gemini)

A full scan of capital at `70c0bfd` with the scanner on `stage` at `676776b3d` and Google Gemini
`gemini-decision-1`. These are judgments from reading the source. Nothing was run.
[Run record](../../../.zazz/evaluation/code-scan-sample-runs-20261224.md#capital) · [Provenance](metadata.json)

| Entries | Records | Vulnerable | Exposed | Poor practice | Protected | Review | Not applicable |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 41 | 94 | 2 | 0 | 5 | 13 | 74 | 0 |

- **Answer key: none of the 21 known vulnerabilities is detected.** For 20 of them Code Scan has no check in Python, such as access control, login rules and secrets in the code.
- **The command injection `CAP-08`** has a record in Review. The model called the shell text vulnerable, but Code Scan does not know what the check `startswith("uptime")` in front of it means.
- **Both Vulnerable records are false:** `app/db/migrations/versions/fdf8821871d7.py:237` and `:249`. These statements insert only fixed text from the same file.
- **A fairer test than the other samples:** as far as our records show, Code Scan was not developed on this application. A run of 2026-12-22 with an older build gave the same records.
- Records in Review are not findings: Code Scan did not decide them.
- **Shared code and middleware:** 1 card with 1 place in a function that two or more entries reach.
- **Usage:** 21 requests, 87,772 input tokens, no failures. 73 records were not sent to the model.

## Known vulnerabilities

The [answer key](../../../.zazz/evaluation/capital-detection-guide.md) has 21 known weaknesses and 11 places that are safe.
Ten are the application's own challenges, one for each OWASP API risk of 2019:

| ID | Risk | Place |
| --- | --- | --- |
| CAP-01 | Broken Object Level Authorization | `app/api/routes/comments.py:77` |
| CAP-02 | Broken User Authentication | `app/api/routes/authentication.py:38` |
| CAP-03 | Excessive Data Exposure | `app/api/routes/profiles.py:30` |
| CAP-04 | Lack of Resources & Rate Limiting | `app/api/dependencies/articles.py:25` |
| CAP-05 | Broken Function Level Authorization | `app/api/routes/admin.py:16` |
| CAP-06 | Mass Assignment | `app/api/routes/users.py:59` |
| CAP-07 | Security Misconfiguration | `docker-compose.yml:26` |
| CAP-08 | Injection | `app/api/routes/debug.py:19` |
| CAP-09 | Improper Assets Management | `app/api/routes/authentication_old.py:28` |
| CAP-10 | Insufficient Logging & Monitoring | `app/api/routes/authentication.py:39` |

The other 11 come from a review of the source, such as deleting the article of another user and CORS open to every origin.

## Results of other scanners (2026-12-22)

| Scanner | Known found | False positives | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 4 | 32 | 101 | 75 | [Results](semgrep/20261222-wide-rules-01/results.json) · [Provenance](semgrep/20261222-wide-rules-01/metadata.json) |
| OpenGrep | 4 | 32 | 101 | 75 | [Results](opengrep/20261222-wide-rules-01/results.json) · [Provenance](opengrep/20261222-wide-rules-01/metadata.json) |
| Bearer | 1 | 25 | 26 | 26 | [Results](bearer/20261222-extended-rules-01/results.json) · [Provenance](bearer/20261222-extended-rules-01/metadata.json) |
| CodeQL, out of the box | 1 | 0 | 1 | 1 | [Results](codeql/20261222-security-extended-01/results.json) · [Provenance](codeql/20261222-security-extended-01/metadata.json) |
| CodeQL, tuned | 2 | 21 | 100 | 95 | [Results](codeql/20261222-tuned-01/results.json) · [Provenance](codeql/20261222-tuned-01/metadata.json) |

**These rows have all rules on.** The scanner comparison uses [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced), which give
Semgrep CE 4 (2), OpenGrep 4 (3), Bearer 1 (7), tuned CodeQL 2 (2), as detected (false positives).
All rows are tuned, except CodeQL out of the box: [how they were set up](../../../.zazz/evaluation/scanner-test-configuration.md).
False positives are places where the source shows that the reported weakness cannot occur.
[Every verdict with its reason](../../../.zazz/evaluation/false-positive-review-20261222.json)

- **Most rows are about access control, login and configuration.** Rules that follow input to a dangerous call do not
  cover those. All four scanners found the command injection, `CAP-08`.
- **Bearer did not analyze** `app/api/routes/authentication.py`: its Python engine failed on the file.
