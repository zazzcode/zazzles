# Audit rules

[Dependency Audit](README.md) · [Data formats](findings-schema.md) · [Remediation rules](../remediation/audit/README.md)

These rules say how Audit finds and reports weak packages and suggests upgrades. What the remediation agent
does with the suggestions is in [Fix packages and runtimes](../remediation/audit/README.md).

## Rules at a glance

For a first read, follow [one result from verdict to verification](guides/results.md#worked-example).
For a specific decision, choose the question below.

| Question | Rules |
|---|---|
| Which inputs count? | [Discovery and scope](reference/rules/discovery.md) · [Python, PHP, Yarn, Maven and Gradle](reference/rules/ecosystems.md) |
| Why do the totals differ? | [Counting](reference/rules/findings.md) · [Evidence](reference/rules/evidence.md) |
| Why did a job fail? | [Execution](reference/rules/execution.md) · [Advisories](reference/rules/advisories.md) |
| Why this recommendation? | [Release age, also of new packages](reference/rules/candidates.md#release-age) · [Overrides](reference/rules/candidates.md#overrides) · [Yarn resolutions](reference/rules/candidates.md#yarn-resolutions) · [Vendored copies](reference/rules/planning.md#vendored-copies) · [Action classes](reference/rules/planning.md#action-classes) |
| How do runtime and usage affect a decision? | [Lifecycle](reference/rules/lifecycle.md) · [Runtime constraints](reference/rules/runtime.md) · [Usage and maintenance](reference/rules/maintenance.md) |

## All rules

| Rule | In short |
|---|---|
| <a id="where-findings-come-from"></a>[Where findings come from](reference/rules/discovery.md#where-findings-come-from) | Audit uses installed npm, pnpm, Python and Composer tools, and OSV-Scanner for Yarn, Maven and Gradle; Bun projects are found but not audited. |
| <a id="repository-layout"></a>[Repository layout](reference/rules/discovery.md#repository-layout) | Discovery lists projects by directory and ecosystem, including unsupported and excluded ones, and classifies the layout. |
| <a id="projects-and-workspaces"></a>[Projects and workspaces](reference/rules/discovery.md#projects-and-workspaces) | Each lockfile owns one project and its workspace members; competing Node lockfiles in one directory or ambiguous membership fail the project, and a lockfile a claimed member keeps for itself is named as not audited. |
| <a id="projects-and-lockfiles"></a>[Projects and lockfiles](reference/rules/discovery.md#projects-and-lockfiles) | A project missing an auditable input appears as `no_lockfile`; npm and pnpm lockfile generation needs explicit approval, and Yarn's is never offered. |
| <a id="bun-projects"></a>[Bun projects](reference/rules/discovery.md#bun-projects) | A Bun project (`bun.lock`, `bun.lockb` or a `bun` pin) is `unsupported` with no findings; a Bun lockfile beside another manager's lockfile fails as competing lockfiles; the content of `bun.lockb` is never parsed, and a member's Bun lockfile is recorded by size and digest only. |
| <a id="production-and-development"></a>[Production and development](reference/rules/discovery.md#production-and-development) | The `all` and `dev` scopes compare an all-dependencies pass against a production pass on the same lockfile. |
| <a id="one-record-per-version"></a>[One record per version](reference/rules/findings.md#one-record-per-version) | Audit shows one record per installed version, with advisories attached by affected range. |
| <a id="dependency-paths"></a>[Dependency paths](reference/rules/findings.md#dependency-paths) | npm paths come from a breadth-first lockfile walk; missing entries use a fallback path. |
| <a id="counting-advisories"></a>[Counting advisories](reference/rules/findings.md#counting-advisories) | Counts deduplicate an advisory across installed versions; package-version records are counted separately. |
| <a id="advisory-names"></a>[Advisory names](reference/rules/findings.md#advisory-names) | When a Yarn advisory joins two records, the report shows the one that covers the installed version; the ID that matches results stays. |
| <a id="fix-target-and-change-size"></a>[Fix target and change size](reference/rules/findings.md#fix-target-and-change-size) | Audit compares parent fixes with installed versions. Enrichment can supply missing exact fixes. |
| <a id="severity"></a>[Severity](reference/rules/findings.md#severity) | Severity is the tool's label; npm supplies CVSS and CWE, and pnpm supplies CWE when present. |
| <a id="timeouts-and-cancellation"></a>[Timeouts and cancellation](reference/rules/execution.md#timeouts-and-cancellation) | Each command has a positive `--timeout` (default five minutes); a timed-out project fails and the audit continues. |
| <a id="failures-and-exit-codes"></a>[Failures and exit codes](reference/rules/execution.md#failures-and-exit-codes) | Exit 3 is incomplete coverage or error, 2 invalid arguments, 1 a threshold advisory, 0 eligible coverage complete and no configured threshold met. |
| <a id="trusted-folders"></a>[Trusted folders](reference/rules/execution.md#trusted-folders) | Audit runs a tool only from a folder on `PATH` that other accounts cannot change, and says so when it leaves an installed tool out. |
| <a id="tool-versions"></a>[Tool versions](reference/rules/execution.md#tool-versions) | Preflight checks tool versions and required audit flags before running. |
| <a id="pinned-package-manager"></a>[Pinned package manager](reference/rules/execution.md#pinned-package-manager) | Audit uses trusted PATH executables and the local Corepack pin, with downloads disabled. |
| <a id="container-os-coverage"></a>[Container OS coverage](reference/rules/evidence.md#container-os-coverage) | Image OS findings have their own evidence and coverage. |
| <a id="what-audit-never-does"></a>[What audit never does](reference/rules/evidence.md#what-audit-never-does) | Audit's only target write is the approved Node lockfile command; tool output is treated as data. |
| <a id="run-folders"></a>[Run folders](reference/rules/evidence.md#run-folders) | Audit stores findings, HTML, Markdown, a manifest and raw evidence in an explicit output directory. |
| <a id="limits"></a>[Limits](reference/rules/evidence.md#limits) | The report lists run limits, and a clean result names what Audit could not check; the dependency audit does not assess source-code reachability. |
| <a id="run-evidence"></a>[Run evidence](reference/rules/evidence.md#run-evidence) | Every count names its unit, scope and covered projects; a source that did not complete never yields a zero, and sources' disagreements and unaudited member locks stay visible. |
| <a id="comparison-evidence"></a>[Comparison evidence](reference/rules/evidence.md#comparison-evidence) | A comparison groups the comparator's own rows and compares versions by each ecosystem's rules; an advisory reads remediated only when every row cleared, with the weakest clear as its strength, and no count is added across comparisons; after a runtime upgrade, a folder from between the two changes lets the whole stack be decided. |
| <a id="runtime-lifecycle"></a>[Runtime lifecycle](reference/rules/lifecycle.md#runtime-lifecycle) | Each recognized project's Node, Python, PHP or Java declarations, read without execution, show the support status of every line in use, by environment; lifecycle is never a finding. |
| <a id="how-targets-are-chosen-on-real-graphs"></a><a id="candidate-recommendations"></a>[Candidate recommendations](reference/rules/candidates.md#candidate-recommendations) | Inputs, release eligibility and constraints by lockfile format; npm commands carry the [release-age limit](reference/rules/candidates.md#release-age), and a fix that is too new names the time when the wait ends. |
| [Runtime constraints](reference/rules/runtime.md) | Baselines, projected runtimes, support schedules and fallback choices; warnings for [packages above the declared floor](reference/rules/runtime.md#packages-above-the-floor) and [Python packages without a wheel](reference/rules/runtime.md#python-wheels). |
| [Planning changes](reference/rules/planning.md) | Combined actions, overrides, vendored copies, row order and credit. |
| <a id="reason-codes"></a>[Reason codes](reference/rules/reasons.md) | What each reason code in the machine outputs means and what to check next. |
| <a id="usage-evidence"></a>[Usage evidence](reference/rules/maintenance.md#usage-evidence) | A lexical scan reports each declared dependency as referenced, not-found or inconclusive; only not-found becomes `remove-unused`. |
| <a id="dependency-maintenance"></a>[Dependency maintenance](reference/rules/maintenance.md#dependency-maintenance) | Vulnerability auditing checks resolved direct and transitive versions; `--package-freshness` adds maintenance rows. |
| <a id="support-dates"></a>[Support dates](reference/rules/maintenance.md#support-dates) | Until when a version line gets security fixes. It is shown only, and an unknown date never means supported. |
| <a id="shared-maintenance-terminology"></a>[Shared maintenance terminology](reference/rules/maintenance.md#shared-maintenance-terminology) | How maintenance status differs from vulnerability severity. |
| <a id="advisory-enrichment"></a>[Advisory enrichment](reference/rules/advisories.md#advisory-enrichment) | How audit adds public advisory sources to findings; see the linked rules. |
| <a id="four-public-advisory-sources"></a>[Four public advisory sources](reference/rules/advisories.md#four-public-advisory-sources) | OSV resolves advisory IDs and aliases; NVD, KEV and EPSS use the CVEs, and enrichment sends only identifiers. |
| <a id="publishers-own-advisories"></a>[Publishers' own advisories](reference/rules/advisories.md#publishers-own-advisories) | With `--publisher-advisories`, Audit asks each public package's own GitHub repository; what was not checked is named and never reads as none. |
| <a id="source-provenance"></a>[Source provenance](reference/rules/advisories.md#source-provenance) | Each source's severity, vector and references appear with provenance; the ordering score comes from one source. |
| <a id="cvss-ordering-and-the-ci-gate"></a>[CVSS ordering and the CI gate](reference/rules/advisories.md#cvss-ordering-and-the-ci-gate) | NVD CVSS 3.1, then 4.0, then OSV or tool score, then severity label orders findings. |
| <a id="known-exploitation-and-epss"></a>[Known exploitation and EPSS](reference/rules/advisories.md#known-exploitation-and-epss) | Shows KEV dates, ransomware use and required action, plus the EPSS 30-day probability and percentile. |
| <a id="missing-advisory-evidence"></a>[Missing advisory evidence](reference/rules/advisories.md#missing-advisory-evidence) | Records fetched, inapplicable, skipped, missing or failed answers per source; failures appear in limits. |
| <a id="mechanisms-functions-and-nvd-links"></a>[Mechanisms, functions, and NVD links](reference/rules/advisories.md#mechanisms-functions-and-nvd-links) | Shows the source description, named mechanisms and symbols, and one NVD link per known CVE. |
| <a id="exact-fixed-releases"></a>[Exact fixed releases](reference/rules/advisories.md#exact-fixed-releases) | Fills an unresolved fix from an exact OSV or NVD fixed release and recomputes the library target. |
| <a id="last-affected-version"></a>[Last affected version](reference/rules/advisories.md#last-affected-version) | An advisory without a fixed release is settled by a release above the last affected version that OSV records for it and all its aliases. |
| <a id="offline-and-cached-results"></a>[Offline and cached results](reference/rules/advisories.md#offline-and-cached-results) | Reuses shared-cache responses inside their age limit (24 hours, NVD 168 hours); `--offline` makes no advisory request. |
| <a id="nvd-access-and-retries"></a>[NVD access and retries](reference/rules/advisories.md#nvd-access-and-retries) | Paces NVD to five requests per 30 seconds without a key, 50 with one, and retries only transient failures. |
| <a id="python"></a>[Python](reference/rules/ecosystems.md#python) | How audit handles Python projects; see the linked rules. |
| <a id="pinned-requirements"></a>[Pinned requirements](reference/rules/ecosystems.md#pinned-requirements) | Accepts exact `==` pins and passes a flattened snapshot of exact pins and markers to pip-audit; lists every other line as not audited. |
| <a id="listed-packages"></a>[Listed packages](reference/rules/ecosystems.md#listed-packages) | pip-audit checks the packages listed in the requirements snapshot; flattened inputs leave directness unknown. |
| <a id="requirements-scope"></a>[Requirements scope](reference/rules/ecosystems.md#requirements-scope) | File names and directories with `dev`, `test`, `lint`, `docs` or `ci` mark development inputs. |
| <a id="lockfile-precedence"></a>[Lockfile precedence](reference/rules/ecosystems.md#lockfile-precedence) | Audit runs OSV-Scanner on each supported Python lockfile and skips requirements files beside one. |
| <a id="lockfile-scope"></a>[Lockfile scope](reference/rules/ecosystems.md#lockfile-scope) | Packages only in `Pipfile.lock` `develop` are development; TOML lockfiles report all packages as production. |
| <a id="projects-without-an-auditable-input"></a>[Projects without an auditable input](reference/rules/ecosystems.md#projects-without-an-auditable-input) | Python project metadata alone yields `no_lockfile` and a printed command for the detected tool. |
| <a id="pins-that-have-to-move"></a>[Pins that have to move](reference/rules/ecosystems.md#pins-that-have-to-move) | With `--remediation-facts`, Audit names the pins that exclude what a recommended Python release requires. It is shown only, and an unknown answer never means that nothing has to move. |
| <a id="advisory-lookups"></a>[Advisory lookups](reference/rules/ecosystems.md#advisory-lookups) | pip-audit queries the PyPI advisory service; OSV-Scanner queries OSV one lockfile at a time. |
| <a id="python-severity"></a>[Python severity](reference/rules/ecosystems.md#python-severity) | Audit records the tool-supplied severity and uses `unknown` when none is available. |
| <a id="python-upgrade-targets"></a>[Python upgrade targets](reference/rules/ecosystems.md#python-upgrade-targets) | Orders versions by PEP 440 and checks the combined candidate against known affected intervals. |
| <a id="php"></a>[PHP](reference/rules/ecosystems.md#php) | How audit handles PHP projects; see the linked rules. |
| <a id="locked-audits"></a>[Locked audits](reference/rules/ecosystems.md#locked-audits) | Audits resolved `composer.lock` versions from a private snapshot, with Composer scripts and plugins disabled. |
| <a id="production-and-development-scope"></a>[Production and development scope](reference/rules/ecosystems.md#production-and-development-scope) | Labels `packages` as production and `packages-dev` as development, cross-checking both passes. |
| <a id="vulnerability-scope-and-upgrades"></a>[Vulnerability scope and upgrades](reference/rules/ecosystems.md#vulnerability-scope-and-upgrades) | Reports advisories for direct and transitive Composer packages by project directory and scope. |
| <a id="abandoned-packages"></a>[Abandoned packages](reference/rules/ecosystems.md#abandoned-packages) | Shows publisher abandonment status, from `composer.lock` and with remediation facts from Packagist, and the replacement, separately from advisory counts and the CI gate. |
| <a id="composer-severity"></a>[Composer severity](reference/rules/ecosystems.md#composer-severity) | Keeps the Composer-supplied severity or uses `unknown`. |
| <a id="composer-fix-targets"></a>[Composer fix targets](reference/rules/ecosystems.md#composer-fix-targets) | Records each Composer advisory as unresolved unless a precise OSV fixed event supplies a target. |
| <a id="yarn"></a>[Yarn](reference/rules/ecosystems.md#yarn) | How audit handles Yarn projects; see the linked rules. |
| <a id="yarn-lockfiles"></a>[Yarn lockfiles](reference/rules/ecosystems.md#yarn-lockfiles) | Reads `yarn.lock` of Yarn 1 and of Yarn 2 or later without running Yarn; OSV-Scanner examines a private copy. |
| <a id="yarn-scope"></a>[Yarn scope](reference/rules/ecosystems.md#yarn-scope) | Scope comes from the members' `package.json` roots and the lockfile graph; an unreached package stays production. |
| <a id="yarn-registries-and-other-entries"></a>[Yarn registries and other entries](reference/rules/ecosystems.md#yarn-registries-and-other-entries) | Reads registry settings without saving a URL; private, git, file, link and patched entries are stated. |
| <a id="yarn-cross-check"></a>[Yarn cross-check](reference/rules/ecosystems.md#yarn-cross-check) | A registry package OSV-Scanner did not examine fails the project and keeps the records found. |
| <a id="yarn-drift-and-resolutions"></a>[Yarn drift and resolutions](reference/rules/ecosystems.md#yarn-drift-and-resolutions) | Declarations missing from `yarn.lock` are listed as drift; only the root `resolutions` apply. |
| <a id="yarn-copies"></a>[Yarn copies](reference/rules/ecosystems.md#yarn-copies) | One copy per locked resolution, `name@version`; an entry Audit cannot follow makes the assessment `partial`. |
| <a id="yarn-candidates-and-runtime"></a>[Yarn candidates and runtime](reference/rules/ecosystems.md#yarn-candidates-and-runtime) | Candidates, runtime lifecycle, drivers and freshness as for npm; commands only as confirmed for Yarn 1 or Yarn 4; an unreached copy stays unplanned. |
| <a id="maven"></a>[Maven](reference/rules/ecosystems.md#maven) | How audit handles Maven projects; see the linked rules. |
| <a id="maven-projects-and-modules"></a>[Maven projects and modules](reference/rules/ecosystems.md#maven-projects-and-modules) | A `pom.xml` that no other lists is a project, with the modules it lists; a listed module without a file fails it. |
| <a id="maven-packages-and-versions"></a>[Maven packages and versions](reference/rules/ecosystems.md#maven-packages-and-versions) | Works out the packages of each module as Maven does, from the `pom.xml` files and Maven Central, without running Maven. |
| <a id="maven-fix-targets"></a>[Maven fix targets](reference/rules/ecosystems.md#maven-fix-targets) | The target is the lowest release on Maven Central that clears the advisories with a fixed version; no copies, candidates or plan yet. |
| <a id="age-of-a-fix-target"></a>[Age of a fix target](reference/rules/ecosystems.md#age-of-a-fix-target) | A Maven or Gradle release younger than 24 hours is no fix target; the reports name it with its publish time and the older release that also clears. |
| <a id="gradle"></a>[Gradle](reference/rules/ecosystems.md#gradle) | How audit handles Gradle projects; see the linked rule. |
| <a id="inventory-that-the-build-wrote"></a>[Inventory that the build wrote](reference/rules/ecosystems.md#inventory-that-the-build-wrote) | `--java-inventory` audits a Gradle or Maven project from a CycloneDX file; the packages that the build marked as test packages are development. |
