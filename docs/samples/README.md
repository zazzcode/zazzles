# Sample reports

[Project introduction](../../README.md) · [Hosted previews](https://zazzcode.github.io/zazzles/samples.html) · [Dependency Audit data and revisions](dependency-audit/README.md)

This page has twelve applications with a full row, sorted by language, and six more with a Code Scan report only.
Eleven of the twelve have a Dependency Audit report, and ten of those a Code Scan report too. Ten also have a Remediation Plan.
For DVWA only the report is published, because just one package is affected.
OSTE-Vulnerable-Web-Application is new and has [no report yet](OSTE-Vulnerable-Web-Application/README.md#status): it has
no packages to audit, and Code Scan has not run on it. Damn-Vulnerable-GraphQL-Application has no Code Scan report.
capital is a Python application with a Yarn frontend.
vuln-yarn-berry and vuln-yarn-classic are Yarn workspace samples for Dependency Audit and also include Code Scan reports (zero findings reported). Start with
the Remediation Plan of juice-shop to follow changes across two projects. The one of capital shows
what can stay open. Select an app’s name to open its home repository.
A dash means there is no published report for that product. The inventory column links to
an HTML view and the separate CycloneDX JSON. Both include packages without reported advisories.

| Language | Application | Dependency Audit | CycloneDX | Code Scan | Scan data |
| --- | --- | --- | --- | --- | --- |
| JavaScript, TypeScript | [juice-shop](https://github.com/juice-shop/juice-shop) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](dependency-audit/juice-shop/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [Notes](juice-shop/README.md) | [JSON](juice-shop/findings.json) · [SARIF](juice-shop/findings.sarif) |
| JavaScript, TypeScript | [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](dependency-audit/vuln-nextjs/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-nextjs/findings.html) · [Notes](vuln-nextjs/README.md) | [JSON](vuln-nextjs/findings.json) · [SARIF](vuln-nextjs/findings.sarif) |
| JavaScript, TypeScript | [vuln-yarn-berry](https://github.com/zazzcode/vuln-yarn-berry) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/inventory.html) · [JSON](dependency-audit/vuln-yarn-berry/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-yarn-berry/findings.html) · [Notes](vuln-yarn-berry/README.md) | [JSON](vuln-yarn-berry/findings.json) · [SARIF](vuln-yarn-berry/findings.sarif) |
| JavaScript, TypeScript | [vuln-yarn-classic](https://github.com/zazzcode/vuln-yarn-classic) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/remediation-plan.html) · [Plan after the work](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/after-the-work/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/inventory.html) · [JSON](dependency-audit/vuln-yarn-classic/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-yarn-classic/findings.html) · [Notes](vuln-yarn-classic/README.md) | [JSON](vuln-yarn-classic/findings.json) · [SARIF](vuln-yarn-classic/findings.sarif) |
| PHP | [vuln-symfony](https://github.com/zazzcode/vuln-symfony) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/inventory.html) · [JSON](dependency-audit/vuln-symfony/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) · [Notes](vuln-symfony/README.md) | [JSON](vuln-symfony/findings.json) · [SARIF](vuln-symfony/findings.sarif) |
| PHP | [DVWA](https://github.com/digininja/DVWA) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/inventory.html) · [JSON](dependency-audit/DVWA/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/dvwa/findings.html) · [Notes](dvwa/README.md) | [JSON](dvwa/findings.json.gz) · [SARIF](dvwa/findings.sarif.gz) |
| PHP | [OSTE-Vulnerable-Web-Application](https://github.com/OSTEsayed/OSTE-Vulnerable-Web-Application) | — | — | Not scanned yet · [Notes](OSTE-Vulnerable-Web-Application/README.md) | — |
| Python | [ThreatByte](https://github.com/anotherik/ThreatByte) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/inventory.html) · [JSON](dependency-audit/ThreatByte/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) · [Notes](ThreatByte/README.md) | [JSON](ThreatByte/findings.json) · [SARIF](ThreatByte/findings.sarif) |
| Python | [capital](https://github.com/Checkmarx/capital) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/capital/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](dependency-audit/capital/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/capital/findings.html) · [Notes](capital/README.md) | [JSON](capital/findings.json) · [SARIF](capital/findings.sarif) |
| Python | [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/inventory.html) · [JSON](dependency-audit/vulnapp-python/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vulnapp-python/findings.html) · [Notes](vulnapp-python/README.md) | [JSON](vulnapp-python/findings.json) · [SARIF](vulnapp-python/findings.sarif) |
| Python | [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/inventory.html) · [JSON](dependency-audit/vuln-django-play-plus/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-django-play-plus/findings.html) · [Notes](vuln-django-play-plus/README.md) | [JSON](vuln-django-play-plus/findings.json.gz) · [SARIF](vuln-django-play-plus/findings.sarif.gz) |
| Python | [Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/report.html) · [Remediation Plan](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/remediation-plan.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/inventory.html) · [JSON](dependency-audit/Damn-Vulnerable-GraphQL-Application/sbom.cdx.json) | — | — |

Six more applications have a Code Scan report only:

| Language | Application | Framework | Scanned | Code Scan | Scan data |
| --- | --- | --- | --- | --- | --- |
| JavaScript, TypeScript | [nodejs-goof](nodejs-goof/README.md) | Express | 2026-12-31 | [Report](https://zazzcode.github.io/zazzles/nodejs-goof/findings.html) | [JSON](nodejs-goof/findings.json) · [SARIF](nodejs-goof/findings.sarif) |
| JavaScript, TypeScript | [vulnerable-typescript-app](vulnerable-typescript-app/README.md) | Express | 2026-12-31 | [Report](https://zazzcode.github.io/zazzles/vulnerable-typescript-app/findings.html) | [JSON](vulnerable-typescript-app/findings.json) · [SARIF](vulnerable-typescript-app/findings.sarif) |
| JavaScript, TypeScript | [oss-oopssec-store](oss-oopssec-store/README.md) | Next.js App Router | 2026-12-31 | [Report](https://zazzcode.github.io/zazzles/oss-oopssec-store/findings.html) | [JSON](oss-oopssec-store/findings.json) · [SARIF](oss-oopssec-store/findings.sarif) |
| Python | [vulnerable-flask-app](vulnerable-flask-app/README.md) | Flask | 2026-12-24 | [Report](https://zazzcode.github.io/zazzles/vulnerable-flask-app/findings.html) | [JSON](vulnerable-flask-app/findings.json) · [SARIF](vulnerable-flask-app/findings.sarif) |
| Python | [python-insecure-app](python-insecure-app/README.md) | FastAPI | 2026-12-24 | [Report](https://zazzcode.github.io/zazzles/python-insecure-app/findings.html) | [JSON](python-insecure-app/findings.json) · [SARIF](python-insecure-app/findings.sarif) |
| Python | [vulnpy](vulnpy/README.md) | Python frameworks | 2026-11-27 | [Report](https://zazzcode.github.io/zazzles/vulnpy/findings.html) | [JSON](vulnpy/findings.json.gz) · [SARIF](vulnpy/findings.sarif.gz) |

JavaScript and TypeScript Code Scan reports come from `stage` at `986f079b0` (2026-12-31). PHP and Python Code Scan reports come from `stage` at `676776b3d` (2026-12-23/24), except VulnPy. Its last scan needed 656 requests to the
paid model, so its older report of 2026-11-27 stays.
[Runs of 2026-12-23](../../.zazz/evaluation/code-scan-runs-20261223.md) · [Runs of 2026-12-24](../../.zazz/evaluation/code-scan-sample-runs-20261224.md)

GitHub shows the HTML source. Use the hosted previews or open a downloaded HTML file
locally. Pages publishes this directory after changes merge into `stage`. The Code Scan JSON
and SARIF of DVWA, vuln-django-play-plus and VulnPy are gzip compressed.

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

On 2026-12-24 the scanners ran on two more applications, with the balanced rules of the comparison only. The copies of tuned CodeQL hold every rule. So these counts are not comparable with those above.

| Application | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
| --- | --- | --- | --- | --- | --- |
| [vuln-nextjs](vuln-nextjs/README.md#results-of-other-scanners-2026-12-24) | [31](vuln-nextjs/semgrep/20261224-balanced-rules-02/results.json) | [32](vuln-nextjs/opengrep/20261224-balanced-rules-02/results.json) | [24](vuln-nextjs/bearer/20261224-balanced-rules-02/results.json) | [16](vuln-nextjs/codeql/20261224-security-extended-01/results.json) | [49](vuln-nextjs/codeql/20261224-tuned-01/results.json) |
| [ThreatByte](ThreatByte/README.md#results-of-other-scanners-2026-12-24) | [38](ThreatByte/semgrep/20261224-balanced-rules-01/results.json) | [49](ThreatByte/opengrep/20261224-balanced-rules-01/results.json) | [8](ThreatByte/bearer/20261224-balanced-rules-01/results.json) | [9](ThreatByte/codeql/20261224-security-extended-01/results.json) | [68](ThreatByte/codeql/20261224-tuned-01/results.json) |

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
Run `python3 docs/samples/inventory.py` to rebuild the eleven inventory pages from the saved
SBOMs. Add `--check` to compare without writing.
For Code Scan, build Scan and use `python3 docs/samples/refresh.py --scan ./bin/scan`.
Add `--sample ThreatByte` to update one app. This reads saved JSON and writes HTML and
SARIF, including scoped reports. Keep the original judgments, dates and source attribution.
The notes of each sample give its date, revision, counts and earlier reports.
`refresh.py` leaves VulnPy out, because its page would grow from 39 MB to 63 MB.
Tests do not read these reports. They read the earlier ones in [`scan/testdata/saved-reports/`](../../scan/testdata/saved-reports).
Source excerpts belong to their upstream projects. VulnerableSymfony excerpts are licensed
under [CC BY-NC-SA 4.0](vuln-symfony/README.md#licence-of-the-source-excerpts).
