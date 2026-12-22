# Dependency Audit sample reports

[Audit guide](../../audit/README.md) · [All samples](../README.md) · [Read the SBOM](../../audit/guides/sbom.md)

Start with **juice-shop**. Open **Split view**, select **Lockfile refresh** and follow a
step to its instances and packages. Switch to **Expandable rows** to compare them. The totals
below assume every proposed change succeeds. Actual results require verification.

| Project home and source revision | Input | Audit evidence | CycloneDX inventory | What to look for |
| --- | --- | --- | ---: | --- |
| [juice-shop](https://github.com/juice-shop/juice-shop) · [`bbcf269`](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) | npm · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/remediation.json.html) | [1,879 components](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](juice-shop/sbom.cdx.json) | 13 changes cover 63 of 70 affected installations. Seven need a decision. |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) · [`335a717`](https://github.com/zazzcode/vuln-nextjs/tree/335a717c9ac43b47595a4c78fdb44c80b9ee2fba) | pnpm · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/remediation.json.html) | [528 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](vuln-nextjs/sbom.cdx.json) | Six proposed changes cover all 12 affected installations. |
| [vuln-symfony](https://github.com/zazzcode/vuln-symfony) · [`086f81f`](https://github.com/zazzcode/vuln-symfony/tree/086f81f941501bd1170b249e01107ba99beb2962) | Composer · production and development | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/remediation.json.html) | [131 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/inventory.html) · [JSON](vuln-symfony/sbom.cdx.json) | 23 actions, starting with a PHP upgrade, cover 22 package locations. Seven remain open. |
| [ThreatByte](https://github.com/anotherik/ThreatByte) · [`ede28f2`](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) | Python · pinned requirements | [Report](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/remediation.json.html) | [5 components](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/inventory.html) · [JSON](ThreatByte/sbom.cdx.json) | Three package upgrades give 3 of 4 affected packages a fixed release. One needs a decision. |
| [capital](https://github.com/Checkmarx/capital) · [`70c0bfd`](https://github.com/Checkmarx/capital/tree/70c0bfd93d83b266f8e85fb7b21509718b657ac0) | Python and Yarn · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/capital/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/capital/remediation.json.html) | [1,482 components](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](capital/sbom.cdx.json) | Four Yarn changes cover 90 of 94 affected installations, and two upgrades cover 2 of 3 affected Python packages. Five need a decision. |
| [DVWA](https://github.com/digininja/DVWA) · [`a1978a2`](https://github.com/digininja/DVWA/tree/a1978a2fed195acd093010af6395f86a281537ca) | Composer · API directory only | [Report](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/remediation.json.html) | [6 components](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/inventory.html) · [JSON](DVWA/sbom.cdx.json) | A PHP upgrade and one refresh cover the affected package. |
| [Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) · [`a961308`](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application/tree/a961308c02d1fb462b192681c336b0739e432da7) | Python · 46 PyPI pins only | [Report](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/remediation.json.html) | [46 components](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/inventory.html) · [JSON](Damn-Vulnerable-GraphQL-Application/sbom.cdx.json) | 12 upgrades cover 12 of 13 affected packages. One needs a decision. |

## Apps with matching Code Scan reports

[ThreatByte](../ThreatByte/README.md) and [vuln-symfony](../vuln-symfony/README.md)
have both reports at the same revision. The [juice-shop](../juice-shop/README.md) and
[vuln-nextjs](../vuln-nextjs/README.md) Scan reports use different revisions.
[DVWA](../dvwa/README.md) Scan and Audit use the same upstream revision; Audit covers the
API Composer project. capital's Audit covers the Python requirements and the Yarn frontend.

## Read the evidence

The [three layouts](../../audit/guides/results.md#read-the-first-screen) show the same
evidence. Use the findings file for affected package versions and coverage. Open the
recommendations file for saved actions, constraints and unresolved searches.
[Investigate a decision](../../audit/agents/README.md#when-a-fix-needs-investigation).
The Python and Composer projects have no installation-level projections in these views.
Component totals in the SBOM include unaffected packages. Separate projects and scopes
can repeat a package version.

## Provenance

Six reports come from fresh live audits on December 20, 2026, and capital's from one on
December 22, 2026 (UTC), at the linked revisions. They ran with all scopes, remediation
recommendations, artifact inspection and live advisory queries. The npm and pnpm runs also
checked package publication activity in the registry. The Audit build was
[`1ccfef2`](https://github.com/zazzcode/zazzles/commit/1ccfef2ef816a46c7e7322e59d72ae18d1c43a8d),
and for capital
[`c625adb`](https://github.com/zazzcode/zazzles/commit/c625adb381d81cf45d526b0722bc69a98d2b6048),
which also writes Yarn commands. vuln-symfony is the zazzcode fork of
[Secureaks/VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) at the same
revision. The DVWA audit covers the API Composer project only. capital's run gives Yarn 1
commands for two upgrades and 11 of the 20 packages in the override set. Yarn 1 has no command
for the refresh. The report here shows no Yarn commands, because the gallery renders it from
the published JSON, without the lockfile that tells Audit which Yarn version the project uses.
The upstream Damn-Vulnerable-GraphQL-Application requirements include an unpinned Git
dependency that Audit cannot audit. Its report covers a projection at `e6210a6` that keeps the
46 PyPI pins from upstream `a961308` and drops that one line. On December 21, 2026, the other six samples were
re-evaluated from their saved runs with `ingest --raw --reevaluate` by the evaluator version 12
build at
[`3b4e28b`](https://github.com/zazzcode/zazzles/commit/3b4e28b2062c397e74651b10e0f12bbfdd1697b7).
`remediation.json` was identical apart from `candidate_evaluation_version`, and `findings.json`
changed only in its remediation digest. Each run keeps its original `generated_at`. capital's
fresh run used evaluator version 12. The raw run folder, trials and dependency
stream are not published. For actual remediation, run Audit on the application.

**Findings** and **Recommendations** open indented, searchable JSON views. Use their
download links for the exact original bytes and matching digests. Rebuild the views with
`python3 -B docs/samples/format_json.py` or add `--check` to verify them offline.

From the repository root, run `go test -count=1 ./audit/cli -run TestAuditPlanningGallery`
to compare the reports. Add `-update` to regenerate HTML. The inventories were generated
separately from the linked revisions. Except for the Damn-Vulnerable-GraphQL-Application projection, the source hashes
match the saved findings, with ThreatByte line endings normalized to LF.

To reproduce the inventories, point `ZAZZLES_SAMPLE_SOURCES` at a directory of local Git
repositories named after the seven sample folders, which use the repository names. The test reads only the pinned files.
Run `go test -count=1 ./audit/internal/sbom -run TestSBOMGallery` to compare the resulting
bytes. Set `ZAZZLES_UPDATE_SBOMS=1` as well to replace the seven JSON files.
Then run `python3 docs/samples/inventory.py` to refresh the inventory pages. These pages
display package names, versions, scopes and sources from the SBOM alone.
