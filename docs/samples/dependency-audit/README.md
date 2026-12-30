# Dependency Audit sample reports

[Audit guide](../../audit/README.md) · [All samples](../README.md) · [Read the SBOM](../../audit/guides/sbom.md)

Start with **juice-shop**. Open **Split view**, select **Lockfile refresh** and follow a
step to its instances and packages. Switch to **Expandable rows** to compare them. The totals
below assume every proposed change succeeds. Actual results require verification.

| Project home and source revision | Input | Audit evidence | CycloneDX inventory | What to look for |
| --- | --- | --- | ---: | --- |
| [juice-shop](https://github.com/juice-shop/juice-shop) · [`bbcf269`](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) | npm · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/remediation.json.html) | [1,879 components](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](juice-shop/sbom.cdx.json) | 16 changes cover 98 of 108 affected installations. Ten need a decision. |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) · [`aeae20a`](https://github.com/zazzcode/vuln-nextjs/tree/aeae20a12b7fd100f96c43a4cdd86e374bec613c) | pnpm · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/remediation.json.html) | [528 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](vuln-nextjs/sbom.cdx.json) | Five changes cover all 16 affected installations. |
| [vuln-symfony](https://github.com/zazzcode/vuln-symfony) · [`086f81f`](https://github.com/zazzcode/vuln-symfony/tree/086f81f941501bd1170b249e01107ba99beb2962) | Composer · production and development | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/remediation.json.html) | [131 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/inventory.html) · [JSON](vuln-symfony/sbom.cdx.json) | 22 actions, starting with a PHP upgrade, cover 21 of 30 affected packages. Nine need a decision. |
| [ThreatByte](https://github.com/anotherik/ThreatByte) · [`ede28f2`](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) | Python · pinned requirements | [Report](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/remediation.json.html) | [5 components](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/inventory.html) · [JSON](ThreatByte/sbom.cdx.json) | Four upgrades cover all 4 affected packages. |
| [capital](https://github.com/Checkmarx/capital) · [`70c0bfd`](https://github.com/Checkmarx/capital/tree/70c0bfd93d83b266f8e85fb7b21509718b657ac0) | Python and Yarn · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/capital/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/capital/remediation.json.html) | [1,482 components](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](capital/sbom.cdx.json) | Three Yarn changes cover 97 of 103 affected installations. Three upgrades cover all 3 affected Python packages. Six installations need a decision. |
| [Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) · [`a961308`](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application/tree/a961308c02d1fb462b192681c336b0739e432da7) | Python · 46 PyPI pins | [Report](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/remediation.json.html) | [46 components](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/inventory.html) · [JSON](Damn-Vulnerable-GraphQL-Application/sbom.cdx.json) | 14 upgrades cover all 14 affected packages. The report names the one Git dependency that Audit cannot audit. |
| [vulnapp-python](https://github.com/AquilaX-AI/vulnapp-python) · [`700c477`](https://github.com/AquilaX-AI/vulnapp-python/tree/700c477dd9ce5997a1e891dfc112487ae5027a57) | Python · root and portal | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/remediation.json.html) | [22 components](https://zazzcode.github.io/zazzles/dependency-audit/vulnapp-python/inventory.html) · [JSON](vulnapp-python/sbom.cdx.json) | Two projects in one repository. Nine upgrades cover 9 of 10 affected packages. One needs a decision. |
| [vuln-django-play-plus](https://github.com/zazzcode/vuln-django-play-plus) · [`c0a1e6e`](https://github.com/zazzcode/vuln-django-play-plus/tree/c0a1e6eaea08c5eea4dff543e91f60d3d80bcd73) | Python · root and sca | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/remediation.json.html) | [68 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-django-play-plus/inventory.html) · [JSON](vuln-django-play-plus/sbom.cdx.json) | Two of the three requirements files in the root include the third. The report names the line without an exact version. |
| [vuln-yarn-berry](https://github.com/zazzcode/vuln-yarn-berry) · [`f2d6f1c`](https://github.com/zazzcode/vuln-yarn-berry/tree/f2d6f1cc6a3f1d8390fe981b1b7548f79848bc0f) | Yarn 4 · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/remediation.json.html) | [15 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/inventory.html) · [JSON](vuln-yarn-berry/sbom.cdx.json) | One planted case for each way to repair a Yarn 4 project. The report covers 6 of 7; [see why](#yarn-samples). |
| [vuln-yarn-classic](https://github.com/zazzcode/vuln-yarn-classic) · [`8430e79`](https://github.com/zazzcode/vuln-yarn-classic/tree/8430e794839efe2c513f3afd4e3910d8989a9d53) | Yarn 1 · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/remediation.json.html) | [14 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/inventory.html) · [JSON](vuln-yarn-classic/sbom.cdx.json) | The same for Yarn 1. The report covers 5 of 6; [see why](#yarn-samples). |
| [DVWA](https://github.com/digininja/DVWA) · [`a1978a2`](https://github.com/digininja/DVWA/tree/a1978a2fed195acd093010af6395f86a281537ca) | Composer · one small API project | [Report](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/remediation.json.html) | [6 components](https://zazzcode.github.io/zazzles/dependency-audit/DVWA/inventory.html) · [JSON](DVWA/sbom.cdx.json) | Very few packages: one of six is affected. DVWA's weaknesses are in [its own code](../dvwa/README.md). |

## Apps with matching Code Scan reports

These have both reports at the same revision: [ThreatByte](../ThreatByte/README.md), [vuln-symfony](../vuln-symfony/README.md),
[vuln-nextjs](../vuln-nextjs/README.md), [capital](../capital/README.md), [vulnapp-python](../vulnapp-python/README.md)
and [DVWA](../dvwa/README.md).
The reports of [juice-shop](../juice-shop/README.md) and [vuln-django-play-plus](../vuln-django-play-plus/README.md) use
different revisions. capital's Audit covers the Python requirements and the Yarn frontend.
The two Yarn samples have no Code Scan report.

## OSTE-Vulnerable-Web-Application has no packages

[OSTE-Vulnerable-Web-Application](https://github.com/OSTEsayed/OSTE-Vulnerable-Web-Application) is plain PHP without a package
manifest. An audit on 2026-12-30 found no project to audit, so there is no report or upgrade plan.
See the [sample notes](../OSTE-Vulnerable-Web-Application/README.md#status).

## Results after remediation

Coding agents remediated four of these applications with the
[Remediation Framework](../../agent/README.md) in separate test repositories. The table compares
Audit's first run with a run on the last draft pull request of each, on December 24, 2026 (UTC),
with all dependency scopes. On that date the pull requests were drafts, and nothing was merged.

| Application | Affected package versions, before | Advisories, before | After | Last draft, with the overview | Still open |
| --- | ---: | ---: | --- | --- | --- |
| vuln-nextjs | 11 | 77 | None reported | [#6](https://github.com/zazzcode/vuln-nextjs-test/pull/6) | Nothing known |
| vuln-symfony | 29 | 127 | None reported | [#8](https://github.com/zazzcode/VulnerableSymfony-test/pull/8) | Two Twig advisories need a change in the application's own code |
| Damn-Vulnerable-GraphQL-Application | 14 | 60 | None reported; not fully audited | [#11](https://github.com/zazzcode/Damn-Vulnerable-GraphQL-Application-test/pull/11) | A PyJWT advisory about weak keys needs a change in the application's code and a new key; Audit cannot check one Git dependency |
| vuln-yarn-berry | 7 | 10 | None reported | [#6](https://github.com/zazzcode/vuln-yarn-berry-test/pull/6) | The application needs size limits for incoming data; `page` contains an old copy of path-to-regexp that the API does not load |

Each advisory counts once for each application, as under "Security advisories" in the reports above.
The drafts count in their own way, so their totals can differ.

The counts can also differ from the reports above, which are from a later date. The runs of December 24 did not ask the packages'
own publishers, so an advisory
that only a publisher lists would be missing. The linked drafts say what was checked there.

"None reported" covers the installed package versions. It does not cover weaknesses in the
application's own code.

## Read the evidence

The [three layouts](../../audit/guides/results.md#read-the-first-screen) show the same
evidence. Use the findings file for affected package versions and coverage. Open the
recommendations file for saved actions, constraints and unresolved searches.
[Investigate a decision](../../audit/agents/README.md#when-a-fix-needs-investigation).
The Python and Composer projects have no installation-level projections in these views.
Component totals in the SBOM include unaffected packages. Separate projects and scopes
can repeat a package version.

## Yarn samples

zazzcode built vuln-yarn-berry and vuln-yarn-classic as small Yarn workspaces that are
vulnerable on purpose: a private root and three members, `packages/api`, `packages/shared` and
`packages/web`, with `resolutions` at the root. Each plants one vulnerable package for every
remediation path Audit plans for its Yarn line. The planted findings are recorded in each
sample's `expected-findings.json`, committed before the sample's first audit. New advisories
raised the fixed version of `ws` there from 8.23.0 to 8.23.4 on December 30, 2026.
`go test -count=1 ./audit/cli -run TestYarnSampleCatalogs` matches the published findings
and recommendations with it.

The gallery rebuilds each report from the two public JSON files, without the run's raw
lockfile and usage scan. So these reports differ from the report of a run on the repository
in two ways:

- No row has a Yarn command ([#448](https://github.com/zazzcode/zazzles/issues/448)). The
  findings do not save the Yarn line, which Audit reads from the lockfile. The run's own
  report prints `Commands: Yarn 4` or `Commands: Yarn 1`.
- `node-serialize` needs a decision here, a replacement. The run plans its removal, because
  its usage scan found no reference to it, and the usage scan is not published
  ([#466](https://github.com/zazzcode/zazzles/issues/466)).

### vuln-yarn-berry

A Yarn 4.19.0 workspace with a `patch:` dependency and a `.yarnrc.yml` that sets a three-day
release-age gate. Its catalog is [expected-findings.json](vuln-yarn-berry/expected-findings.json).
The published report shows no Yarn commands
([#448](https://github.com/zazzcode/zazzles/issues/448)) and lists `node-serialize` as a decision
([#466](https://github.com/zazzcode/zazzles/issues/466)); see [Yarn samples](#yarn-samples).

**Provenance.** The live audit of December 30, 2026 (UTC) under [Provenance](#provenance), of
[`f2d6f1c`](https://github.com/zazzcode/vuln-yarn-berry/tree/f2d6f1cc6a3f1d8390fe981b1b7548f79848bc0f).
The checkout was installed by Yarn 4.19.0 from
Corepack, with `yarn install --immutable` and scripts off. No `.npmrc`, `.yarnrc` or
`.yarnrc.yml` in the home directory or above the checkout set a registry or a gate.

**What the run planned.** All 7 affected installations, in 7 rows, with Yarn 4 commands:

- upgrades of `ws` to 8.23.4 and of the development dependency `minimist`, each in its member;
- one upgrade of `json5` that edits both members that declare it; the other member's row
  points to it;
- a parent upgrade of `cookie-parser` to 1.4.7 in `shared`, which clears `cookie` for all three
  members;
- an override of `path-to-regexp` to 1.9.0 in `resolutions`;
- a lockfile refresh of `ansi-regex` inside its parent's range, with `yarn up -R`;
- the removal of the unused `node-serialize`, which has no fixed release.

The release-age policy is 4,320 minutes from `.yarnrc.yml`. Beyond the catalog, the run finds four new advisories of `ws`,
and 8.23.4 fixes them all. Besides the planted limit for the patched copy of `escape-html`, it records that
repository discovery skipped 2 directories: the checkout's `.git` and `node_modules`.

### vuln-yarn-classic

A Yarn 1.22.22 workspace whose root has a development dependency on a local package,
`file:./tools/manifest-check`. Audit follows that package as part of the Yarn project. It has
no refresh case, because Yarn 1 has no command for an in-range refresh. Its catalog is
[expected-findings.json](vuln-yarn-classic/expected-findings.json). The published report shows
no Yarn commands ([#448](https://github.com/zazzcode/zazzles/issues/448)) and lists
`node-serialize` as a decision ([#466](https://github.com/zazzcode/zazzles/issues/466)); see
[Yarn samples](#yarn-samples).

**Provenance.** The live audit of December 30, 2026 (UTC) under [Provenance](#provenance), of
[`8430e79`](https://github.com/zazzcode/vuln-yarn-classic/tree/8430e794839efe2c513f3afd4e3910d8989a9d53).
The checkout was installed by Yarn
1.22.22 from Corepack, with `yarn install --frozen-lockfile --ignore-scripts`. No settings file
in the home directory or above the checkout set a registry or a gate.

**What the run planned.** All 6 affected installations, in 6 rows, with Yarn 1 commands: the
same upgrades, parent upgrade, override and removal as vuln-yarn-berry. No release-age policy
is declared. Beyond the catalog, the run finds the same four new advisories of `ws`. It records that repository discovery
skipped 4 directories: the checkout's `.git` and three `node_modules`.

## Provenance

All eleven reports come from live audits on December 30, 2026 (UTC), at the linked revisions, by the Audit build
[`7e0dce3`](https://github.com/zazzcode/zazzles/commit/7e0dce33f6a8dfe8105f99e6cf0c6d192613e7e0) with evaluator version 15. They ran with all scopes,
remediation recommendations, package freshness, artifact inspection and the advisories of the packages' own publishers.
Nothing was installed or changed in the applications. Two runs end with exit code 3, because Audit could not audit every
line: Damn-Vulnerable-GraphQL-Application has a Git dependency, and vuln-django-play-plus a package without an exact version.
[What changed](#what-changed-on-december-30) since the previous reports.

vuln-symfony is the zazzcode fork of
[Secureaks/VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) at the same revision. The gallery draws each report from
the published JSON, without the lockfile, so capital's report shows no Yarn commands. The raw run folders and
dependency streams are not published. For actual remediation, run Audit on the application.

**Findings** and **Recommendations** open indented, searchable JSON views. Use their
download links for the exact original bytes and matching digests. Rebuild the views with
`python3 -B docs/samples/format_json.py` or add `--check` to verify them offline.

From the repository root, run `go test -count=1 ./audit/cli -run TestAuditPlanningGallery`
to compare the reports. Add `-update` to regenerate HTML. The inventories are those of the runs.

To reproduce the inventories, point `ZAZZLES_SAMPLE_SOURCES` at a directory of local Git
repositories named after the eleven sample folders, which use the repository names. The test reads only the pinned files, and their
checksums match the saved findings.
Run `go test -count=1 ./audit/internal/sbom -run TestSBOMGallery` to compare the resulting
bytes. Set `ZAZZLES_UPDATE_SBOMS=1` as well to replace the eleven JSON files.
Then run `python3 docs/samples/inventory.py` to refresh the inventory pages. These pages
display package names, versions, scopes and sources from the SBOM alone.

## What changed on December 30

The table gives the affected package versions, advisory sets and occurrences, as in the totals of `findings.json`.

| Application | December 22 | December 30 |
| --- | --- | --- |
| juice-shop | 59, 162, 193 | 91, 271, 350 |
| vuln-nextjs | 10, 79, 107 | 16, 106, 138 |
| vuln-symfony | 29, 135, 135 | 30, 146, 146 |
| ThreatByte | 4, 22, 22 | 4, 23, 23 |
| capital | 97, 235, 286 | 106, 309, 378 |
| Damn-Vulnerable-GraphQL-Application | 13, 56, 56 | 14, 60, 60 |
| vulnapp-python | New sample | 10, 30, 30 |
| vuln-django-play-plus | New sample | 11, 88, 107 |
| vuln-yarn-berry | 7, 10, 10 | 7, 14, 14 |
| vuln-yarn-classic | 6, 9, 9 | 6, 13, 13 |
| DVWA | New sample | 1, 2, 2 |

The new counts are higher for two reasons: advisories published since then, and advisories that only a package's publisher
lists, which the runs of December 22 did not ask for. vuln-nextjs is at a newer revision. For
Damn-Vulnerable-GraphQL-Application the earlier report covered a copy without the Git dependency. The new one covers the
application itself.
