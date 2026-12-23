# OWASP BenchmarkPython sample

[All samples](../README.md) · [Table and discussion](../../scan/scanner-comparison.md#owasp-benchmarkpython-2026-12-22) ·
[Run record](../../../.zazz/evaluation/scanner-runs-20261222.md#owasp-benchmarkpython)

[BenchmarkPython](https://github.com/OWASP-Benchmark/BenchmarkPython) is OWASP's test application for scanners of Python code, a Flask application of 1,230 generated test cases. The scans are of
revision `f129148`, version 0.1. Its licence is GPL-3.0.

The [answer key](https://github.com/OWASP-Benchmark/BenchmarkPython/blob/f1291485808b66e20ddb6b01b10dc71b3df8c8ba/expectedresults-0.1.csv) is OWASP's: 452 real vulnerabilities and 778
safe cases of 14 kinds. There is no Code Scan report for it yet.

## Results of other scanners (2026-12-22)

| Scanner | Detected, of 452 | False positives, of 778 | Results | Distinct places | Data |
| --- | ---: | ---: | ---: | ---: | --- |
| Semgrep CE | 197 | 110 | 2292 | 1792 | [Results](semgrep/20261222-wide-rules-01/results.json) · [Provenance](semgrep/20261222-wide-rules-01/metadata.json) |
| OpenGrep | 197 | 111 | 2488 | 1887 | [Results](opengrep/20261222-wide-rules-01/results.json) · [Provenance](opengrep/20261222-wide-rules-01/metadata.json) |
| Bearer | 206 | 31 | 449 | 444 | [Results](bearer/20261222-extended-rules-01/results.json) · [Provenance](bearer/20261222-extended-rules-01/metadata.json) |
| CodeQL, out of the box | 114 | 156 | 319 | 312 | [Results](codeql/20261222-security-extended-01/results.json) · [Provenance](codeql/20261222-security-extended-01/metadata.json) |
| CodeQL, tuned | 256 | 184 | 2353 | 1855 | [Results](codeql/20261222-tuned-01/results.json) · [Provenance](codeql/20261222-tuned-01/metadata.json) |

**These rows have all rules on.** The scanner comparison uses [balanced rules](../../scan/scanner-comparison.md#how-the-rules-were-balanced), which give
the same numbers for every scanner.
All rows are tuned, except CodeQL out of the box: [how they were set up](../../../.zazz/evaluation/scanner-test-configuration.md).

[Which cases each scanner reported](../../../.zazz/evaluation/benchmark-python-found-20261222.json)
