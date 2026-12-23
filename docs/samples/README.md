# Sample reports

[Project introduction](../../README.md) · [Hosted previews](https://zazzcode.github.io/zazzles/) · [Dependency Audit data and revisions](dependency-audit/README.md)

Zazzles runs Dependency Audit on nine applications and Code Scan on seven of them. Code Scan
reports for capital and Damn-Vulnerable-GraphQL-Application are not published yet.
vuln-yarn-berry and vuln-yarn-classic are Yarn samples for Dependency Audit only. Start with
juice-shop to follow changes across two projects. Use capital to compare a
recommendation with an unresolved assessment. Select an app’s name to open its home repository.
A dash means there is no published report for that product. The inventory column links to
an HTML view and the separate CycloneDX JSON. Both include packages without reported advisories.

| Application | Dependency Audit | CycloneDX | Code Scan | Scan data |
| --- | --- | --- | --- | --- |
| [juice-shop](https://github.com/juice-shop/juice-shop) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](dependency-audit/juice-shop/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [Notes](juice-shop/README.md) | [JSON](juice-shop/findings.json) · [SARIF](juice-shop/findings.sarif) |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](dependency-audit/vuln-nextjs/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-nextjs/findings.html) · [Notes](vuln-nextjs/README.md) | [JSON](vuln-nextjs/findings.json) · [SARIF](vuln-nextjs/findings.sarif) |
| [vuln-symfony](https://github.com/zazzcode/vuln-symfony) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/inventory.html) · [JSON](dependency-audit/vuln-symfony/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) · [Notes](vuln-symfony/README.md) | [JSON](vuln-symfony/findings.json) · [SARIF](vuln-symfony/findings.sarif) |
| [ThreatByte](https://github.com/anotherik/ThreatByte) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/inventory.html) · [JSON](dependency-audit/ThreatByte/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) · [Notes](ThreatByte/README.md) | [JSON](ThreatByte/findings.json) · [SARIF](ThreatByte/findings.sarif) |
| [capital](https://github.com/Checkmarx/capital) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](dependency-audit/capital/sbom.cdx.json) | — | — |
| [DVWA](https://github.com/digininja/DVWA) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/inventory.html) · [JSON](dependency-audit/DVWA/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/dvwa/findings.html) · [Notes](dvwa/README.md) | [JSON](dvwa/findings.json.gz) · [SARIF](dvwa/findings.sarif.gz) |
| [Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/inventory.html) · [JSON](dependency-audit/Damn-Vulnerable-GraphQL-Application/sbom.cdx.json) | — | — |
| [vuln-yarn-berry](https://github.com/zazzcode/vuln-yarn-berry) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/inventory.html) · [JSON](dependency-audit/vuln-yarn-berry/sbom.cdx.json) | — | — |
| [vuln-yarn-classic](https://github.com/zazzcode/vuln-yarn-classic) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/inventory.html) · [JSON](dependency-audit/vuln-yarn-classic/sbom.cdx.json) | — | — |

GitHub shows the HTML source. Use the hosted previews or open a downloaded HTML file
locally. Pages publishes this directory after changes merge into `stage`. DVWA’s Code
Scan JSON and SARIF are gzip compressed.

**Why these Code Scan reports are in a repository.** Do not store your own scan results in a
repository: a report lists known vulnerabilities that are not fixed yet, with the exact file and
line ([where to keep them](../scan/running-scans.md#run)). These samples are the exception: they
are scans of public applications that are vulnerable on purpose, for training.

## Results of other scanners

Semgrep CE, OpenGrep, Bearer and CodeQL ran on seven applications and OWASP BenchmarkPython on 2026-12-22. Each file lists the rule, severity, CWE and place of
every result, with all rules on. The comparison leaves out [test files and the noisiest rules](../scan/scanner-comparison.md#how-the-rules-were-balanced).
[What they found of the known vulnerabilities](../scan/scanner-comparison.md#runs-of-2026-12-22) ·
[How they were set up](../../.zazz/evaluation/scanner-test-configuration.md)

| Application | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
| --- | --- | --- | --- | --- | --- |
| juice-shop | [771](juice-shop/semgrep/20261222-wide-rules-01/results.json) | [778](juice-shop/opengrep/20261222-wide-rules-01/results.json) | [675](juice-shop/bearer/20261222-extended-rules-01/results.json) | [93](juice-shop/codeql/20261222-security-extended-01/results.json) | [297](juice-shop/codeql/20261222-tuned-01/results.json) |
| oss-oopssec-store | [280](oss-oopssec-store/semgrep/20261222-wide-rules-01/results.json) | [284](oss-oopssec-store/opengrep/20261222-wide-rules-01/results.json) | [202](oss-oopssec-store/bearer/20261222-extended-rules-01/results.json) | [6](oss-oopssec-store/codeql/20261222-security-extended-01/results.json) | [103](oss-oopssec-store/codeql/20261222-tuned-01/results.json) |
| DVWA | [284](dvwa/semgrep/20261222-wide-rules-01/results.json) | [287](dvwa/opengrep/20261222-wide-rules-01/results.json) | [163](dvwa/bearer/20261222-extended-rules-01/results.json) | No PHP | No PHP |
| vuln-symfony | [78](vuln-symfony/semgrep/20261222-wide-rules-01/results.json) | [78](vuln-symfony/opengrep/20261222-wide-rules-01/results.json) | [21](vuln-symfony/bearer/20261222-extended-rules-01/results.json) | No PHP | No PHP |
| [capital](capital/README.md) | [101](capital/semgrep/20261222-wide-rules-01/results.json) | [101](capital/opengrep/20261222-wide-rules-01/results.json) | [26](capital/bearer/20261222-extended-rules-01/results.json) | [1](capital/codeql/20261222-security-extended-01/results.json) | [100](capital/codeql/20261222-tuned-01/results.json) |
| [vulnapp-python](vulnapp-python/README.md) | [75](vulnapp-python/semgrep/20261222-wide-rules-01/results.json) | [81](vulnapp-python/opengrep/20261222-wide-rules-01/results.json) | [29](vulnapp-python/bearer/20261222-extended-rules-01/results.json) | [29](vulnapp-python/codeql/20261222-security-extended-01/results.json) | [125](vulnapp-python/codeql/20261222-tuned-01/results.json) |
| [vuln-django-play-plus](vuln-django-play-plus/README.md) | [300](vuln-django-play-plus/semgrep/20261222-wide-rules-01/results.json) | [329](vuln-django-play-plus/opengrep/20261222-wide-rules-01/results.json) | [111](vuln-django-play-plus/bearer/20261222-extended-rules-01/results.json) | [88](vuln-django-play-plus/codeql/20261222-security-extended-01/results.json) | [531](vuln-django-play-plus/codeql/20261222-tuned-01/results.json) |
| [benchmark-python](benchmark-python/README.md) | [2292](benchmark-python/semgrep/20261222-wide-rules-01/results.json) | [2488](benchmark-python/opengrep/20261222-wide-rules-01/results.json) | [449](benchmark-python/bearer/20261222-extended-rules-01/results.json) | [319](benchmark-python/codeql/20261222-security-extended-01/results.json) | [2353](benchmark-python/codeql/20261222-tuned-01/results.json) |

The numbers are result counts, not scores: one weakness can have several results, and a result can be wrong.

## Verify a sample finding

Open the [Juice Shop report](https://zazzcode.github.io/zazzles/juice-shop/findings.html).
Choose an entry and compare its location, evidence and assessment with the same record in
[the saved JSON](juice-shop/findings.json). Check the [sample notes](juice-shop/README.md)
for the target revision and scope. Filtering a report leaves the evidence unchanged.
[Read Code Scan results](../scan/interpreting-results.md) · [Reference policy](reference-policy.md)

For an Audit decision, compare the [capital findings](dependency-audit/capital/findings.json)
with the [recommendations](dependency-audit/capital/remediation.json). Follow the
[agent guide](../audit/agents/README.md#when-a-fix-needs-investigation) to interpret an
inconclusive result. A remediation run needs a complete baseline.

## Refresh the saved views

The [Audit gallery](dependency-audit/README.md#provenance) documents offline regeneration.
Run `python3 docs/samples/inventory.py` to rebuild the nine inventory pages from the saved
SBOMs. Add `--check` to compare without writing.
For Code Scan, build Scan and use `python3 docs/samples/refresh.py --scan ./bin/scan`.
Add `--sample ThreatByte` to update one app. This reads saved JSON and writes HTML and
SARIF, including scoped reports. Keep the original judgments, dates and source attribution.
The November 27 and December 3, 2026 Scan examples have individual coverage notes.
Source excerpts belong to their upstream projects. VulnerableSymfony excerpts are licensed
under [CC BY-NC-SA 4.0](vuln-symfony/README.md#licence-of-the-source-excerpts).
