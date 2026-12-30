# Dependency Audit sample reports

[Audit guide](../../audit/README.md) · [All samples](../README.md) · [Read the SBOM](../../audit/guides/sbom.md)

Start with **juice-shop**. Open **Split view**, select **Lockfile refresh** and follow a
step to its instances and packages. Switch to **Expandable rows** to compare them. The totals
below assume every proposed change succeeds. Actual results require verification.

| Project home and source revision | Input | Audit evidence | CycloneDX inventory | What to look for |
| --- | --- | --- | ---: | --- |
| [juice-shop](https://github.com/juice-shop/juice-shop) · [`bbcf269`](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) | npm · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/remediation.json.html) | [1,879 components](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/inventory.html) · [JSON](juice-shop/sbom.cdx.json) | 12 changes cover 62 of 69 affected installations. Seven need a decision. |
| [vuln-nextjs](https://github.com/zazzcode/vuln-nextjs) · [`335a717`](https://github.com/zazzcode/vuln-nextjs/tree/335a717c9ac43b47595a4c78fdb44c80b9ee2fba) | pnpm · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/remediation.json.html) | [528 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/inventory.html) · [JSON](vuln-nextjs/sbom.cdx.json) | Five proposed changes cover all 10 affected installations. |
| [vuln-symfony](https://github.com/zazzcode/vuln-symfony) · [`086f81f`](https://github.com/zazzcode/vuln-symfony/tree/086f81f941501bd1170b249e01107ba99beb2962) | Composer · production and development | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/remediation.json.html) | [131 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-symfony/inventory.html) · [JSON](vuln-symfony/sbom.cdx.json) | 23 actions, starting with a PHP upgrade, cover 22 package locations. Seven remain open. |
| [ThreatByte](https://github.com/anotherik/ThreatByte) · [`ede28f2`](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) | Python · pinned requirements | [Report](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/remediation.json.html) | [5 components](https://zazzcode.github.io/zazzles/dependency-audit/ThreatByte/inventory.html) · [JSON](ThreatByte/sbom.cdx.json) | Three package upgrades give 3 of 4 affected packages a fixed release. One needs a decision. |
| [capital](https://github.com/Checkmarx/capital) · [`70c0bfd`](https://github.com/Checkmarx/capital/tree/70c0bfd93d83b266f8e85fb7b21509718b657ac0) | Python and Yarn · root and frontend | [Report](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/capital/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/capital/remediation.json.html) | [1,482 components](https://zazzcode.github.io/zazzles/dependency-audit/capital/inventory.html) · [JSON](capital/sbom.cdx.json) | Four Yarn changes cover 90 of 94 affected installations, and two upgrades cover 2 of 3 affected Python packages. Five need a decision. |
| [Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) · [`a961308`](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application/tree/a961308c02d1fb462b192681c336b0739e432da7) | Python · 46 PyPI pins only | [Report](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/remediation.json.html) | [46 components](https://zazzcode.github.io/zazzles/dependency-audit/Damn-Vulnerable-GraphQL-Application/inventory.html) · [JSON](Damn-Vulnerable-GraphQL-Application/sbom.cdx.json) | 12 upgrades cover 12 of 13 affected packages. One needs a decision. |
| [vuln-yarn-berry](https://github.com/zazzcode/vuln-yarn-berry) · [`f2d6f1c`](https://github.com/zazzcode/vuln-yarn-berry/tree/f2d6f1cc6a3f1d8390fe981b1b7548f79848bc0f) | Yarn 4 · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/remediation.json.html) | [15 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-berry/inventory.html) · [JSON](vuln-yarn-berry/sbom.cdx.json) | The run plans all 7 affected installations in 7 rows, one per planted case. This report covers 6 of them; [see why](#vuln-yarn-berry). |
| [vuln-yarn-classic](https://github.com/zazzcode/vuln-yarn-classic) · [`8430e79`](https://github.com/zazzcode/vuln-yarn-classic/tree/8430e794839efe2c513f3afd4e3910d8989a9d53) | Yarn 1 · workspace | [Report](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/report.html) · [Findings](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/findings.json.html) · [Recommendations](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/remediation.json.html) | [14 components](https://zazzcode.github.io/zazzles/dependency-audit/vuln-yarn-classic/inventory.html) · [JSON](vuln-yarn-classic/sbom.cdx.json) | The run plans all 6 affected installations in 6 rows. This report covers 5 of them; [see why](#vuln-yarn-classic). |

## Apps with matching Code Scan reports

[ThreatByte](../ThreatByte/README.md) and [vuln-symfony](../vuln-symfony/README.md)
have both reports at the same revision. The [juice-shop](../juice-shop/README.md) and
[vuln-nextjs](../vuln-nextjs/README.md) Scan reports use different revisions.
capital's Audit covers the Python requirements and the Yarn frontend.
The two Yarn samples have no Code Scan report.

## DVWA is a Code Scan sample only

We do not maintain a Dependency Audit sample for [DVWA](https://github.com/digininja/DVWA).
Its only package list is a small Composer project for the API, with six locked packages and few
or no known advisories, so an audit has little to show. DVWA's weaknesses are in its own code.
See the [DVWA Code Scan sample](../dvwa/README.md).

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

The first runs also read some advisories from the packages' own publishers, so their counts can
differ from the reports above. The runs of December 24 did not ask the publishers, so an advisory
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
sample's `expected-findings.json`, committed before the sample's first audit.
`go test -count=1 ./audit/cli -run TestYarnSampleCatalogs` matches the published findings
and recommendations with it.

The gallery rebuilds each report from the two public JSON files, without the run's raw
lockfile and usage scan. So these reports differ from the report of a run on the repository
in two ways:

- No row has a Yarn command ([#448](https://github.com/zazzcode/zazzles/issues/448)). The
  findings do not save the Yarn line, which Audit reads from the lockfile. The run's own
  report prints `Commands: Yarn 4` or `Commands: Yarn 1` and a command for each planned change.
- `node-serialize` needs a decision here, a replacement. The run plans its removal, because
  its usage scan found no reference to it, and the usage scan is not published
  ([#466](https://github.com/zazzcode/zazzles/issues/466)).

### vuln-yarn-berry

A Yarn 4.19.0 workspace with a `patch:` dependency and a `.yarnrc.yml` that sets a three-day
release-age gate. Its catalog is [expected-findings.json](vuln-yarn-berry/expected-findings.json).
The published report shows no Yarn commands
([#448](https://github.com/zazzcode/zazzles/issues/448)) and lists `node-serialize` as a decision
([#466](https://github.com/zazzcode/zazzles/issues/466)); see [Yarn samples](#yarn-samples).

**Provenance.** A fresh live audit on December 22, 2026 (UTC) of
[`f2d6f1c`](https://github.com/zazzcode/vuln-yarn-berry/tree/f2d6f1cc6a3f1d8390fe981b1b7548f79848bc0f),
with the Audit build
[`255e5e5`](https://github.com/zazzcode/zazzles/commit/255e5e59c47b371ea035ee3f0017b72e663ac0a5),
evaluator version 13 and OSV-Scanner 2.7.1. The
checkout was installed by Yarn 4.19.0 from
Corepack, with `yarn install --immutable` and scripts off. No `.npmrc`, `.yarnrc` or
`.yarnrc.yml` in the home directory or above the checkout set a registry or a gate.

**What the run planned.** All 7 affected installations, in 7 rows, with Yarn 4 commands:

- upgrades of `ws` and of the development dependency `minimist`, each in its member;
- one upgrade of `json5` that edits both members that declare it; the other member's row
  points to it;
- a parent upgrade of `cookie-parser` to 1.4.7 in `shared`, which clears `cookie` for all three
  members;
- an override of `path-to-regexp` to 1.9.0 in `resolutions`;
- a lockfile refresh of `ansi-regex` inside its parent's range, with `yarn up -R`;
- the removal of the unused `node-serialize`, which has no fixed release.

The release-age policy is 4,320 minutes from `.yarnrc.yml`. The run finds nothing beyond the
catalog. Besides the planted limit for the patched copy of `escape-html`, it records that
repository discovery skipped 2 directories: the checkout's `.git` and `node_modules`.

### vuln-yarn-classic

A Yarn 1.22.22 workspace whose root has a development dependency on a local package,
`file:./tools/manifest-check`. Audit follows that package as part of the Yarn project. It has
no refresh case, because Yarn 1 has no command for an in-range refresh. Its catalog is
[expected-findings.json](vuln-yarn-classic/expected-findings.json). The published report shows
no Yarn commands ([#448](https://github.com/zazzcode/zazzles/issues/448)) and lists
`node-serialize` as a decision ([#466](https://github.com/zazzcode/zazzles/issues/466)); see
[Yarn samples](#yarn-samples).

**Provenance.** A fresh live audit on December 22, 2026 (UTC) of
[`8430e79`](https://github.com/zazzcode/vuln-yarn-classic/tree/8430e794839efe2c513f3afd4e3910d8989a9d53),
with the same Audit build, evaluator and OSV-Scanner version.
The checkout was installed by Yarn
1.22.22 from Corepack, with `yarn install --frozen-lockfile --ignore-scripts`. No settings file
in the home directory or above the checkout set a registry or a gate.

**What the run planned.** All 6 affected installations, in 6 rows, with Yarn 1 commands: the
same upgrades, parent upgrade, override and removal as vuln-yarn-berry. No release-age policy
is declared. The run finds nothing beyond the catalog, and records that repository discovery
skipped 4 directories: the checkout's `.git` and three `node_modules`.

## Provenance

All eight reports come from fresh live audits on December 22, 2026 (UTC), at the linked
revisions, by the Audit build
[`255e5e5`](https://github.com/zazzcode/zazzles/commit/255e5e59c47b371ea035ee3f0017b72e663ac0a5)
with evaluator version 13. Each audit repeats the previous published capture: the same
revision, install state, roots and options. They ran with all scopes, remediation
recommendations, artifact inspection and live advisory queries. The two
[Yarn samples](#yarn-samples) ran the same way; their sections give their provenance and the
differences between their runs and these reports. The npm and pnpm runs also checked package
publication activity in the registry. [What changed](#what-changed-in-the-december-22-recaptures)
since the previous captures. vuln-symfony is the zazzcode fork of
[Secureaks/VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony) at the same
revision. capital's run gives Yarn 1
commands for two upgrades and 11 of the 20 packages in the override set. Yarn 1 has no command
for the refresh. The report here shows no Yarn commands, because the gallery renders it from
the published JSON, without the lockfile that tells Audit which Yarn version the project uses.
The upstream Damn-Vulnerable-GraphQL-Application requirements include an unpinned Git
dependency that Audit cannot audit. Its report covers a projection at `e6210a6` that keeps the
46 PyPI pins from upstream `a961308` and drops that one line. The raw run folder, trials
and dependency stream are not published. For actual remediation, run Audit on the application.

**Findings** and **Recommendations** open indented, searchable JSON views. Use their
download links for the exact original bytes and matching digests. Rebuild the views with
`python3 -B docs/samples/format_json.py` or add `--check` to verify them offline.

From the repository root, run `go test -count=1 ./audit/cli -run TestAuditPlanningGallery`
to compare the reports. Add `-update` to regenerate HTML. The inventories were generated
separately from the linked revisions. Except for the Damn-Vulnerable-GraphQL-Application projection, the source hashes
match the saved findings, with ThreatByte line endings normalized to LF.

To reproduce the inventories, point `ZAZZLES_SAMPLE_SOURCES` at a directory of local Git
repositories named after the eight sample folders, which use the repository names. The test reads only the pinned files.
Run `go test -count=1 ./audit/internal/sbom -run TestSBOMGallery` to compare the resulting
bytes. Set `ZAZZLES_UPDATE_SBOMS=1` as well to replace the eight JSON files.
Then run `python3 docs/samples/inventory.py` to refresh the inventory pages. These pages
display package names, versions, scopes and sources from the SBOM alone.

## What changed in the December 22 recaptures

The recaptures audit the same revisions with the same install state. Each table compares
the previous published run with the new one. Advisory sets and occurrences are the
`findings.json` totals.

**juice-shop** (previous run `1ccfef2`, December 20):

| Area | Previous | New | Cause |
| --- | --- | --- | --- |
| Package versions, advisory sets, occurrences | 58, 161, 193 | 59, 162, 193 | Upstream advisory changes on December 21: GHSA-c6wh-w8c3-cv3g (glob) now affects only `>= 14.0.0`, so the four glob 7.2.3 copies are no longer affected, and glob 10.5.0 loses this advisory while other advisories keep it affected. GHSA-f27v-pv5m-c5g6 now reports http-cache-semantics 4.2.0 (two copies) and GHSA-wp8c-jm64-5g84 reports parse5 8.0.1 in the frontend. |
| Affected installations, planned, changes | 70, 63, 13 | 69, 62, 12 | The joint upgrade of `ai` to 7.1.15 and `@ai-sdk/openai-compatible` to 2.0.96 no longer covers `undici` 5.29.0 and `@fastify/busboy` 2.1.1. They move to the override set, to 6.29.2 and 3.2.7. |
| Joint upgrade | Covers 2 installations | `unknown`, `projection_metadata_incomplete` | Release timing. `ai` 7.1.17, published about 17 hours before the run, was under the 24-hour floor and took the last of `ai`'s evaluated targets (`release_too_new`), so no `ai` 7.x release was projected and `@vercel/oidc` was never fetched. The joint check reads only package data the run already fetched. Re-evaluating the previous run with the new build gives its original plan unchanged. Feature [#472](https://github.com/zazzcode/zazzles/issues/472) tracks this. |
| Frontend refresh | 5 installations | 6 | The parse5 refresh; four more direct dependencies point to it. |
| Targets | tar 8.1.10, minimatch 11.0.19, vite 8.4.4 | 8.1.12, 11.0.20, 8.4.5 | New releases older than the 24-hour floor. |
| Other | | | npm renumbered two advisory IDs (handlebars, tar). With glob gone, npm's own fix hints for glob 10.5.0, minimatch and uuid name sqlite3 and sequelize instead of nyc, two nyc joint sets are gone, and the reconciled plan count drops from 3 to 1. Dates, EPSS percentiles and package activity also changed. |

**vuln-nextjs** (previous run `1ccfef2`, December 20):

| Area | Previous | New | Cause |
| --- | --- | --- | --- |
| Package versions, advisory sets, occurrences | 12, 80, 109 | 10, 79, 107 | The same glob advisory change: glob 7.1.7 and 7.2.3, both development, are no longer affected. |
| Affected installations, changes | 12, 6 | 10, 5 | The `eslint-config-next` 13.4.19 to 15.5.31 row is gone: its only extra clear was glob 7.1.7. cross-spawn is still cleared by the lockfile refresh, and the override set drops glob 7.2.3 (4 clears to 3). The `eslint` and `eslint-config-next` joint reason changes from `peer_incompatible` to `no_trial_release`. |
| Targets | dompurify 3.5.1, minimatch 11.0.19 | 3.5.2, 11.0.20 | New releases older than the 24-hour floor. |
| Other | | | Dates, EPSS percentiles and package activity. |

**vuln-yarn-berry and vuln-yarn-classic** (previous run `dbbf68e`, earlier the same day): the
findings and recommendations are unchanged. Only the dates, the build and the digest of one
saved input changed; that input records OSV-Scanner's temporary path.

**vuln-symfony** (previous run `1ccfef2`, December 20):

| Area | Previous | New | Cause |
| --- | --- | --- | --- |
| Package versions, advisory sets, occurrences | 29, 131, 131 | 29, 135, 135 | Packagist reported four new `twig/twig` advisories on December 21 (one high, one moderate and two low), fixed in 3.32.1. |
| Twig target | 3.31.1 | 3.32.1 | The new advisories. The plan still has 23 actions and seven open items. |
| Other | | | Dates, EPSS percentiles, and NVD has no record yet for some new CVEs. |

**capital** (previous run `c625adb`, earlier the same day): the recommendations are
byte-identical. In the findings, two `node-forge` advisories swap places, and dates and EPSS
percentiles changed; so did the digests of the saved pip-audit and OSV-Scanner outputs.

**ThreatByte and Damn-Vulnerable-GraphQL-Application** (previous runs `1ccfef2`,
December 20): the recommendations are byte-identical. Only dates, EPSS percentiles, the build
and the digest of the saved pip-audit output changed. The Damn-Vulnerable-GraphQL-Application
inventory stays the one generated from upstream `a961308`, not the run's SBOM of the projection.
