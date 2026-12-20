# Dependency Audit sample reports

[Dependency Audit guide](../../audit/README.md) · [Sample results](../README.md)

The [fresh native reports](#fresh-native-advisory-observations) show which libraries the six
public targets' package managers and advisory scanners flagged on December 11. The main
gallery uses the original captured inputs to compare remediation plans.

Start with **Juice Shop**. Its 57 affected instances span two projects. The 11 proposed
changes would clear 50 instances and leave seven decisions if all steps succeed.
Select **Split view**, open **Lockfile refresh** and follow Root step 2 to its 18 instances
or 17 packages. Switch to **Expandable rows** to compare the matches.

The five application reports use the [three offline layouts](../../audit/guides/results.md#read-the-first-screen).
The Next.js plan covers all 11 affected instances. For VulnerableSymfony, ThreatByte and
Capital, open **Proposed remediation plan**. Symfony records 22 actions including a PHP
prerequisite, with three package decisions. ThreatByte has one package recommendation
and three unresolved assessments. Capital has two recommendations and one decision.
These counts refer to package evidence. Installation projections are unavailable.

The findings JSON lists the
affected libraries and advisories. The remediation companion includes the project's
dependency graph, controller recommendations and consolidated plan when available.
The HTML links point to GitHub Pages after the samples merge into `stage`. For a local
preview, open the report from its sample directory.

## Apps with matching Code Scan reports

ThreatByte and VulnerableSymfony use matching upstream revisions in both tools. Juice Shop's
Audit report uses a later upstream revision with committed lockfiles.

| Application | Input and coverage | Reports |
| --- | --- | --- |
| [OWASP Juice Shop](https://github.com/juice-shop/juice-shop/tree/bbcf269708853b5b0456566e66f812e9104117cc) · Node.js | npm 12.2.0 on the root and Angular frontend `package-lock.json` files, including production and development packages. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/juice-shop/report.html) · [Audit JSON](juice-shop/findings.json) · [Copy and candidate evidence](juice-shop/remediation.json) · [Code Scan](https://zazzcode.github.io/zazzles/juice-shop/findings.html) |
| [ThreatByte](https://github.com/anotherik/ThreatByte/tree/ede28f27e7e5061866a67b19b6088df4dd11c569) · Python | pip-audit 2.10.1 on the packages pinned in `requirements.txt`. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/threatbyte/report.html) · [Audit JSON](threatbyte/findings.json) · [Candidate evidence](threatbyte/remediation.json) · [Code Scan](https://zazzcode.github.io/zazzles/ThreatByte/findings.html) |
| [VulnerableSymfony](https://github.com/Secureaks/VulnerableSymfony/tree/086f81f941501bd1170b249e01107ba99beb2962) · PHP | Composer 2.11.3 on `composer.lock`. Covers 96 production and 35 development packages, including transitive packages. | [Audit HTML](https://zazzcode.github.io/zazzles/dependency-audit/vulnerable-symfony/report.html) · [Audit JSON](vulnerable-symfony/findings.json) · [Candidate evidence](vulnerable-symfony/remediation.json) · [Code Scan](https://zazzcode.github.io/zazzles/vuln-symfony/findings.html) |

## Additional Audit examples

| Sample | Input and coverage | Reports |
| --- | --- | --- |
| vuln-nextjs | pnpm 11.25.0 on `pnpm-lock.yaml`. Production and development, direct and transitive dependencies. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/vuln-nextjs/report.html) · [JSON](vuln-nextjs/findings.json) · [Copy and candidate evidence](vuln-nextjs/remediation.json) |
| Capital | pip-audit 2.10.1 on `requirements.txt`. The Yarn frontend is outside this Python-only run. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/capital/report.html) · [JSON](capital/findings.json) · [Candidate evidence](capital/remediation.json) |
| Python lockfile fixtures | OSV-Scanner 2.7.1 on uv, Poetry, Pipenv, PDM and `pylock.toml` fixtures. The Pipenv input shows development scope. | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/python-lockfiles/report.html) · [JSON](python-lockfiles/findings.json) · [Candidate evidence](python-lockfiles/remediation.json) |

## Coordinated recommendation example

This controlled report uses fictional packages, recorded audit inputs and fixture registry
responses. The npm report keeps a direct fix visible next to an unresolved edge and finds
the first parent release that admits both clearing children. The pnpm report keeps a
peer-qualified copy under its separate controller. The rooted Python example shows a PyPI
child resolution. The Composer example shows separate production and development actions.

[HTML](https://zazzcode.github.io/zazzles/dependency-audit/candidate-recommendations/report.html) ·
[Findings JSON](candidate-recommendations/findings.json) ·
[Candidate evidence](candidate-recommendations/remediation.json) ·
[Report parity test](../../../audit/cli/recommendation_report_test.go)

## Provenance

On December 20, 2026, the five application reports were rendered offline from their existing
`findings.json` and matching `remediation.json`. The capture dates, revisions and JSON are unchanged.
All five runs enabled remediation recommendations. The public pairs omit raw run folders
and dependency streams. Two Juice Shop runtime constraints are unavailable in this export. The gallery test validates
each companion and rebuilds the presentation from recorded candidates without replaying trials.
The synthetic Python lockfile example and separate native snapshots keep their original presentation.

From the repository root, use `go test ./audit/cli -run TestAuditPlanningGallery -count=1`
to compare the five reports with the saved inputs. Add `-update` to regenerate those HTML files.

- Juice Shop uses upstream revision `bbcf269` (20.5.0), with lockfiles for the
  [root](https://github.com/juice-shop/juice-shop/blob/bbcf269708853b5b0456566e66f812e9104117cc/package-lock.json)
  and [frontend](https://github.com/juice-shop/juice-shop/blob/bbcf269708853b5b0456566e66f812e9104117cc/frontend/package-lock.json).
  npm queried the public registry. The root and frontend audits completed with 142 and 20
  advisories, respectively, with 152 distinct IDs across the repository in the December 6 capture. That December 6 companion
  recorded partial copy and candidate coverage. Enrichment used OSV, KEV and EPSS.
  The [Code Scan sample](../juice-shop/README.md) uses the earlier revision `f189f52`.
- VulnerableSymfony ran with `--ecosystems php --no-input` on a disposable copy, using PHP 8.6.0
  and public Packagist. Advisory enrichment used OSV, NVD, KEV and EPSS. The report link credits
  [Secureaks](https://github.com/Secureaks/VulnerableSymfony).

- The pnpm report uses the public
  [vuln-nextjs revision](https://github.com/zazzcode/vuln-nextjs/commit/335a717c9ac43b47595a4c78fdb44c80b9ee2fba).
- The Python requirements runs used Python 3.12.16 on Darwin arm64. The inputs were copied
  from these public revisions. [ThreatByte](https://github.com/anotherik/ThreatByte/commit/ede28f27e7e5061866a67b19b6088df4dd11c569) ·
  [Capital](https://github.com/Checkmarx/capital/commit/70c0bfd93d83b266f8e85fb7b21509718b657ac0)
  Capital's extracted source has no Git metadata. Its recorded requirements hash matches the
  original capture.
- The synthetic lockfile run used the [OSV-Scanner fixtures](../../../audit/testdata/osv-scanner/README.md).
- The Python reports were enriched using OSV, KEV and EPSS. The findings files preserve
  per-source status, including the skipped NVD lookups. The reports show the advisory
  data available at capture time.

## December 11, 2026 evaluator refresh

The seven planning-gallery reports and their JSON companions were regenerated by evaluator 10 from the
original native tool responses, enrichment and candidate metadata. The two JavaScript archives
and the PHP archive came from the December 7 real-target runs with evaluator 5. The three
Python examples and the controlled example came from the December 6 evaluator 2 runs.
Each replay used its original candidate assessment time. A second, network-free replay
reproduced the companion and dependency stream byte for byte. The findings and rendered
reports reproduced apart from the generation timestamp. [Audit source revision](https://github.com/zazzcode/zazzles/commit/ed240597c017a6f8cbbf727daf2456695bf32097)

A **record** is an affected package version in one project. **Tool advisory ID sets** count distinct
advisory identities as reported by the native tools, including their aliases. The HTML
also counts advisories by their display ID. For Juice Shop it shows 145 display advisories
and 154 tool ID sets. An **occurrence** pairs one record with one tool advisory identity. The
table uses the same captured evidence on both sides of the evaluator change. All three
counts stayed the same for every sample. [Counting units](../../audit/findings-schema.md#repository-totals)

| Sample | Records | Tool advisory ID sets | Occurrences | Recommendation or coverage result |
| --- | ---: | ---: | ---: | --- |
| Juice Shop | 53 | 154 | 185 | The companion found candidates for 38 of 49 controller assessments. Its consolidated plans project 21 covered and 28 remaining at the root, compared with 22 covered and 27 remaining previously. The copy of `lodash` 2.4.2 under `sanitize-html` now requires resolution. The frontend retains 2 covered and 6 remaining. Including follow-up steps, the HTML projects 50 of 57 copies cleared and seven left open. |
| vuln-nextjs | 11 | 77 | 106 | The companion retained five controller recommendations and a six-action consolidated plan covering seven copies with four remaining. The HTML action table includes follow-up steps and projects clearance of all 11. |
| VulnerableSymfony | 24 | 75 | 75 | The companion found candidates for the same 23 of 24 controller assessments. Its consolidated plan projects 21 copies covered and three remaining, compared with 20 and four in the earlier plan. |
| ThreatByte | 4 | 22 | 22 | One PyPI candidate group from pinned requirements. The parent and directness remain unknown. |
| Capital | 3 | 16 | 16 | Two PyPI candidate groups. A marker-binding gap remains, and the parent and directness are unknown. |
| Python lockfile fixtures | 10 | 25 | 31 | None of the five inputs produced an exact candidate group. The companion identifies input-version, manifest and source gaps. |
| Coordinated recommendation example | 10 | 7 | 10 | The fictional packages retain eight controller recommendations and ten exact groups. The companion now includes consolidated plans for npm, pnpm and Composer. |

The HTML verdict counts installed copies in projects with supported copy evidence. It marks
Python and PHP projects as uncomputed. Their package-version findings and companion
recommendations remain available. Plan coverage describes what Audit projects if the
listed changes succeed. These replays did not install candidates or test applications.

### Fresh native advisory observations

Fresh native checks used the public advisory services and the same pinned inputs on
December 11. The gallery above retains the archived inputs for its evaluator comparison.
The table lists records, tool advisory ID sets and occurrences in that order. Open the
fresh reports to inspect affected library versions and their native advisory evidence. The
newly affected records are `css-what` 8.0.0 in the Juice Shop frontend and `mongodb` 7.5.0
in vuln-nextjs. The other four targets retained the same affected package-version records.

The fresh captures used isolated, pinned inputs with native advisory lookups enabled.
Advisory enrichment, candidate lookups and usage scans were off. Audit rendered the
reports offline from those native responses. Each HTML report links to its pinned source.
The findings retain the capture build in their run provenance.

| Native audit | Archived counts | Fresh counts | Fresh reports |
| --- | --- | --- | --- |
| Juice Shop, npm 12.2.0 | 53 / 154 / 185 | 54 / 157 / 188 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/juice-shop/report.html) · [Findings JSON](fresh-2026-12-11/juice-shop/findings.json) · [Copy evidence](fresh-2026-12-11/juice-shop/remediation.json) |
| vuln-nextjs, pnpm 11.25.0 | 11 / 77 / 106 | 12 / 80 / 109 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/vuln-nextjs/report.html) · [Findings JSON](fresh-2026-12-11/vuln-nextjs/findings.json) · [Copy evidence](fresh-2026-12-11/vuln-nextjs/remediation.json) |
| VulnerableSymfony, Composer 2.11.4 | 24 / 75 / 75 | 24 / 73 / 73 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/vulnerable-symfony/report.html) · [Findings JSON](fresh-2026-12-11/vulnerable-symfony/findings.json) |
| ThreatByte, pip-audit 2.10.1 | 4 / 22 / 22 | 4 / 22 / 22 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/threatbyte/report.html) · [Findings JSON](fresh-2026-12-11/threatbyte/findings.json) |
| Capital, pip-audit 2.10.1 | 3 / 16 / 16 | 3 / 16 / 16 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/capital/report.html) · [Findings JSON](fresh-2026-12-11/capital/findings.json) |
| Python lockfile fixtures, OSV-Scanner 2.7.1 | 10 / 25 / 31 | 10 / 25 / 31 | [HTML](https://zazzcode.github.io/zazzles/dependency-audit/fresh-2026-12-11/python-lockfiles/report.html) · [Findings JSON](fresh-2026-12-11/python-lockfiles/findings.json) |

The fresh Symfony run used PHP 8.6.0 and Composer 2.11.4 on the same lock. It ran `composer
audit --locked` for all packages and with `--no-dev` for production, with plugins and scripts
disabled. The older capture used Composer 2.11.3. Two Packagist IDs present in the older
native responses were absent in the newer ones, one for `symfony/runtime` and one for
`twig/twig`. The tool version and capture date both changed.

The Python requirements checks used Python 3.12.16 and pip-audit with `--no-deps
--disable-pip`. OSV-Scanner checked the five lockfiles with `--no-resolve`. The controlled
example uses recorded fictional registry responses throughout.

## December 7, 2026 real-target recommendations

Juice Shop, VulnerableSymfony and vuln-nextjs were rerun with evaluator version 5 at the same
pinned revisions and sources, with NVD keyed where the original run used it. Compared with December 6, Juice Shop
had two more tool advisory ID sets and four more occurrences. The other two samples retained
the same counts. Raw replay reproduces each companion byte for byte. The
[real-target rules](../../audit/rules.md#how-targets-are-chosen-on-real-graphs) explain the
changes. Every target is checked against every advisory OSV publishes for the package, each
controller moves to the highest compatible release, and no npm or pnpm release younger than
one day is named. Next steps are judged on the graph each plan produces, and every change that
crosses a major is flagged `refactor_required`.

| Sample | Recommendations found | Runtime baseline | Plan and remaining copies |
| --- | --- | --- | --- |
| Juice Shop | 38 of 49 (was 0) | Node 22 ends 2027-04-30; evaluated on 24.x, which no locked package excludes. The frontend inherits the root `engines`. | Root: 22 actions cover 22 copies; each of the 27 that remain has an override, parent upgrade, refresh, manifest edit or replace step, and a `jws` step names the `jsonwebtoken` refresh it needs (`through`). Five actions need a refactor, such as `express-jwt` 0.1.3 → 6.1.2, with 7.7.8 as the full-coverage major. Frontend: 2 covered, 6 remain, each with a step. Release age: the one-day floor. |
| VulnerableSymfony | 23 of 24 (was 0) | PHP 8.1 reached end of life on 2025-12-31; evaluated on 8.3.x. | 21 actions with the PHP upgrade first cover 20 copies, and every refresh resolves within Symfony Flex's `6.4.*`. Three components are blocked by named Composer conflicts; one needs a refresh. Composer has no release-age floor yet. |
| vuln-nextjs | 5 of 5 (was 0) | Node 24, supported; no move. | 6 actions, led by `next` 15.0.4 → 15.5.29, a minor bump, cover 7 copies; 16.4.6 is the full-coverage major. The 13.4.19 moves need a refactor, and `eslint-config-next` lists three unmet peers. Of the 4 that remain, `glob` and `minimatch` get overrides (14.0.7 and 11.0.10), `postcss` 8.4.14 becomes the locked 8.4.31, and that copy gets an override to 8.5.34 or the `next` 16.4.5 major. Release age: pnpm 11's one-day default. |

The December 7 gallery retained the Python companions from evaluator version 2.

## December 6, 2026 candidate refresh

Audit reran all six pinned targets with `--remediation-facts`. It verified the input
hashes and checked that the target files stayed unchanged. Each replay reproduced the
findings apart from the output timestamp and reproduced the companion byte for byte.
The native package-version, advisory ID and occurrence counts match the prior gallery
snapshot. VulnerableSymfony and vuln-nextjs reused their verified advisory caches.

| Sample | Records / advisory IDs / occurrences | Candidate evidence in the report |
| --- | --- | --- |
| Juice Shop | 53 / 152 / 181 | 49 held controller assessments. Registry proof, runtime bindings, unresolved selectors, frontend overrides and the search bound limit coverage. |
| ThreatByte | 4 / 22 / 22 | One published PyPI fix group from pinned requirements. Parent and directness are unknown. |
| VulnerableSymfony | 24 / 75 / 75 | 24 held controller assessments. The report captures Packagist inputs, unresolved platform and provider edges, and bound outcomes. |
| vuln-nextjs | 11 / 77 / 106 | Five held pnpm controller assessments. The saved graph has missing selectors. Integrity-only lock entries lack the registry provenance required for a candidate lookup. |
| Capital | 3 / 16 / 16 | Two published PyPI fix groups and a marker-binding gap. Parent and directness are unknown. |
| Python lockfile fixtures | 10 / 25 / 31 | Typed input-version, manifest and source gaps across uv, Poetry, Pipenv, PDM and pylock. |

The controlled example above supplies exact child targets in cases where the public
sample snapshots hold coverage. The [candidate rules](../../audit/rules.md#candidate-recommendations)
explain what Audit needs to establish each action.

## December 5, 2026 advisory refresh

The six reports use the same target revisions, locks and pinned audit tools as the archived
examples. Offline replay of all six archives reproduced their normalized dependency records,
advisory occurrences and fixes. The live reports record the advisory source data available on
2026-12-05. The KEV catalog moved from `2026.11.27` to `2026.12.04`, and EPSS moved from
`2026-11-29` to `2026-12-04`.

| Sample | Affected package-version records | Distinct advisory IDs | Record-advisory occurrences |
| --- | ---: | ---: | ---: |
| Juice Shop | 45 → 53 | 122 → 152 | 132 → 181 |
| ThreatByte | 4 → 4 | 22 → 22 | 22 → 22 |
| VulnerableSymfony | 24 → 24 | 75 → 75 | 75 → 75 |
| vuln-nextjs | 7 → 11 | 71 → 77 | 99 → 106 |
| Capital | 3 → 3 | 16 → 16 | 16 → 16 |
| Python lockfiles | 10 → 10 | 25 → 25 | 31 → 31 |

The npm registry returned more Juice Shop advisories for the same locks and replaced a registry
ID on an existing `glob` advisory. The pnpm pass reported four additional vuln-nextjs
package-version records and an updated `minimatch` fix target. Packagist added ten GitHub
advisory aliases to existing VulnerableSymfony advisories, and updated OSV evidence changed
seven fix records. ThreatByte and Capital retained their normalized findings and fix targets.
The Python lockfile inputs retained the same counts. OSV-Scanner added a CVE alias to a
`certifi` advisory.

The examples show 26 image declarations with missing observed OS coverage. The pinned application
inputs have no matching supplied Trivy reports. Separate
[Debian and Alpine controls](../../../audit/testdata/platform/README.md) demonstrate verified
OS findings and backport revisions.

The Python samples include old pinned releases with known advisories. ThreatByte pins Flask
2.2.5, released in May 2023, and the lockfile fixtures include Requests 2.19.1, released in
June 2018. [Flask release](https://pypi.org/project/Flask/2.2.5/) ·
[Requests release](https://pypi.org/project/requests/2.19.1/)

Python coverage does not measure release age, publication cadence or publisher deprecation. Audit currently
offers those package maintenance checks for npm and pnpm. See the
[maintenance guide](../../audit/README.md#runtime-and-dependency-maintenance).

To regenerate a recommendation report, keep the full run folder with its `findings.json`,
`remediation.json` and `raw/` evidence, then run `audit report --out <directory>`.
For an attributed sample, add `--source-url` with the upstream repository URL.
The renderer validates the saved recommendations and regenerates HTML and summary offline.
