# Dependency Audit sample reports

[Audit guide](../../audit/README.md) · [All samples](../README.md) · [Read the SBOM](../../audit/guides/sbom.md)

Start with **Juice Shop**. Open **Split view**, select **Lockfile refresh** and follow
Root step 2 to its 18 instances or 17 packages. Switch to **Expandable rows** to compare
them. The totals below assume every proposed change succeeds. Actual results require verification.

| Project home and source revision | Input | Audit evidence | CycloneDX inventory | What to look for |
| --- | --- | --- | ---: | --- |
| [Juice Shop](https://github.com/juice-shop/juice-shop) · [`bbcf269`](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) | npm · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Findings](juice-shop/findings.json) · [Recommendations](juice-shop/remediation.json) | [1,879 components](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](juice-shop/sbom.cdx.json) | 11 changes cover 50 of 57 affected installations. Seven need a decision. |
| [Vulnerable Next.js](https://github.com/zazzcode/vuln-nextjs) · [`335a717`](https://github.com/zazzcode/vuln-nextjs/tree/335a717c9ac43b47595a4c78fdb44c80b9ee2fba) | pnpm · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [Findings](vuln-nextjs/findings.json) · [Recommendations](vuln-nextjs/remediation.json) | [528 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](vuln-nextjs/sbom.cdx.json) | Five proposed changes cover all 11 affected installations. |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) · [`086f81f`](https://github.com/Secureaks/VulnerableSymfony/tree/086f81f941501bd1170b249e01107ba99beb2962) | Composer · production and development | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/report.html) · [Findings](vulnerable-symfony/findings.json) · [Recommendations](vulnerable-symfony/remediation.json) | [131 components](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/inventory.html) · [JSON](vulnerable-symfony/sbom.cdx.json) | 22 actions include a PHP prerequisite. Three packages still need a decision. |
| [ThreatByte](https://github.com/anotherik/ThreatByte) · [`ede28f2`](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) | Python · pinned requirements | [Report](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) · [Findings](threatbyte/findings.json) · [Recommendations](threatbyte/remediation.json) | [5 components](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/inventory.html) · [JSON](threatbyte/sbom.cdx.json) | One package recommendation. Three assessments need investigation. |
| [Capital](https://github.com/Checkmarx/capital) · [`70c0bfd`](https://github.com/Checkmarx/capital/tree/70c0bfd93d83b266f8e85fb7b21509718b657ac0) | Python · excludes the Yarn frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [Findings](capital/findings.json) · [Recommendations](capital/remediation.json) | [16 components](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](capital/sbom.cdx.json) | Two package recommendations. One assessment needs investigation. |
| [DVWA](https://github.com/digininja/DVWA) · [`a1978a2`](https://github.com/digininja/DVWA/tree/a1978a2fed195acd093010af6395f86a281537ca) | Composer · API directory only | Inventory only | [6 components](https://zazzcode.github.io/zazzles/dependency-audit/dvwa/inventory.html) · [JSON](dvwa/sbom.cdx.json) | Inventory from the API lockfile. |
| [Damn Vulnerable GraphQL Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) · [`a961308`](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application/tree/a961308c02d1fb462b192681c336b0739e432da7) | Python · pinned requirements | Inventory only | [46 components](https://zazzcode.github.io/zazzles/dependency-audit/dvga/inventory.html) · [JSON](dvga/sbom.cdx.json) | Inventory from the Python requirements. |

## Apps with matching Code Scan reports

[ThreatByte](../ThreatByte/README.md) and [VulnerableSymfony](../vuln-symfony/README.md)
have both reports at the same revision. The [Juice Shop](../juice-shop/README.md) and
[Vulnerable Next.js](../vuln-nextjs/README.md) Scan reports use different revisions.
[DVWA](../dvwa/README.md) has a Scan report and an inventory of
`vulnerabilities/api/composer.lock`. Capital covers Python only. The GraphQL inventory
uses `requirements.txt`. Inventory alone gives no finding or remediation count.

## Read the evidence

The [three layouts](../../audit/guides/results.md#read-the-first-screen) show the same
evidence. Use the findings file for affected package versions and coverage. Open the
recommendations file for saved actions, constraints and unresolved searches.
[Investigate a decision](../../audit/agents/README.md#when-a-fix-needs-investigation).
The Python and Composer examples have no installation-level projections in these views.
Component totals in the SBOM include unaffected packages. Separate projects and scopes
can repeat a package version.

## Provenance

The five reports use real native tool results captured December 6–7, 2026 with remediation
recommendations enabled. [Evaluator 10](https://github.com/zazzcode/zazzles/commit/ed240597c017a6f8cbbf727daf2456695bf32097)
replayed saved inputs on December 11. The December 20 HTML refresh used the published
findings and verified companions offline. It made no new advisory queries. Two Juice Shop
runtime constraints are unavailable in the export. Raw run folders, trials and dependency
streams are absent. For actual remediation, supply the complete original Audit bundle.

From the repository root, run `go test -count=1 ./audit/cli -run TestAuditPlanningGallery`
to compare the reports. Add `-update` to regenerate HTML. The inventories were generated
separately from the linked revisions. For the five reports the source hashes match the
saved findings, with ThreatByte line endings normalized to LF.

To reproduce the inventories, point `ZAZZLES_SAMPLE_SOURCES` at a directory of local Git
repositories named after the seven sample folders. The test reads only the pinned files.
Run `go test -count=1 ./audit/internal/sbom -run TestSBOMGallery` to compare the resulting
bytes. Set `ZAZZLES_UPDATE_SBOMS=1` as well to replace the seven JSON files.
Then run `python3 docs/samples/inventory.py` to refresh the inventory pages. These pages
display package names, versions, scopes and sources from the SBOM alone.
