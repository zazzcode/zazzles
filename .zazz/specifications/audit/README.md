# Dependency Audit specifications

Dependency Audit is the `audit` command under `audit/`: a pure-Go program beside Code Scan that
runs the target's own package-manager audit, normalizes the output into one findings file, and
writes an HTML report. Its main value over running the audit tools alone is the advisory detail it
adds: each advisory looked up in OSV, NIST's National Vulnerability Database, CISA's Known Exploited
Vulnerabilities catalog and FIRST's EPSS scores, so the report shows how severe each flaw is by every
source, whether attackers are using it now, and how likely they are to soon. Zazzles Agent reads the findings file to plan and carry
out remediation. The [implementation plan](../../project/implementation-plan.md#next-up) owns the
roadmap position (next up, order 2) and the [SCA design](../../architecture/sca-design.md) owns the
architecture direction.

[Audit 21](21-cyclonedx.md) adds an offline CycloneDX inventory alongside Zazzles evidence.

[Audit 20](20-html-report/README.md) proposes the Audit implementation of
[project detail views, V6](../report-detail-views.md#acceptance). Compare the three layouts in
the [Juice Shop mockup](20-html-report/juice-shop-audit.html). After the shared work lands,
use the target's `reports.default_view` to open new reports. Allow switching while preserving Audit evidence and terminology.

The original MVP contracts run as one branch stack in the existing `audit-mvp` worktree, with a fresh
implementation session and one draft PR per specification. `audit-01-node` is the bottom
branch and targets `stage`. While its predecessor is open, each higher branch starts at
the preceding branch's tip and its PR targets that branch. Once the preceding PR lands,
use the [stack guide](../../docs/using-gh-stack.md) to update the remaining branches and PR
bases. The table's dependencies describe implementation needs. The branch order follows
the numbered series even where a specification needs only 01's code. This delivery rule
supersedes the branch examples in the subsequent drafts.

| Order | Specification | Delivers | Depends on | State |
|---:|---|---|---|---|
| 01 | [npm and pnpm](01-node.md) | `audit run`, `audit ingest`, `audit report`, `audit tools`; npm and pnpm readers; the `zazzles.audit/v1` findings file; the HTML report | none | Merged into `stage` ([PR #59](https://github.com/zazzcode/zazzles/pull/59)) |
| 02 | [Advisory enrichment](02-enrichment.md) | OSV, NIST NVD, CISA KEV and FIRST EPSS for every advisory; severities by source, plain-language CVSS, known-exploited flags, exploitation likelihood, fix commits; report ordered by CVSS severity, critical and high first; `audit enrich`, `--offline`, a cache | 01 | Merged into `stage` ([PR #60](https://github.com/zazzcode/zazzles/pull/60)) |
| 03 | [Python](03-python.md) | `pip-audit` on pinned requirements files, and OSV-Scanner on Poetry, uv, Pipenv, PDM and `pylock.toml` lockfiles, with no resolving or building; development scope from file names and includes, or from `Pipfile.lock` | 01 | Merged into `stage` ([PR #62](https://github.com/zazzcode/zazzles/pull/62)) |
| 04 | [PHP](04-php.md) | `composer audit` on `composer.lock` with plugins off; development split from the lockfile; abandoned packages | 01, 02, 03 | Merged into `stage` ([PR #63](https://github.com/zazzcode/zazzles/pull/63)) |
| 05 | Documentation and sample report | The rest of `docs/audit/`, including a CI guide with a tested GitHub Actions workflow, and a published sample report of `vuln-nextjs` | 02, 03, 04 | Not written |
| 06 | [Yarn](06-yarn.md) | `yarn.lock` in the v1 (classic) and the Berry format, read by our own reader and audited through OSV-Scanner; scope, paths and copies from the lockfile and the member manifests; `resolutions` as overrides; candidate recommendations without fix commands; the Agent's intake, which binds a Yarn project and holds its recommendations; its sections in `rules.md` and `install-tools.md` | 01, 03, 08–10, 12, 14, 16 | Specified 2026-12-20. Five stacked branches from `audit-yarn`, each under `warn_files_per_pr`. Slices 1 to 5 implemented on `audit-yarn` to `audit-yarn-agent`, and AC22 (`capital`) on `audit-yarn-capital-sample`, not merged |
| — | Bun | `bun.lock` audited through OSV-Scanner, after the model of 06 | 06 | Not written. Its first decision: how to read `bun.lock` for scope and paths |
| 07 | [Service, driver and image declarations](07a-service-driver-and-image-declarations.md) and [image OS findings](07b-image-os-findings.md) | Database driver and image evidence for Node.js JavaScript and TypeScript, Python, PHP and Symfony. OS lifecycle and distribution package advisories. | After 08. The OS contract consumes the declaration inventory. | Merged into `stage` (07A [PR #71](https://github.com/zazzcode/zazzles/pull/71), 07B [PR #73](https://github.com/zazzcode/zazzles/pull/73)) |
| 08 | [Remediation facts plan](08-remediation-facts.md) ([superseded branch draft](08-remediation-facts-draft.md)) | [Run provenance and totals](08a-run-record-and-totals.md), [installed copy evidence](08b-installed-copies.md), and [opt-in candidate evidence](08c-candidate-evidence.md) | 01–04 | Merged into `stage` ([PR #70](https://github.com/zazzcode/zazzles/pull/70)) |
| 09 | [Candidate recommendations](09-candidate-recommendations.md) | Localized dependency-edge evidence and shared-parent recommendations for npm, pnpm, Python/PyPI and Composer/PHP, including Symfony. | 01–04, 08 | Merged into `stage` ([PR #78](https://github.com/zazzcode/zazzles/pull/78)) |
| 10 | [Recommendations on real lockfiles](10-real-target-recommendations.md) | Exact target versions, one consolidated plan and a supported runtime for real applications. | 09 | Merged into `stage` ([PR #81](https://github.com/zazzcode/zazzles/pull/81)) |
| 11 | [Consolidated residual routes](11-consolidated-residual-routes.md) | The plan's covered and remaining sets and its next steps reconciled on the one graph all selected actions produce. | [Audit 10](10-real-target-recommendations.md) | Merged into `stage` ([PR #97](https://github.com/zazzcode/zazzles/pull/97)) |
| 12 | [npm release-age settings](12-npm-release-age-settings.md) | Accept valid npm and pnpm release-age settings, use the Audit default when absent and report declared and effective policy in the run conditions. | [Audit 10](10-real-target-recommendations.md) | Merged into `stage` ([PR #101](https://github.com/zazzcode/zazzles/pull/101)) |
| 13 | [Agent-ready audit output](13-agent-ready-output/README.md) | A per-dependency `digest.md` with JSON Lines detail records, `audit query`, a slimmer bundle with published schemas and a shared cache, a decision-first report, and evaluator routes for changed dependency trees, combined controllers and vendored copies. Nine stacked specifications. | [Audit 10](10-real-target-recommendations.md); Audit 11 before its evaluator steps and Audit 12 before its report step | Merged into `stage` (last one [PR #102](https://github.com/zazzcode/zazzles/pull/102)) |
| 14 | [Workspaces with several services](14-workspace-members.md) | Read a pnpm workspace whose lockfile has a package-manager document, admit `autoInstallPeers` and version-pinned release-age exclusions, name the workspace members that reach each affected copy, and report on a selected member with `--member`. | [Audit 13](13-agent-ready-output/README.md) | Merged into `stage` ([PR #107](https://github.com/zazzcode/zazzles/pull/107)) |
| 15 | [Compare two audited dependency states](15-bundle-comparison.md) | `audit compare` reports which vulnerable copies or records a change cleared, left, introduced or could not decide, from two saved run folders bound by an opt-in comparison context, with objectives, addressable detail rows and published schemas. | [Audit 14](14-workspace-members.md) | Merged into `stage` ([PR #108](https://github.com/zazzcode/zazzles/pull/108)) |
| 16 | [Audit the owner when a member keeps its own lockfile](16-member-lockfiles.md) | A claimed workspace member's own lockfile no longer fails its owner: the owner is audited and the member lockfile is named as not audited; npm propagation-only entries with an empty range parse. | [Audit 15](15-bundle-comparison.md) | Merged into `stage` ([PR #109](https://github.com/zazzcode/zazzles/pull/109)) |
| 17 | [Uninstalled optional npm peers are not graph gaps](17-optional-peers.md) | An optional peer npm does not install is excluded from the copy graph instead of being a gap, so complete locks compare as complete; the skipped-edge limit counts each missing edge once. | [Audit 16](16-member-lockfiles.md) | Merged into `stage` ([PR #110](https://github.com/zazzcode/zazzles/pull/110)) |
| 18 | [Reviewer evidence](18-reviewer-evidence.md): [run evidence](18a-run-evidence.md) and [comparison evidence](18b-comparison-evidence.md) | `evidence.json` and `audit query evidence [--link]` give exposure by labelled unit and scope, excluded member locks linked by digest, source states, tuple-level source disagreement, lock consistency and evidence needs. `audit compare --format evidence\|html` gives the graph delta, a result for each unit, including partial repair, inconclusive reasons with the evidence that resolves them, a clearance claim that needs one frozen feed, `--parent` chains, and a remediation status for each CVE and library with `--advisory` and `--library` lookup. Existing outputs keep their bytes. | [Audit 15](15-bundle-comparison.md), [Audit 17](17-optional-peers.md) | Merged into `stage` ([PR #146](https://github.com/zazzcode/zazzles/pull/146)) |
| 19 | [Runtime lifecycle](19-runtime-lifecycle.md): [plan](19-runtime-lifecycle-plan.md), [schedule provenance](19a-schedule-provenance.md), [discovery](19b-lifecycle-discovery.md), [maintenance rows](19c-maintenance-rows.md), [Python projection](19d-python-projection.md), [baseline evidence and PHP visibility](19e-php-visibility.md), [reporting](19f-lifecycle-reporting.md), [Agent integration](19g-agent-integration.md) and [adaptive runtime target](19h-adaptive-runtime-target.md) | Node.js, Python and PHP lifecycle status from local declarations, even with no package advisories; a pinned, replayable schedule snapshot with a single first-unsupported-day boundary; a projected Python environment that makes candidates conditional on a runtime upgrade; reporting and `audit query runtime`; the remediation Agent consumes the evidence to put the runtime layer first and stack only dependent fixes on it. Lifecycle never changes package counts. | [Audit 09](09-candidate-recommendations.md), [Audit 10](10-real-target-recommendations.md), [Audit 18](18-reviewer-evidence.md) | Merged into `stage` ([PR #148](https://github.com/zazzcode/zazzles/pull/148); 19H [PR #159](https://github.com/zazzcode/zazzles/pull/159)) |
| 20 | [HTML reports](20-html-report/README.md) | Share the Zazzles presentation, preserve Audit counts and evidence, and use a shared view selector across all five result lists. | [Project views V1–V5](../report-detail-views.md#acceptance) | Draft for review, `audit-report-views` followed by [default package freshness](20-html-report/README.md#default-package-freshness) |
| 22 | [Yarn fix commands](22-yarn-commands.md) | An opt-in harness that runs each Yarn command template with Yarn 1.22 and Yarn 4.19 against a local test registry, scripts off, and commits the recorded results; fix commands for Yarn printed only where a record confirms them; the Agent admits a Yarn project on a confirmed Yarn line, may change `yarn.lock`, and can reach `finish` (issue #397) | 06, the default release age of #402 | Specified 2026-12-21. Four stacked branches from `audit-yarn-commands-spec`; slice 1 (harness and recorded confirmations) on `audit-yarn-commands-harness`, not merged; slice 2 (Audit templates) on `audit-yarn-commands-audit`, not merged, the journey re-recorded by the owner's decision on halt condition 10; slice 3 (Agent gate, plans and journey) on `audit-yarn-commands-agent`, not merged, the comparison's one-pass scope rule by the owner's decision on halt condition 8 |
| 23 | [Yarn local, git and URL dependencies](23-yarn-local-deps.md) | `file:`, `portal:` and `link:` packages read from `yarn.lock` and walked for scope and paths; git and URL packages listed in the SBOM with no URL and named as not audited; `exec:`, `file:` tarballs and paths with `..` stay a named gap (issue #400) | 06, 21, 22 | Specified 2026-12-21. One branch, `audit-yarn-local-deps`, stacked on `audit-yarn-commands-agent`, not merged |
| 24 | [Yarn sample applications](24-yarn-samples.md) | Two public Yarn sample applications with workspaces, one on Yarn 4 (Berry, with `resolutions`, a `patch:` dependency and `.yarnrc.yml` settings) and one on Yarn 1 (with `resolutions` and a `file:` package); a catalog of expected findings per app, kept in zazzles; an all-scope Audit run of each published in the gallery and checked against its catalog; an Agent run on each that reaches `finish` (issue #407) | 06, 22, 23 | Specified 2026-12-21; the owner confirmed option A (build our own) the same day. Slice 1 (specification, build, capture, publish) merged into `stage` ([PR #467](https://github.com/zazzcode/zazzles/pull/467)); slice 2 (Agent runs) deferred pending the [local OSV database proposal](../../proposals/local-osv-database.md) |
| 28 | [Support dates](28-support-dates.md) | For every direct dependency, its proposed versions and the newest release: until when the version line gets security fixes, from a built-in snapshot of endoflife.date and publishers' own pages; "unknown" where nobody states it; no recommendation changes | 09, 19 | In work (issue #499) |
| 30 | [Publisher advisories](30-publisher-advisories.md) | Every installed public package is checked against the advisories its publisher lists on GitHub; findings marked `publisher only`, targets that avoid them, and a named reason for every package not checked (issue #523) | 01, 06, 08, 13 | Specified 2026-12-23. Stack of seven draft pull requests |
| 33 | [Python pins that have to move](33-python-pins-to-move.md) | For each recommended release of a Python pin, the other pins of the file that exclude what it requires, by the list PyPI states; unknown where it cannot be decided; no recommendation changes | 09, 30 | In review |
| 36 | [Refused token and unfinished publisher checks](36-publisher-token-messages.md) | Audit says plainly that GitHub refused the token and what to do, and that the counts of a check that stopped early cannot be compared (issue #597) | 30 | In work |
| 37 | [Java, phase 1: Maven findings](37-java/README.md): [ecosystem table](37-java/37a-ecosystem-table.md), [Maven resolver](37-java/37b-maven-resolver.md), [saved inventory](37-java/37c-saved-inventory.md), [Maven findings](37-java/37d-maven-findings.md), [reports and guides](37-java/37e-maven-presentation.md) | A `pom.xml` resolved in-process as Maven does, audited through OSV-Scanner on an inventory that Audit writes; advisories with fix targets in Maven's version order, paths, scope, SBOM and replay. Gradle, copies and recommendations are later phases | 06 | Specified. No package is built |
| 38 | [Java: recommendations and the way to parity](38-java-remediation/README.md): [copies](38-java-remediation/38a-maven-copies.md), [what the plan still needs from the resolver](38-java-remediation/38b-maven-trials.md), [the advisories of any version](38-java-remediation/38c-maven-release-facts.md), [rows for a change of a manifest](38-java-remediation/38d-manifest-change-rows.md), [the plan](38-java-remediation/38e-maven-plan.md), [the guides](38-java-remediation/38g-maven-plan-guides.md), [the Agent reads a Maven run](38-java-remediation/38f-agent-reads-maven.md) | Upgrade recommendations for a Maven project: raise the nearest value the project writes, or pin a version with a value of the project's own; every candidate is tried by resolving the changed files again, completed with the changes that it needs to fit, and refused when a library would get less than it asks for. The plan has two parts, inside the major line and across it, and each is resolved once more as a whole. A copy is a package in a module. A parity table against Node and Python, and outlines of the phases after it | 37 | Specified, revised after three review passes and brought up to the search as built. Built: 38f, and in phase 1 the resolver's trials, release lists and publish times. The search is a prototype outside the repository; the rest is not built |
| — | [Services, images and base OS](05-services-images-os.md) | Static discovery of service and image declarations; MongoDB Server lifecycle per environment; Dockerfile stage and base OS inventory; OS package advisories from a supplied SBOM; a dated upgrade recommendation for each service and image (supported target, vendor upgrade path, driver and runtime constraints); an additive `platform` object with explicit unknown coverage | 01, 02 | Drafted 2026-12-05 for owner review; not implemented. Three slices outside the numbered stack; its file number overlaps the planned documentation specification until the owner decides (its OQ-1) |

## Where OSV is used

[OSV](https://osv.dev) is an open vulnerability database that gathers advisories from GitHub,
PyPI, Packagist's sources and many other ecosystems. `audit` uses it in two ways:

- **OSV-Scanner**, Google's command-line tool, reads a lockfile and matches every package against
  OSV. `audit` runs it as the *detection* tool only where no native audit tool reads the project's
  lockfile without resolving or building packages.
- **The OSV API** (`api.osv.dev`), called by `audit` itself from specification 02, *enriches* every
  advisory from every tool: CVE and other aliases, CVSS vector, affected and fixed versions, and the
  fixing commit.

| Ecosystem | Spec | Finds the vulnerabilities | Advisory data behind it | OSV-Scanner's role | OSV API's role (02) |
| --- | ---: | --- | --- | --- | --- |
| npm | 01 | `npm audit` | GitHub Advisory Database, through the npm registry | Not used | Enrichment; fix target for any advisory npm leaves unresolved |
| pnpm | 01 | `pnpm audit` | GitHub Advisory Database, through the npm registry | Not used | Enrichment; fix target for unresolved advisories |
| Python requirements files | 03 | `pip-audit` | PyPI's advisory data (the PyPA advisory database, published through OSV) | Not used | Enrichment; severity, which `pip-audit` does not give |
| Python lockfiles (`uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, `pylock.toml`) | 03 | OSV-Scanner | OSV | Detection, and fix minimums from the OSV records it returns | Enrichment |
| PHP | 04 | `composer audit` | Packagist's advisories (GitHub Advisory Database and FriendsOfPHP) | Not used | Enrichment; fix target, which Composer never gives |
| Yarn (`yarn.lock`, v1 and Berry) | 06 | OSV-Scanner | OSV | Detection, cross-checked against Audit's own reading of the lockfile | Enrichment |
| Bun | not written | OSV-Scanner (planned) | OSV | Detection | Enrichment |

**Why native tools come first where they exist.** `npm audit` works out fixes across the whole
dependency tree, npm, pnpm and Composer give an exact production and development split, and
Composer reports abandoned packages; OSV-Scanner gives none of these. Where no native tool can read
the lockfile safely, OSV-Scanner does the detection instead of `audit` reinventing a lockfile
matcher. OSV-Scanner is a standard install for every user (01 D-14), checked only for projects that
need it. Using OSV-Scanner as an optional cross-check of the native tools is not planned in this
series.

Every user-facing page that names a source links here through `docs/audit/rules.md`, which carries
the same table in plain terms ([01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why)).

## Running locally and in CI

`audit` is one binary that runs the same way on a laptop, for Zazzles Agent, and in a CI job. It
needs no terminal or credentials for public registries. Local runs offer the D-11 lockfile
prompt only when eligible. Completed runs write three files: `findings.json` for tools
and the Agent, `report.html` for people, and `summary.md` for a CI job summary or a pull-request
comment. `--fail-on <severity>` makes the job fail on findings. Exit code 3 signals incomplete
coverage or an operational failure.

The supported audit tools run in CI. `audit` never installs them; when one is missing, `audit tools`
and `audit run` print the install command for the user, as [01 D-11](01-node.md#d-11--install-hints-are-printed-never-run)
and specifications 03 and 04 list. On GitHub Actions the usual setup is:

| Tool | How a CI job gets it |
| --- | --- |
| `npm` | Included with Node.js from the Node setup action |
| `pnpm` | `corepack enable pnpm` after the Node setup, or the pnpm setup action |
| `pip-audit` | `python -m pip install pip-audit` after the Python setup action |
| `osv-scanner` | `go install` of the tested version after the Go setup action, or its release binary |
| `composer` | Included by the common PHP setup action |

A job then runs `audit run --target . --out audit-results --fail-on high`, appends
`audit-results/summary.md` to the job summary, and uploads `audit-results/` as a build artifact. The
HTML report is a standalone file, so it opens from the downloaded artifact with no server.
Generating it in CI is as easy as generating it locally.

Specification 05 writes the CI guide with a workflow tested on this repository's samples, pinning
each action to a version it checked. The first-release specification below publishes the binaries
and a reusable GitHub Action, so a repository can run `audit` without building it.

**After the series: the first release.** A separate specification, `first-release.md`, in its own
worktree cut from `stage` once 05 merges. It is not part of this series because it releases both
`scan` and `audit`, and its changes are CI, release workflow and documentation, not audit code. It
covers:

- a tag-triggered GitHub Actions workflow that builds `audit` for macOS and Linux on `amd64` and
  `arm64` from one runner (pure Go), and `scan` on a native runner per platform (its tree-sitter
  grammars need CGo), and publishes archives with SHA-256 checksums;
- a reusable GitHub Action and a documented CI example, so a repository can run `audit` (and
  `scan`) on pull requests;
- the version string each binary reports, release notes, and installation docs;
- the promotion PR from `stage` to `main`.

Per [AGENTS.md](../../../AGENTS.md#branch-model), the owner merges the promotion PR and creates the
version tag. The specification prepares both; no agent merges to `main` or tags a release.

Shared rules for every specification in the series:

- The audit passes read and report. A distinct setup action can generate a missing lockfile
  after the user explicitly approves the command and its disclosed effects at a terminal.
  CI and Zazzles Agent runs leave source files unchanged. See
  [01 D-11](01-node.md#d-11--install-hints-are-printed-never-run).
- `audit tools`, and the same check at the start of `audit run`, confirm each audit tool is
  installed, report its version, and confirm it accepts the flags the command uses. A missing tool
  gets an install command printed for the user, never run.
- The command works without a terminal or credentials, so the same run works locally and in CI.
- A tool failure, a missing lockfile or an unrecognized output format is reported as such. It is
  never shown as a clean result.
- Every advisory fact comes from the audit tool or, from 02 on, from a named advisory source. The
  command adds only labels it can compute exactly (scope, version-change size, hashes).
- `audit/` is pure Go with the standard library only, builds with `CGO_ENABLED=0`, and imports
  nothing from `scan/` or `agent/`.
- The findings file is a versioned contract. A change to a field's meaning bumps the schema version.
- `audit` is pointed at a whole repository. 01 owns the walk that finds projects of every ecosystem,
  the repository layout, and the report's overview and per-project sections
  ([01 D-16](01-node.md#d-16--any-repository-shape-reported-in-an-organized-way)). A specification
  that adds an ecosystem changes its row from `unsupported` to audited, sets its projects' `name`
  and `language`, and changes nothing else in the walk or the report.
- Lockfile reading stays on the standard library (owner decision, 2026-11-28). Formats it cannot
  read, the TOML lockfiles in 03, report every package as production with a stated limit. If the
  Python development split turns out to matter, the change is one well-known TOML parser, pinned, as
  the only exception. [Specification 06](06-yarn.md#d-4--our-own-reader-standard-library-for-v1-yamlv3-for-berry-owner)
  decided for Yarn (owner, 2026-12-20): our own reader, the standard library for the v1 format and
  `yaml.v3`, which `audit` already uses, for Berry. OSV-SCALIBR, OSV-Scanner's lockfile library,
  was considered and not chosen, because it gives no dependency edges. The Bun specification
  decides again for `bun.lock`.
- [The Dependency Audit design](../../architecture/sca-design.md) and the user page
  `docs/audit/how-it-works.md` change together with any specification that changes the design.
- Every rule that decides what `audit` reports is explained to users in `docs/audit/rules.md`,
  each as what `audit` does, what we recommend and why ([01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why)).
  A specification that adds or changes a rule updates that page in the same PR, and one that adds an
  ecosystem adds its section to `docs/audit/install-tools.md`. User pages live in the root
  `docs/audit/` and are listed in both `docs/audit/README.md` and the root `docs/README.md`
  ([01 D-15](01-node.md#d-15--user-documentation-layout)).
