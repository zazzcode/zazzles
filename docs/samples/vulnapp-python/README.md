# vulnapp-python sample

[All samples](../README.md) · [Scanner comparison](../../scan/scanner-comparison.md#runs-of-2026-12-22) ·
[Run record](../../../.zazz/evaluation/scanner-runs-20261222.md)

[vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) is a set of vulnerable Python services that AquilaX uses to test its scanner: small
Flask files and `portal/`, a FastAPI and SQLAlchemy service. The scans are of revision `700c477`. Its licence is Apache-2.0.

Code Scan detected 18 of the 55, with no false positive, on 2026-12-23: [every row](../../../.zazz/evaluation/code-scan-runs-20261223.md). There is no saved report yet.

## Known vulnerabilities

The [answer key](../../../.zazz/evaluation/vulnapp-python-detection-guide.md) has 55 known weaknesses and 36 places that are safe.
Upstream says that `portal/` has 41 intended weaknesses, each kind with a safe twin, and does not say where they are. The key's 41 are our reading of the source.

| Kind | Known |
| --- | ---: |
| Configuration | 9 |
| SQL | 5 |
| Path | 5 |
| Hardcoded secret | 4 |
| Authentication | 4 |
| Authorization | 4 |
| Command | 3 |
| Token verification | 3 |
| Exposure | 3 |
| Deserialization | 3 |
| SSRF | 2 |
| One each of 10 other kinds | 10 |

## Results of other scanners (2026-12-22)

| Scanner | Known found | False positives | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 21 | 8 | 75 | 45 | [Results](semgrep/20261222-wide-rules-01/results.json) · [Provenance](semgrep/20261222-wide-rules-01/metadata.json) |
| OpenGrep | 21 | 8 | 81 | 47 | [Results](opengrep/20261222-wide-rules-01/results.json) · [Provenance](opengrep/20261222-wide-rules-01/metadata.json) |
| Bearer | 19 | 5 | 29 | 25 | [Results](bearer/20261222-extended-rules-01/results.json) · [Provenance](bearer/20261222-extended-rules-01/metadata.json) |
| CodeQL, out of the box | 21 | 7 | 29 | 28 | [Results](codeql/20261222-security-extended-01/results.json) · [Provenance](codeql/20261222-security-extended-01/metadata.json) |
| CodeQL, tuned | 28 | 9 | 125 | 63 | [Results](codeql/20261222-tuned-01/results.json) · [Provenance](codeql/20261222-tuned-01/metadata.json) |

**These rows have all rules on.** The scanner comparison uses [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced), which give
Semgrep CE 21 (5), OpenGrep 21 (5), Bearer 19 (5), tuned CodeQL 28 (8), as detected (false positives).
All rows are tuned, except CodeQL out of the box: [how they were set up](../../../.zazz/evaluation/scanner-test-configuration.md).
False positives are places where the source shows that the reported weakness cannot occur.
[Every verdict with its reason](../../../.zazz/evaluation/false-positive-review-20261222.json)

- **Bearer did not analyze** `portal/deps.py`: its Python engine failed on the file.
