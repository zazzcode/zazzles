# vuln-django-play-plus sample

[All samples](../README.md) · [Scanner comparison](../../scan/scanner-comparison.md#runs-of-2026-12-22) ·
[Run record](../../../.zazz/evaluation/scanner-runs-20261222.md)

[vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus) is our own Django lab. It extends
[vuln_django_play](https://github.com/kaakaww/vuln_django_play) with surveys, workspaces, an API, 8 middleware classes and functions of its own, and
almost 300 routes. The scans are of revision `70ea299`.

Code Scan detected 44 of the 201, with 2 false positives, on 2026-12-23: [every row](../../../.zazz/evaluation/code-scan-runs-20261223.md). 3 of the 44 are among the 24
original weaknesses. There is no saved report yet.

## Known vulnerabilities

The [answer key](https://github.com/zazzcode/vuln-django-play-plus/blob/70ea2995ae4769b014f699d011e0c97520bc84ca/tests/expected-scanner-findings.json) is part of the
application. It has 201 weaknesses in code and 98 safe twins: code that looks like one of the weaknesses and is safe. We wrote 177 of the
weaknesses, some of them in shapes that are hard for scanners. The other 24 come from the original application.

| Kind | Known |
| --- | ---: |
| SQL and ORM injection | 35 |
| Access control and mass assignment | 27 |
| Cross-site scripting | 23 |
| Command, code and template injection | 17 |
| Path traversal and upload | 10 |
| Other: login, secrets, settings, logging, requests and more | 89 |

## Results of other scanners (2026-12-22)

| Scanner | Known found, of 201 | Ours, of 177 | Original, of 24 | False positives | Results | Data |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 63 | 54 | 9 | 96 | 300 | [Results](semgrep/20261222-wide-rules-01/results.json) · [Provenance](semgrep/20261222-wide-rules-01/metadata.json) |
| OpenGrep | 68 | 59 | 9 | 103 | 329 | [Results](opengrep/20261222-wide-rules-01/results.json) · [Provenance](opengrep/20261222-wide-rules-01/metadata.json) |
| Bearer | 39 | 36 | 3 | 46 | 111 | [Results](bearer/20261222-extended-rules-01/results.json) · [Provenance](bearer/20261222-extended-rules-01/metadata.json) |
| CodeQL, out of the box | 42 | 41 | 1 | 29 | 88 | [Results](codeql/20261222-security-extended-01/results.json) · [Provenance](codeql/20261222-security-extended-01/metadata.json) |
| CodeQL, tuned | 49 | 47 | 2 | 31 | 531 | [Results](codeql/20261222-tuned-01/results.json) · [Provenance](codeql/20261222-tuned-01/metadata.json) |

**These rows have all rules on.** The scanner comparison uses [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced), which give
Semgrep CE 61 (31), OpenGrep 66 (36), Bearer 39 (41), tuned CodeQL 48 (31), as detected (false positives).
All rows are tuned, except CodeQL out of the box: [how they were set up](../../../.zazz/evaluation/scanner-test-configuration.md).

- **Scanners saw only the application's source export**, without the key, tests and documentation.
- **False positives** are places where the source shows that the reported weakness cannot occur.
  [Every verdict with its reason](../../../.zazz/evaluation/false-positive-review-20261222.json)
- **Not a neutral test.** We wrote most of the application and used it to develop Code Scan.
- **Most of tuned CodeQL's results are one audit rule.** `py/untrusted-data-to-external-api` gives 377 of 531.
- **Results outside the key were reviewed too.** [Which rows each scanner found](../../../.zazz/evaluation/django-lab-found-20261222.json)
