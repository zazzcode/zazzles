# Sample reports

[Project introduction](../../README.md) · [Hosted previews](https://zazzcode.github.io/zazzles/) · [Dependency Audit data and revisions](dependency-audit/README.md)

Start with Juice Shop to follow changes across two projects. Use Capital to compare a
recommendation with an unresolved assessment. Select an app’s name to open its home repository.
A dash means there is no published report for that product. The inventory column links to
an HTML view and the separate CycloneDX JSON. Both include packages without reported advisories.

| Application | Dependency Audit | CycloneDX | Code Scan | Scan data |
| --- | --- | --- | --- | --- |
| [Juice Shop](https://github.com/juice-shop/juice-shop) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](dependency-audit/juice-shop/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/juice-shop/findings.html) · [Notes](juice-shop/README.md) | [JSON](juice-shop/findings.json) · [SARIF](juice-shop/findings.sarif) |
| [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](dependency-audit/vuln-nextjs/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-nextjs/findings.html) · [Notes](vuln-nextjs/README.md) | [JSON](vuln-nextjs/findings.json) · [SARIF](vuln-nextjs/findings.sarif) |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/inventory.html) · [JSON](dependency-audit/vulnerable-symfony/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) · [Notes](vuln-symfony/README.md) | [JSON](vuln-symfony/findings.json) · [SARIF](vuln-symfony/findings.sarif) |
| [ThreatByte](https://github.com/anotherik/ThreatByte) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/inventory.html) · [JSON](dependency-audit/threatbyte/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) · [Notes](ThreatByte/README.md) | [JSON](ThreatByte/findings.json) · [SARIF](ThreatByte/findings.sarif) |
| [Capital](https://github.com/Checkmarx/capital) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](dependency-audit/capital/sbom.cdx.json) | — | — |
| [DVWA](https://github.com/digininja/DVWA) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/dvwa/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/dvwa/inventory.html) · [JSON](dependency-audit/dvwa/sbom.cdx.json) | [Report](https://zazzcode.github.io/zazzles/dvwa/findings.html) · [Notes](dvwa/README.md) | [JSON](dvwa/findings.json.gz) · [SARIF](dvwa/findings.sarif.gz) |
| [Damn Vulnerable GraphQL Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | [Report](https://zazzcode.github.io/zazzles/dependency-audit/dvga/report.html) | [Inventory](https://zazzcode.github.io/zazzles/dependency-audit/dvga/inventory.html) · [JSON](dependency-audit/dvga/sbom.cdx.json) | — | — |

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
Run `python3 docs/samples/inventory.py` to rebuild the seven inventory pages from the saved
SBOMs. Add `--check` to compare without writing.
For Code Scan, build Scan and use `python3 docs/samples/refresh.py --scan ./bin/scan`.
Add `--sample ThreatByte` to update one app. This reads saved JSON and writes HTML and
SARIF, including scoped reports. Keep the original judgments, dates and source attribution.
The November 27 and December 3, 2026 Scan examples have individual coverage notes.
Source excerpts belong to their upstream projects. VulnerableSymfony excerpts are licensed
under [CC BY-NC-SA 4.0](vuln-symfony/README.md#licence-of-the-source-excerpts).
