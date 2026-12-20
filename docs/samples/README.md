# Sample reports

[Project introduction](../../README.md) · [Hosted previews](https://zazzcode.github.io/zazzles/) · [Dependency Audit data and revisions](dependency-audit/README.md)

Start with Juice Shop to follow changes across two projects. Use Capital to compare a
recommendation with an unresolved assessment. Select an app’s name for its Code Scan notes.
A dash means there is no published report for that product. The inventory column links to
the separate CycloneDX JSON, including packages without reported advisories.

| Application | Dependency Audit | CycloneDX | Code Scan | Scan data |
| --- | --- | --- | --- | --- |
| [Juice Shop](juice-shop/README.md) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) | [SBOM](dependency-audit/juice-shop/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/juice-shop/findings.html) | [JSON](juice-shop/findings.json) · [SARIF](juice-shop/findings.sarif) |
| [Vulnerable Next.js](vuln-nextjs/README.md) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) | [SBOM](dependency-audit/vuln-nextjs/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-nextjs/findings.html) | [JSON](vuln-nextjs/findings.json) · [SARIF](vuln-nextjs/findings.sarif) |
| [VulnerableSymfony](vuln-symfony/README.md) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/report.html) | [SBOM](dependency-audit/vulnerable-symfony/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) | [JSON](vuln-symfony/findings.json) · [SARIF](vuln-symfony/findings.sarif) |
| [ThreatByte](ThreatByte/README.md) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) | [SBOM](dependency-audit/threatbyte/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) | [JSON](ThreatByte/findings.json) · [SARIF](ThreatByte/findings.sarif) |
| Capital | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) | [SBOM](dependency-audit/capital/sbom.cdx.json) | — | — |
| [DVWA](dvwa/README.md) | — | [SBOM](dependency-audit/dvwa/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/dvwa/findings.html) | [JSON](dvwa/findings.json.gz) · [SARIF](dvwa/findings.sarif.gz) |
| Damn Vulnerable GraphQL Application | — | [SBOM](dependency-audit/dvga/sbom.cdx.json) | — | — |

GitHub shows the HTML source. Use the hosted previews or open a downloaded HTML file
locally. Pages publishes this directory after changes merge into `stage`. DVWA’s Code
Scan JSON and SARIF are gzip compressed.

## Verify a sample finding

Open the [Juice Shop report](https://zazzcode.github.io/zazzles/juice-shop/findings.html).
Choose an entry and compare its location, evidence and assessment with the same record in
[the saved JSON](juice-shop/findings.json). Check the [sample notes](juice-shop/README.md)
for the target revision and scope. Filtering a report leaves the evidence unchanged.
[Read Code Scan results](../scan/interpreting-results.md) · [Reference policy](reference-policy.md)

For an Audit decision, compare the [Capital findings](dependency-audit/capital/findings.json)
with the [recommendations](dependency-audit/capital/remediation.json). Follow the
[agent guide](../audit/agents/README.md#when-a-fix-needs-investigation) to interpret an
inconclusive result. A remediation run needs a complete baseline.

## Refresh the saved views

The [Audit gallery](dependency-audit/README.md#provenance) documents offline regeneration.
For Code Scan, build Scan and use `python3 docs/samples/refresh.py --scan ./bin/scan`.
Add `--sample ThreatByte` to update one app. This reads saved JSON and writes HTML and
SARIF, including scoped reports. Keep the original judgments, dates and source attribution.
The November 27 and December 3, 2026 Scan examples have individual coverage notes.
Source excerpts belong to their upstream projects. VulnerableSymfony excerpts are licensed
under [CC BY-NC-SA 4.0](vuln-symfony/README.md#licence-of-the-source-excerpts).
