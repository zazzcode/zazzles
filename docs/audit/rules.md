# Audit rules

[Dependency Audit documentation](README.md) · [Data formats](findings-schema.md)

## Rules at a glance

| Rule | In short |
|---|---|
| [Where findings come from](#where-findings-come-from) | Audit uses installed npm, pnpm, Python and Composer tools; Yarn and Bun are planned. |
| [Repository layout](#repository-layout) | Discovery lists projects by directory and ecosystem, including unsupported and excluded ones, and classifies the layout. |
| [Projects and workspaces](#projects-and-workspaces) | Each lockfile owns one project and its workspace members; competing Node lockfiles in one directory or ambiguous membership fail the project, and a lockfile a claimed member keeps for itself is named as not audited. |
| [Projects and lockfiles](#projects-and-lockfiles) | A project missing an auditable input appears as `no_lockfile`; Node lockfile generation needs explicit approval. |
| [Production and development](#production-and-development) | The `all` and `dev` scopes compare an all-dependencies pass against a production pass on the same lockfile. |
| [One record per version](#one-record-per-version) | Audit shows one record per installed version, with advisories attached by affected range. |
| [Dependency paths](#dependency-paths) | npm paths come from a breadth-first lockfile walk; missing entries use a fallback path. |
| [Counting advisories](#counting-advisories) | Counts deduplicate an advisory across installed versions; package-version records are counted separately. |
| [Fix target and change size](#fix-target-and-change-size) | Audit reports a fix target only when the tool supplies an exact one, and compares parent fixes to installed versions. |
| [Severity](#severity) | Severity is the tool's label; npm supplies CVSS and CWE, and pnpm supplies CWE when present. |
| [Timeouts and cancellation](#timeouts-and-cancellation) | Each command has a positive `--timeout` (default five minutes); a timed-out project fails and the audit continues. |
| [Failures and exit codes](#failures-and-exit-codes) | Exit 3 is incomplete coverage or error, 2 invalid arguments, 1 a threshold advisory, 0 complete and clean. |
| [Tool versions](#tool-versions) | Preflight checks tool versions and required audit flags before running. |
| [Pinned package manager](#pinned-package-manager) | Audit uses trusted PATH executables and the local Corepack pin, with downloads disabled. |
| [What audit never does](#what-audit-never-does) | Audit's only target write is the approved Node lockfile command; tool output is treated as data. |
| [Run folders](#run-folders) | Audit stores findings, HTML, Markdown, a manifest and raw evidence in an explicit output directory. |
| [Limits](#limits) | The report lists run limits; the dependency audit does not assess source-code reachability. |
| [Run evidence](#run-evidence) | Every count names its unit, scope and covered projects; a source that did not complete never yields a zero, and sources' disagreements and unaudited member locks stay visible. |
| [Comparison evidence](#comparison-evidence) | A comparison groups the comparator's own rows; an advisory reads remediated only when every row cleared, with the weakest clear as its strength, and no count is added across comparisons. |
| [Runtime lifecycle](#runtime-lifecycle) | Each recognized project's Node, Python or PHP declarations, read without execution, show the support status of every line in use, by environment; lifecycle is never a finding. |
| [Usage evidence](#usage-evidence) | A lexical scan reports each declared dependency as referenced, not-found or inconclusive; only not-found becomes `remove-unused`. |
| [Dependency maintenance](#dependency-maintenance) | Vulnerability auditing checks resolved direct and transitive versions; `--package-freshness` adds maintenance rows. |
| [Advisory enrichment](#advisory-enrichment) | How audit adds public advisory sources to findings; topics below. |
| [Four public advisory sources](#four-public-advisory-sources) | OSV resolves advisory IDs and aliases; NVD, KEV and EPSS use the CVEs, and only identifiers leave audit. |
| [Source provenance](#source-provenance) | Each source's severity, vector and references appear with provenance; the ordering score comes from one source. |
| [CVSS ordering and the CI gate](#cvss-ordering-and-the-ci-gate) | NVD CVSS 3.1, then 4.0, then OSV or tool score, then severity label orders findings. |
| [Known exploitation and EPSS](#known-exploitation-and-epss) | Shows KEV dates, ransomware use and required action, plus the EPSS 30-day probability and percentile. |
| [Missing advisory evidence](#missing-advisory-evidence) | Records fetched, inapplicable, skipped, missing or failed answers per source; failures appear in limits. |
| [Mechanisms, functions, and NVD links](#mechanisms-functions-and-nvd-links) | Shows the source description, named mechanisms and symbols, and one NVD link per known CVE. |
| [Exact fixed releases](#exact-fixed-releases) | Fills an unresolved fix from an exact OSV or NVD fixed release and recomputes the library target. |
| [Offline and cached results](#offline-and-cached-results) | Reuses shared-cache responses inside their age limit (24 hours, NVD 168 hours); `--offline` makes no advisory request. |
| [NVD access and retries](#nvd-access-and-retries) | Paces NVD to five requests per 30 seconds without a key, 50 with one, and retries only transient failures. |
| [Python](#python) | How audit handles Python projects; topics below. |
| [Pinned requirements](#pinned-requirements) | Accepts exact `==` pins and passes a flattened snapshot of exact pins and markers to pip-audit. |
| [Listed packages](#listed-packages) | pip-audit checks the packages listed in the requirements snapshot; flattened inputs leave directness unknown. |
| [Requirements scope](#requirements-scope) | File names and directories with `dev`, `test`, `lint`, `docs` or `ci` mark development inputs. |
| [Lockfile precedence](#lockfile-precedence) | Audit runs OSV-Scanner on each supported Python lockfile and skips requirements files beside one. |
| [Lockfile scope](#lockfile-scope) | Packages only in `Pipfile.lock` `develop` are development; TOML lockfiles report all packages as production. |
| [Projects without an auditable input](#projects-without-an-auditable-input) | Python project metadata alone yields `no_lockfile` and a printed command for the detected tool. |
| [Advisory lookups](#advisory-lookups) | pip-audit queries the PyPI advisory service; OSV-Scanner queries OSV one lockfile at a time. |
| [Python severity](#python-severity) | Audit records the tool-supplied severity and uses `unknown` when none is available. |
| [Python upgrade targets](#python-upgrade-targets) | Orders versions by PEP 440 and checks the combined candidate against known affected intervals. |
| [PHP](#php) | How audit handles PHP projects; topics below. |
| [Locked audits](#locked-audits) | Audits resolved `composer.lock` versions from a private snapshot, with Composer scripts and plugins disabled. |
| [Production and development scope](#production-and-development-scope) | Labels `packages` as production and `packages-dev` as development, cross-checking both passes. |
| [Vulnerability scope and upgrades](#vulnerability-scope-and-upgrades) | Reports advisories for direct and transitive Composer packages by project directory and scope. |
| [Abandoned packages](#abandoned-packages) | Shows publisher abandonment status and replacement separately from advisory counts and the CI gate. |
| [Composer severity](#composer-severity) | Keeps the Composer-supplied severity or uses `unknown`. |
| [Composer fix targets](#composer-fix-targets) | Records each Composer advisory as unresolved unless a precise OSV fixed event supplies a target. |

## Where findings come from

### What audit does

Audit uses installed tools for npm, pnpm, Python, and Composer-based PHP coverage. Yarn and Bun
are planned.

| Ecosystem | Detection tool | Advisory source | Role of OSV-Scanner | OSV API role |
|---|---|---|---|---|
| npm | `npm audit` | GitHub Advisory Database through the npm registry | None | Enrich advisories and unresolved fixes |
| pnpm | `pnpm audit` | GitHub Advisory Database through the npm registry | None | Enrich advisories and unresolved fixes |
| Python requirements | `pip-audit` | PyPA advisory data through the PyPI JSON API | None | Enrich advisories and supply severity |
| Python lockfiles | OSV-Scanner | OSV | Detect vulnerabilities and report fix minimums | Enrich advisories |
| PHP | `composer audit` | Packagist advisories from GitHub and FriendsOfPHP | None | Enrich advisories and supply fix targets |
| Yarn and Bun | OSV-Scanner | OSV | Detect vulnerabilities | Enrich advisories |

Each advisory has a [source and identifiers](findings-schema.md#advisories-and-fixes).
For npm and pnpm, enrichment can add aliases, affected and fixed versions, CVSS and fixing
commits when OSV provides applicable evidence. OSV-Scanner reads supported Python lockfiles
for vulnerability detection.

### What we recommend

Check which system supplied the advisories before comparing results with another scanner.

### Why

Tools can use different advisory sources and have different rules for grouping packages and fixes.

## Repository layout

### What audit does

Discovery lists projects by directory and ecosystem, including unsupported and excluded projects.
It classifies the [layout and ecosystems](findings-schema.md#findings-schema) as empty, single,
workspace or monorepo. The overview links each project to its details.

### What we recommend

Point audit at the repository root and start with the overview. Set `--ecosystems` for deliberate
scope exclusions.

### Why

The overview makes mixed-language coverage visible. Discovery errors keep the result incomplete.

## Projects and workspaces

### What audit does

Each lockfile owns one project and its workspace members. Workspace claims come from npm's
`workspaces` or pnpm's lockfile importers. Nested independently locked projects can be separate.
Competing Node lockfiles in one directory or ambiguous membership fail the project. A claimed
member that keeps a lockfile of its own is audited through its owner's lockfile, the one the
package manager resolves it from; the member's own lockfile is not audited and the run
conditions name it, for example `. (npm): workspace member api keeps its own lockfile
api/package-lock.json; it is not audited`, so the run is incomplete. The run records the lock's
size and digest and the member's declarations it lacks, and the [run evidence](#run-evidence)
shows it beside the totals it does not change. If the workspace root has
no lockfile, the member's lockfile is the only resolution and the root fails. Discovery skips
symlinked directories, marks relevant symlinked inputs unsupported, and ignores package markers
without dependency fields and generated directories such as `.next` and `node_modules`. It also
skips `.zazzles`, where Zazzles keeps its run records and previews.
[Project fields](findings-schema.md#projects)

A repeatable `--member <dir>` on `audit run` limits the decision view for each selected
workspace. Audit uses target-relative directories and reports a usage error before the
audit if a directory has no unique workspace owner or member attribution is unavailable.
The selection includes copies reached by a requested member, including shared copies.
Rows keep their whole-project order and numbers. Audit retains actions that clear selected
copies, their prerequisites and their joint-group peers. If clearing a copy requires multiple
removals, the credited row lists the earlier removals as prerequisites. Kept rows show
any members outside the closure those actions affect. Other projects retain their whole views. The native audit,
findings, companion and threshold result keep whole-lockfile coverage.

### What we recommend

Commit one lockfile per service or workspace root and keep tracked workspace boundaries explicit.

### Why

A shared lockfile lets the package manager audit the workspace together and preserves the member
associated with each path.

Audit reads the project document of a two-document pnpm lockfile and hashes the entire file.
The run conditions identify the package-manager document and count any advisories exclusive to
its own packages. Non-empty `configDependencies` or ambiguous document structure fail project
discovery. For a workspace member with no lockfile of its own, use the workspace root as
`--target`. Audit reports the owning root before invoking the package manager.

For supported npm and pnpm workspace graphs, the reports count affected copies by member,
severity and scope. A member reaches dependencies through its own production, optional and
development declarations, then follows production and optional dependencies through linked
workspace libraries. A production or optional root edge makes the copy production for that
member. A copy is exclusive if only the member and its linked libraries reach it, ignoring
the workspace root when the root is outside that closure. The root remains listed on each
copy it reaches. If the lockfile omits workspace links or the graph cannot identify a
member's root edges, the run conditions explain why member attribution is unavailable.

## Projects and lockfiles

### What audit does

A supported project missing an auditable input appears as `no_lockfile`. In an interactive terminal,
audit can offer Node lockfile generation with verified settings. It shows the command and expected writes and
requires `y` or `yes` for each project. CI, `--no-input` and nonterminals skip prompts. Failed
generation advises checking the checkout. [Project status and lockfile](findings-schema.md#projects)

### What we recommend

Use the [lockfile commands](install-tools.md#create-a-lockfile) in a trusted checkout, or approve
the displayed operation, then review and commit the changes.

### Why

Generation resolves versions available today. A committed lockfile preserves the versions that
the next audit will examine.

## Production and development

### What audit does

The default `all` and the `dev` scope compare an all-dependencies pass with a production pass
against the same lockfile. Audit matches the package name, known version and advisory IDs.
A version installed at both production and development locations is labeled production.
A production result missing from all, a scope flag contradiction, or a match prevented by
missing evidence fails coverage. `prod` uses only the production pass. Effective settings that
could change scope are rejected when audit cannot neutralize them. Counts and the gate follow
the selected [scope](findings-schema.md#libraries-and-paths).

### What we recommend

Fix production exposures first. Track development-only flaws alongside build and developer tooling.

### Why

Build tools still execute on developer machines and in CI. A missing production pass could
otherwise mislabel a production issue as development-only.

## One record per version

### What audit does

Audit displays a [record per installed version](findings-schema.md#libraries-and-paths). npm
reads the versions from the lockfile and attaches advisories by their affected ranges. It retains
indeterminate matches with a limit and withholds precise version-specific fix claims. pnpm supplies versions per advisory finding. npm's indirect-only
parent entries contribute paths and can supply a fix target.

### What we recommend

Review each installed version and check the package named in its fix.

### Why

Two installed versions can carry different advisories, and a transitive upgrade may require a
change to a direct parent.

## Dependency paths

### What audit does

npm paths come from a breadth-first walk through lockfile dependencies with nearest package
resolution. The walk tracks one shortest candidate per member, first hop and affected install
location. Lockfile version 1 and missing entries use a fallback path with a limit. pnpm supplies its
own paths. The report retains the five shortest distinct candidates and the full
[path candidate count](findings-schema.md#libraries-and-paths).

A peer that the declaring package marks optional in `peerDependenciesMeta` and that nothing
installs is excluded (`optional_peer_absent`), because npm installs it only on demand. Any other
dependency the lockfile cannot resolve is a graph gap, and the run conditions count each such edge
once: `npm dependency graph skipped N missing or unsupported edges`.

### What we recommend

Read the first path as a starting point and check whether the fix names a top-level package.
Use the candidate count to see whether the version occurs through several routes.

### Why

An install path can hide a hoisted package's parent. The displayed chains show how dependency
edges reach that package.

## Counting advisories

### What audit does

The repository headline counts distinct advisory IDs across projects and uses the strongest
observed severity for each ID. The report also gives the affected package-version record count
and the number of record-and-advisory occurrences. Project rows report their own counts. The
same advisory can occur in both production and development-only scope totals.
[Repository totals](findings-schema.md#repository-totals)

An affected installed copy is one lockfile location or snapshot. Several copies can share a
package-version record. Audit publishes a repository copy total when that unit is fully
covered. [Installed copy evidence](findings-schema.md#installed-copy-evidence)

### What we recommend

Compare like units and severity sources between runs. Review any coverage limit before
interpreting a change in totals.

### Why

One advisory can affect several versions and appear in multiple projects. The exposed advisory
records in a tool's output can also differ from its own metadata totals.

## Fix target and change size

### What audit does

npm supplies a candidate package and version when its fix is exact. A parent fix is compared
against the installed parent version where it can be established. A boolean npm fix records
whether the tool knows of a fix. Both boolean values leave the target unspecified and list the
unresolved IDs. An explicit false reports change size `none`.

pnpm takes the highest exact `>=X` lower bound and lists advisories without one as
[unresolved](findings-schema.md#advisories-and-fixes). A record can have both a candidate and
unresolved entries. The report labels such a version as a candidate and shows the number of
unresolved advisories. Downgrades, same-version targets, prerelease targets and unavailable
versions have unknown change size. A minor change below 1.0 is reported as major.

In the pnpm example, Next.js 13.4.19 and 15.0.4 have candidate 15.5.29 (major and minor).
PostCSS 8.4.14 and 8.4.31 have candidate 8.5.23 (minor). sharp 0.33.5 has candidate 0.35.5
(major), and zod 3.21.4 has candidate 4.6.6 (major).

### What we recommend

Batch compatible patch and minor changes after review. Check major and pre-1.0 breaking
changes individually, and inspect every unresolved advisory.

### Why

A candidate reflects the exact fix evidence the tool gave. Change size and unresolved items
help teams plan and test the upgrade.

## Severity

### What audit does

The [severity](findings-schema.md#advisories-and-fixes) is the tool's label. npm can supply CVSS
and CWE. pnpm supplies CWE when present. When enrichment is enabled, the report applies the [CVSS ordering below](#cvss-ordering-and-the-ci-gate).

### What we recommend

Use severity to prioritize review and inspect the advisory details before acting.

### Why

Severity helps order work. Each tool supplies a different amount of advisory context.

## Timeouts and cancellation

### What audit does

Each command has a positive `--timeout`, defaulting to five minutes. A timed-out project is
[failed](findings-schema.md#projects) and the audit continues. An interrupted run stops the tool,
marks remaining included projects canceled and writes the result with incomplete coverage.

### What we recommend

Increase the timeout for a slow registry and resolve failures before relying on the coverage.

### Why

A canceled or timed-out run has incomplete evidence even when it could write a report.

## Failures and exit codes

### What audit does

Exit 3 means incomplete coverage or an operational error. Exit 2 signals invalid arguments.
Exit 1 means an advisory met the configured [threshold](findings-schema.md#findings-schema).
Exit 0 indicates that coverage is complete for the eligible projects and no gate was met.
The gate accepts `critical`, `high`, `moderate`, `low` or `info` and includes equal or higher
severity. An unknown severity meets every threshold. Excluded projects do not participate, and
at least one included project must be audited.

### What we recommend

Use `--fail-on high` in CI and add `--scope prod` for a production-only gate. Investigate exit 3
first. Check the summary and stderr to see which advisories met the threshold.

### Why

Incomplete coverage takes priority over a threshold hit, and unrated advisories still receive
review when a gate is configured.

## Tool versions

### What audit does

Preflight checks the installed [tool version](findings-schema.md#projects) and required audit
flags. If help omits a needed flag, captured invocations can establish capability for a
tested version. A version outside that set can proceed with an untested limit if help confirms
the required flags and its configuration is supported.

The reader requires one complete JSON document with the expected objects and required
entry fields. npm must report `auditReportVersion: 2` and a vulnerabilities object. pnpm must
supply an advisories object and `metadata.vulnerabilities`. A tool error envelope takes
precedence. Exit 0 with a valid report is accepted. Exit 1 additionally requires findings.
Signals, other exit codes, invalid or unrecognized JSON, and positive counts with an empty
finding collection fail coverage.

### What we recommend

Use a [tested version](install-tools.md#nodejs-npm-and-pnpm) and address installation or
configuration hints before treating an audit result as complete.

### Why

Package managers can change report formats and scope flags between versions.

## Pinned package manager

### What audit does

Audit uses executables from trusted absolute PATH entries. It uses the locally available
Corepack pin and records the effective version and [pin](findings-schema.md#projects).
It disables Corepack downloads and project environment-file
loading, and prevents pnpm from downloading a different manager. If the pin conflicts with
the lockfile or a pinned pnpm version is unavailable, the project fails. npm may report a
different installed version with a limit.

The read-only configuration check rejects any `pnpm` setting in `package.json` except an
`overrides` object and uses an allow-list for `pnpm-workspace.yaml`. It accepts top-level
`autoInstallPeers` with a Boolean value. In a workspace the gate reads configuration at the
workspace root and applicable ancestors. The member's own `package.json` settings and
`.npmrc` are outside that check. Override keys may be a package name, `name@range` or
`parent>name`, with a version or range as the value. Link, file, workspace and npm alias
values, URLs and `-` are rejected. A tree that carries the override set the digest recommends
can therefore be audited again. Each `minimumReleaseAgeExclude` item accepts a package name
or pattern and optionally an `@` followed by one or more exact versions joined by `||`.
Audit removes whitespace before validating and recording the exclusion. An invalid item fails
the project's configuration check.

The check admits a minimum release age from one list of locations, which the declaration
reader uses too: the project directory and each ancestor inside the audited repository
(`--target`), where npm reads `min-release-age` (days) from `.npmrc`, pnpm reads
`minimumReleaseAge` (minutes) from `pnpm-workspace.yaml`, and pnpm before 11 reads
`minimum-release-age` (minutes) from `.npmrc`. Lines end at every run of CR and LF, as npm's
`.npmrc` parser and YAML split them, so a bare CR hides no setting. An `.npmrc` key is compared
exactly, as npm does: `MIN-RELEASE-AGE` is not the setting, and as an unknown key it fails the
check. In `pnpm-workspace.yaml` only a plain top-level `minimumReleaseAge:` line is read, and the
check and the reader both require the YAML decoder to read the same key and value; a quoted,
repeated or flow-style key fails. A value is trimmed and loses one pair of surrounding quotes;
it must then be digits with an optional fraction and at most 3,650 days (5,256,000 minutes).
Minutes are rounded to the nearest whole, and a positive value below one minute counts as one
minute, not as an explicit zero. Anything else, such as `abc`, `1e3`, `NaN`, `-1` or `1.`, fails
the project with exit 3 and the unsupported-configuration message, as does the other manager's
key. The key
in an `.npmrc` above the repository, in the user `~/.npmrc`, in pnpm's user `rc`, `.npmrc`,
`auth.ini` or `config.yaml`, in npm's builtin `npmrc` (the file `npmrc` in npm's own package
directory) or in pnpm's global `etc/npmrc` under the Node prefix fails the project with exit 3
and a reason that starts with `release_age_scope_unsupported`; any other setting the audit does
not accept fails those files as it fails the repository's. Audit finds the two installation
files from the resolved tool paths without running the tool: npm's package directory is the
one holding `bin/npm-cli.js` that the resolved `npm` (or its Corepack shim) sits in or beside,
and the Node prefix is `PREFIX` when set, else two directories above the `node` on `PATH`. If
npm's directory cannot be found, or `PREFIX` is not absolute, the project fails closed with exit 3. Environment variables such as `npm_config_min_release_age` are
neither read nor passed to the package manager.

### What we recommend

Keep `packageManager` aligned with the lockfile. Provision the requested pnpm using
`corepack install` in a trusted project. [Pin setup](install-tools.md#package-manager-pins)
Set a minimum release age in the repository's own `.npmrc` or `pnpm-workspace.yaml`, not in
user configuration.

### Why

The pin can affect how the lockfile is read and which report fields the tool emits. Audit reads
a release-age setting only from the repository, so the bundle holds the evidence for every
target. Accepting a setting it does not read could recommend a release the package manager
refuses, and reading user configuration would take evidence from outside the audited tree. A
malformed value fails instead of letting the floor stand in silently.

## Container OS coverage

Image declarations carry source locations, repository references and any declared platform. A
concrete manifest and platform become eligible for observed OS findings when a caller supplies a
matching, hash-checked Trivy v2 report. An index digest needs the original index and a matching
child manifest descriptor. Audit imports OS package revisions from supported Debian and Alpine
results. The image assessment uses its own lifecycle and coverage states. A missing, invalid or
incomplete report provides a coverage reason. Application advisory totals and exit codes continue
to use application dependency evidence. [Container OS evidence](image-os-evidence.md)

## What audit never does

### What audit does

Audit invokes version and help checks and the audit forms required by each source. The sole
target-writing operation is the explicitly approved Node lockfile command recorded in the
[run manifest](findings-schema.md#run-manifest-schema). Tool output is treated as data.
Audit contacts the [four advisory sources and the explicitly enabled package registry](advisory-sources.md). The package managers
contact their registries.

### What we recommend

Install or update tools yourself. Apply dependency changes through your reviewed workflow.

### Why

A report should preserve evidence and leave upgrade decisions under your control.

## Run folders

### What audit does

Audit stores findings, HTML, Markdown, and a [manifest and raw evidence](findings-schema.md#run-manifest-schema).
A run or ingest requires an explicit output directory. Replacement validates the destination
and manages `raw/`, `remediation.json`, `findings.json`, `evidence.json`, `report.html` and
`summary.md`.
It also removes the `advisories/`, `candidate-metadata.json` and `package-metadata.json`
caches an older bundle may hold; responses now live in the
[shared cache](README.md#shared-cache) outside the output directory. A lockfile must retain the
same bytes for both audit passes. A change during the run fails that project.

Replay validates evidence roles, paths and digests before publishing, retaining the producer,
scope, gate, limits, advisory enrichment and coverage outcome. For separately captured JSON, historical tool versions
come from the caller, and the target revision describes the current checkout. Report redraws
HTML and Markdown from findings alone and reproduces the saved exit outcome. Raw files retain
exact bytes and can contain private paths or registry data.

New bundles record effective options, observed or supplied tool versions and enrichment steps.
Raw replay preserves that record. A fresh run using the equivalent flags can pick up updated
advisory data. [Run provenance](findings-schema.md#run-provenance)

### What we recommend

Keep the run folder as the CI artifact and use `audit report` to redraw reports. Review raw
files before sharing them.

### Why

The complete folder supports independent verification after the target and tools are gone.

## Limits

### What audit does

The report shows [run limits](findings-schema.md#findings-schema), including unsupported
ecosystems, incomplete discovery, unknown historical versions and missing evidence. The
dependency audit does not assess source-code reachability. The usage scan is a hint about
whether project files reference a declared dependency, at three levels (`referenced`,
`not-found`, `inconclusive`); it does not show that vulnerable code is or is not reached.

### What we recommend

Read coverage and limits before treating an empty report as evidence about the project.

### Why

The advisory result covers the dependencies and tool data available to that run.

## Run evidence

### What audit does

Every run folder carries `evidence.json`, built from the folder's own files, and `report.html`
and `summary.md` show the same values. It applies these rules:

- **No zero from a failed source.** A count that a covered project cannot supply is null with a
  reason, never 0: a detector that failed, is missing or is stale (`detector_not_complete`),
  copies that were not computed (`copies_not_computed`), records in the unknown scope, which audit
  does not track (`record_scope_not_tracked`), and the scopes a `--scope prod` run did not audit
  (`scope_not_audited`). Each total names the projects it covers.
- **Units are never added.** Affected copies, advisory associations, affected records, distinct
  advisories and the native tool's own total are separate figures, each with its definition. The
  native total keeps the tool's unit: npm counts vulnerable packages and is reconciled against
  its advisory and derived entries; pnpm counts advisories and is not reconciled. Overlap facts
  relate units without summing them.
- **Source states.** Each source of each project and pass scope is `matches`, `no_matches`,
  `missing_input`, `failed`, `stale` or `partial`, with a reason and a next step, and the feed it
  read. The all and production passes keep separate rows even when their inputs are identical.
- **Disagreements.** A tuple where saved sources do not support one claim is an open row: a range
  that excludes the reported version, an invalid OSV interval, a bound the version policy cannot
  parse, an advisory a source does not know, two IDs with no captured alias, or fixed releases
  that disagree. Equal totals across sources are never read as agreement, and without OSV
  details there are no OSV claims.
- **Lock consistency.** An edge whose resolved version is outside its declared range is
  `range_unsatisfied`; a root declaration the lock lacks is `declared_not_locked`. Overrides,
  aliases, local, Git and tarball specs, bundled and excluded edges and unparseable ranges are
  counted as unchecked, never as inconsistent. This is lock-only evidence.
- **Excluded member locks.** A member lock audit did not audit is listed with its owner, member,
  path, size and digest, never changes the owner's counts, makes the evidence incomplete and
  adds the `deployment_context` need. `audit query evidence --link` relates it to a separate
  audit of that member by lock digest only, and the deployment gap stays open.

Installation, tests, hosted checks, an installed inventory and the deployment context are listed
as evidence audit does not observe. [Run evidence fields](findings-schema.md#run-evidence)

### What we recommend

Read the evidence block on the first screen before comparing totals, and audit an excluded
member lock separately before relying on the owner's counts for that member.

### Why

A zero from a source that did not run, or a sum of two units, would look like a result. Keeping
units, states and gaps apart lets a reviewer check each figure against its source.

## Comparison evidence

### What audit does

`audit compare --format evidence|html` shows what a dependency change proved between two saved
folders, and `--parent` adds a third. It decides no outcome of its own and applies these rules:

- **Every count names its basis.** A figure is a comparator tally, a count of comparator rows,
  a count of distinct comparator units (`row_units`) or a count over the two lock inventories
  (`placement`). The placement table describes movement and is never lineage evidence.
- **Tracking status.** Each advisory key of each project is, by the first rule that applies,
  `new` (no unit had it before and a row is new), `partially_remediated` (a row cleared and
  another remains or is new), `open` (a row remains or is new, none cleared), `unverified` (a
  row is inconclusive, the project is on one side only, a unit of the package has an unknown
  status, or no comparator row decided it) or `remediated` (every row cleared). A library takes
  the same statuses from its advisories.
- **Never remediated without evidence.** A one-sided project, an unknown unit or a key no row
  decided is `unverified`, never `remediated`. A clear on a pair that is not bound carries
  `binding_not_bound`. Aliases such as CVE IDs are used to find entries, never to join them.
- **Strength.** `strength` is the weakest clear of an entry, from strongest to weakest:
  `frozen_source` (a frozen feed, or a removal on a frozen pair), `two_sided_predicate`,
  `removal` (on a live feed) and `live_feed_range` (the baseline's range alone). One entry's
  status never changes the comparison's clearance claim.
- **Clearance claim.** `complete_for_scope` needs both folders on one observed frozen feed, a
  bound and complete comparison with complete detection, at least one affected baseline unit,
  and no remaining, new or inconclusive transition. Otherwise a comparison with a clear is
  `partial` with each unmet condition, `none` without one, or `no_baseline_association` when the
  baseline has no affected unit.
- **No sums across comparisons.** A chain's `parent_step`, `immediate` and `full_stack` are
  three separate comparator runs. No field adds counts across them, across siblings or across
  units of different kinds.

[Comparison evidence fields](findings-schema.md#comparison-evidence)

### What we recommend

Read the clearance claim and the tracking strength before reporting a CVE as remediated, and
replay both states on one frozen feed when the strength is `live_feed_range`. Compare two
candidates from one parent as two invocations.

### Why

Grouping rows the comparator already decided keeps one source of truth for each outcome, and a
weakest-clear strength shows how far each result can be trusted. A step-by-step sum would credit
a fix that a later step undid.

## Runtime lifecycle

### What audit does

For every recognized npm, pnpm, Python and PHP project, Audit reads the runtime declarations
below and states the support status of each line they name, at the assessment instant and on the
schedule snapshot saved in `raw/run.json`. It runs nothing to read them: no package manager,
interpreter, build hook or plugin, and no network request. Each file is a regular file inside
the target, at most 1 MiB, read without following a symlink. A file that fails those checks is
the limit `runtime_declaration_unreadable:<file>`, never a guessed line. Declared text is
cleaned before it is read: nonprinting runes, such as a byte order mark or a zero-width space,
and local paths are removed. Text still longer than 256 bytes is cut, states no line and carries
`declaration_oversized`.

| Runtime | Source | Declaration | Environment |
|---|---|---|---|
| Node | `engines` | `package.json` `engines.node` | `project` |
| Node | `nvmrc`, `node_version_file` | `.nvmrc`, `.node-version` | `local` |
| Python | `requires_python`, `poetry_python` | `pyproject.toml` `project.requires-python`, `tool.poetry.dependencies.python` | `project` |
| Python | `python_version_file` | `.python-version`, each line | `local` |
| Python | `lock_requires_python`, `environment_marker` | `uv.lock`, `poetry.lock`, `pdm.lock`, `pylock.toml`, `Pipfile.lock`; `tool.uv.environments` | `lock` |
| Python | `detector_interpreter` | The interpreter pip-audit ran under | `audit_tool` |
| PHP | `composer_require` | `composer.json` `require.php` | `project` |
| PHP | `composer_platform`, `lock_platform_override` | `config.platform.php`, `composer.lock` `platform-overrides.php` | `platform` |
| PHP | `php_version_file` | `.php-version` | `local` |
| All | `setup_node`, `setup_python`, `setup_php` | GitHub Actions setup step: a literal, a finite `matrix` list or a `*-version-file` input | `ci` |
| All | `container_stage` | A `node`, `python` or `php` image in a Dockerfile stage, Compose service or workflow container | `build`, `runtime`, `ci` |
| All | `runtime_evidence` | A `--runtime-evidence` or `--php-runtime-evidence` record | `observed:<environment>` |

- **Rows.** `findings.runtimes.summary` has one row per project, runtime, environment and
  context, and a `project` row for every recognized project. A context separates deployables:
  `<workflow>#<job>` in CI, the Dockerfile or `<compose file>#<service>` for images. Separate jobs
  or Dockerfiles are separate rows, never a conflict.
- **Status.** Within a row an exact release or line governs, and floors and ranges are listed
  only. Without one, the lowest line each floor or range admits governs. The row shows every
  governing line and the most severe status: `eol`, then `ending`, `unknown`, `supported`.
  `conflict` marks two single-valued declarations that name different lines in one row, such as
  `.nvmrc` 18 and `.node-version` 20, or a `config.platform.php` 8.1.27 and a lock override
  8.2.0. Only exact releases and lines are single-valued: floors, ranges, a CI matrix and several
  lock targets are never a conflict, and no row picks the newest declaration.
- **Bindings.** A file in the project directory binds `direct`; an ancestor's `.nvmrc`,
  `.node-version`, `engines.node`, `.python-version` or `.php-version` binds `inherited`. The
  Node pin walk matches Node binding: a directory whose pins name no exact release, such as
  `lts/*`, `20` or two pins that disagree, is kept and passed, and the nearest exact pin above
  it is read too. A
  repository workflow, an image file above the project or a file reference binds `indirect`. A
  measured release binds `observed`, and the auditor's own interpreter `detector`, which never
  governs a row.
- **No guessed line.** A floating alias (`lts/*`, `python:3`, `php:8`, `latest`), a disabled
  platform (`config.platform.php: false`), a file reference, an unresolved variable or a
  `matrix.include`-only key states no line, so its row is `unknown`. A matrix list that
  `matrix.include` entries extend keeps its listed lines with `matrix_include_unsupported`,
  because the included values are not read. `pypy3.10` is
  `unsupported_implementation`. A distribution image such as `ubuntu:24.04` yields no line, and a
  distribution suffix such as `-slim-bookworm` never changes the upstream line's status.
- **Upstream schedules only.** The status is the upstream project's schedule. A distribution or
  vendor that backports fixes to an end-of-life line is not modeled.
- **Suggestion.** `suggested` is the runtime baseline's recommendation from the row's highest
  governing line, never below the project row's lowest line.
- **Coverage limits.** `deployment_unobserved` marks a project without a `runtime` or
  `observed:*` row. `runtime_declaration_cap` stops at 2,000 declarations, and
  `runtime_project_excluded:<dir>` names a project `--ecosystems` excluded.
- **Measured releases.** `--runtime-evidence FILE` (repeatable, at most 100 files of 32 KiB)
  records one measured release:
  ``{"schema": "zazzles.audit.runtime-observation/v1", "project": "services/api", "environment": "production", "runtime": "python", "version": "3.11.9"}``.
  The project must be recognized, of the runtime's ecosystem and not excluded by `--ecosystems`,
  and `version` an exact release.
  A project, runtime and environment may be measured once across `--runtime-evidence` and
  `--php-runtime-evidence`, whose `php` value also yields this row.
- **Replay.** Replay derives the rows again from the saved declarations, snapshot and
  `assessed_at`; a later clock or binary changes nothing. A tampered or swapped object, or an
  image reference the bundle does not hold, is refused. Each container declaration is derived
  again from the saved platform images, and a literal setup step from its text, so a changed
  line, role or binding is refused too. A saved algorithm other than the build's
  is derived again only with `ingest --raw --reevaluate`. `lifecycle_replayed_by` records
  `ingest_raw` or `enrich`.
- **Reporting.** The report's run conditions and `summary.md` end with a lifecycle block of at
  most four lines: the most severe status of each runtime with its row counts; the assessment,
  `fresh` or `replayed` by `ingest_raw` or `enrich` as `lifecycle_replayed_by` records it, never
  inferred from timestamps, with `assessed_at`, the schedule `id`, the SHA-256 of its canonical
  bytes and its age, and beside them the companion's `candidate_assessed_at` and schedule; the
  evidence not available; and a pointer to the full rows. The five availability statements are
  "recommendations not requested" (no `--remediation-facts`), "recommendation provider failed"
  (a registry lookup the recommendations needed failed or timed out: `metadata_unavailable` or
  `metadata_timeout`), "recommendation provider skipped" (a lookup the recommendations needed
  was never made: `metadata_missing` for an offline run or a replay whose saved inputs hold no
  answer, `metadata_limit` for a lookup the run's limits stopped or a re-evaluation answered from
  inputs that lack the package; both statements appear when both apply, and an incomplete
  answer, `metadata_incomplete`, is neither), "package freshness not requested" (no
  `--package-freshness`) and "lifecycle not recorded (older bundle)". Below the block,
  `summary.md` lists up to 10 rows needing attention (`eol`, `ending` or `unknown`) in summary
  order, each with the section's fields in short form (the first declaration source by location,
  the evaluation runtime and first blocker, the missing evidence and the conflict mark), and
  counts the rest; they collapse with the block. The `Runtime lifecycle`
  section shows 30 rows and folds the rest. A view only renders `findings.runtimes`, the
  companion and `raw/run.json`; it computes no status of its own, and `evidence.json` and
  `audit compare` hold no lifecycle field. Runtime maintenance, package deprecation, abandoned
  packages and advisories keep separate labels and `data-category` values in the report.

### What we recommend

Upgrade `eol` and `ending` lines first where they run: the `runtime` and `observed` rows. Read a
floor row as the oldest line the project still admits, not the line it runs. Supply a measured
release with `--runtime-evidence` when deployments are not declared in the repository.

### Why

A dependency audit can be clean on an end-of-life runtime. Keeping each declaration with its
source, environment and binding shows which line a deployment actually uses, instead of one
inferred version. Lifecycle is evidence, not a finding: it changes no count, total, exit code
or `--fail-on`.

## Candidate recommendations

Enable `--remediation-facts` to compare published releases with the selectors and
advisories evidenced in the audit. Audit first checks whether the current declarations
can clear the known copies with a refresh. It then checks exact controller releases.
A shared-parent recommendation names the required child and intermediate resolutions,
their selectors, and any manifest edits. A missing edge can hold a completeness claim
while an independently evidenced candidate remains visible. The summary and HTML report
show the covered and remaining locations and link the detailed remediation evidence.
Use a verified package-manager preview and a new audit to establish installed clearance.

| Input | Recommendation evidence |
| --- | --- |
| npm lockfile v2 and v3 | Manifest roots, nested and hoisted copies, known peer selectors, and public npm registry metadata. An entry without `resolved` comes from the configured default registry. A single declared project OS or CPU can rule out an optional locked package with matching platform evidence. |
| pnpm lockfile v9 | Importers and peer-qualified snapshots. An integrity-only resolution comes from the configured default registry. When a snapshot omits a selector, Audit can recover it from the exact installed public release if it admits the locked resolution. |
| `uv.lock` v1, revisions through 3 | Public registry source, a matching `pyproject.toml`, exact locked references, and captured marker bindings. Workspace members require their own matching declaration. [uv project configuration](https://docs.astral.sh/uv/concepts/projects/config/) |
| `poetry.lock` 2.1 | Matching `pyproject.toml`, package groups, selectors, and captured marker bindings. |
| `pdm.lock` 4.5.0 and 4.6.0 | Matching `pyproject.toml`, recorded groups, one recorded target, and dependency selectors. [PDM lock targets](https://pdm-project.org/latest/usage/lock-targets/) |
| `Pipfile.lock` spec 6 | Published fixes on public pins in the default and develop groups. A flat pin keeps its parent and directness unknown. |
| `pylock.toml` 1.0 | Published fixes and marker-aware inventory. Controller coverage requires captured roots and dependency references. A missing original selector can leave the minimum unknown. |
| Flat Python requirements | Public pinned requirements and the saved pip-audit response establish published fixes with unknown parent and directness. |
| Composer 2 lock with manifest | Production and development declarations, numeric stable releases and Composer constraints, Packagist release metadata including `conflict`, `provide` and `replace`, and evidenced PHP, extension and plugin API versions. Symfony uses this adapter. Ambiguous aliases, platform conflicts, or unbound runtimes hold the affected paths. [Composer repository metadata](https://getcomposer.org/doc/05-repositories.md#metadata-url-available-packages-and-available-package-patterns) |

Python uses normalized PyPI identities, PEP 440 versions and selectors, and the marker
values the saved inputs establish. Unknown extras, groups, platform variants, and
unbound markers hold the affected path. Yanked files are ineligible. Audit can use a
public portable artifact to establish release availability. Clearance through new
dependencies needs release metadata tied to the applicable artifact. A pip-audit
fix list supplies its exact fixed versions. Captured OSV intervals can supply additional
affected-version evidence.

### How targets are chosen on real graphs

These rules model package-manager behavior and, where the project shows the tool, framework,
plugin and runtime conventions. [Rule layers](../dependency-remediation-flow.md#the-three-rule-layers)

- **Default registry.** An npm entry without `resolved`, or a pnpm integrity-only entry, counts
  as a public copy only when no registry other than the public npm registry is configured in
  the environment, user, global or project `.npmrc`, or in `pnpm-workspace.yaml`. A scope
  registry also holds the project.
- **Runtime floor.** Without an exact pin, Node binds to the lowest version the root
  `engines.node` admits, and PHP to the lowest version the root `require.php` admits.
  Extensions bind to that PHP version, and `composer-plugin-api` to the lock's
  `plugin-api-version`. The declared floor binds the current runtime; only the runtime
  baseline below can evaluate on a newer supported line. A nested
  Node project without its own pin or `engines.node` inherits the nearest `.nvmrc`,
  `.node-version` or `engines.node` in a parent directory up to the target root, and the
  companion records where the binding came from. Container files and CI do not change the
  binding. The run conditions of the digest name the runtime's images beside the floor, such as
  ``Runtime: `node` `20.0.0` (eol); images declare `node:22-slim`; evaluated on `26.x`;
  target `26.x` (`newest_maintained`; fallback `24.x`).``, from
  the image declarations the platform inventory records (a Dockerfile, a Compose file or a
  workflow container, at or under the project's directory). A Composer or pinned Python project
  whose copies were not computed gets the same runtime clause after its "copies not computed"
  clause. The binding never uses the Node
  version a CI step sets (`actions/setup-node`), so the line names no CI version. Maintenance
  rows and the [runtime lifecycle](#runtime-lifecycle) do read that step.
- **Runtime target and fallback.** At the assessment time, Audit starts with the newest
  maintained Node.js LTS line, Python stable line or PHP supported branch at or above the
  current line. Node.js and PHP step down when a locked range excludes a newer line.
  Audit records the target in `recommended` and explains it in `recommended_reason`.
  The project manifest and PHP platform pin appear as impact because an upgrade can edit them.
  Audit uses the saved root `engines.node` for npm and pnpm impact, preferring it to the npm
  root lock mirror. The npm root and its declared workspace members are editable. A locked
  local dependency outside those members participates in admission. The fallback is the earliest
  compatible maintained line with at least twelve months of security support and has its
  own impact. If no maintained line is compatible, the target explains the blockers on the
  newest line. With no maintained line at or above the current one, the target is absent.
  When the Node.js or PHP binding is end-of-life or ending, or when it is unbound, Audit
  evaluates on the target if that moves it forward and puts the runtime action first. A
  supported binding stays. Python keeps its current assessment and evaluates prospective
  lines through projections.
- **Baseline evidence.** `current_basis` names the kind of the bound Node.js or PHP value: an
  `.nvmrc`, `.node-version`, `config.platform.php` or lock `platform-overrides.php` pin is
  `exact`; an `engines.node` or `require.php` lower bound is a `floor`, never the running
  release; nothing bound is `unbound`. A `config.platform.php: false` keeps a visible PHP
  baseline with `current_source: platform-disabled`, unknown status, `unbound` and no move;
  Composer still holds its paths as `runtime_incompatible`. Audit reports the target and
  fallback with the locked PHP requirements it can assess. `conflicts` lists the project's
  [runtime lifecycle](#runtime-lifecycle) rows whose pins disagree, and `observed` the releases
  measured with `--runtime-evidence` or `--php-runtime-evidence`, each with its line's status.
  Neither changes the binding, so a server and a CLI release are both listed and never
  conflict. Python binds an exact or line `.python-version` first, then an exact or line lock
  record (`Pipfile.lock` `python_full_version` or `python_version`), then the project's
  `requires-python` floor as written: `>=3.9.2` is `3.9.2`, `>=3.9` is the line `3.9`, never a
  padded patch; its `current_basis` is `exact` for a release, `line` for a major or minor
  line and `floor` for the floor. A `.python-version` and a lock record on different lines leave Python
  `unbound` with the limit `python_current_conflict:<local>|<lock>`. A Python current that is a
  line is met by a target's `Requires-Python` only when it admits the whole line.
- **Python projection.** When the bound Python line is end-of-life, ending or unbound and a
  target exists and the project has a recommendation, Audit projects the newest maintained
  line. If it has blockers, Audit tries the next maintained line and the fallback. The newest
  tried line without blockers becomes the target. If every tried line has blockers, Audit
  retains the newest with its blockers. Audit projects at most three lines. A projected
  fallback keeps its own assessment, including any blockers and uncertainty. A forward
  target or an unbound scenario can add projected plan actions. A same-line target for bound
  Python reports `no_forward_runtime_target` and keeps the current plan actions. The current
  assessment, its copies, counts and coverage stay bound
  to the original environment. The projection evaluates `Requires-Python` and
  `python_version` or `python_full_version` markers over every final release of the line
  (`3.12.0` up to `3.13`), never one invented patch: admitted on the whole line is
  `conditional`, on part of it `conditional` with `patch_dependent`, on none `blocked` (with
  `requires_newer_than_recommended:<line>` when only newer lines are admitted,
  `requires_unscheduled_line:<specifier>` when no line the schedule lists is admitted, else
  `excludes_recommended:<specifier>`), and an unreadable specifier `unknown`. A release the
  line admits that something other than the line holds, such as release age or a peer, is
  `unknown` with that reason. It records in
  `runtime.projections` the recommendations whose outcome differs, the project, lock, locked
  release and candidate `Requires-Python` that exclude the line, the marker edges the line
  activates or removes (an affected copy behind a removed edge keeps its finding; a
  `requirements` or `Pipfile.lock` entry compares its marker using the input's bound environment,
  even if that environment selects no packages. Package variant markers participate in the
  same comparison. A matching lock copy of a root declaration is folded into its manifest row,
  and independent transitive edges keep their own source and predicate. An activated edge has
  a locked location only when its selector resolves in the projected graph), the input files
  to regenerate, and its limits: `metadata_unavailable:<package>` when registry
  metadata could not be read (that change is `unknown`; the finding stays),
  `marker_unbound:<variable>`, `implementation_unknown`, `patch_dependent` and
  `group_not_evaluated:<group>` for an optional-dependency group, `marker_change_unverified`
  for an edge whose marker the line leaves open (`unknown`), and `extras_unbound:<package>` for
  a dependency requested with extras: extras are not bound, so that edge is `unknown` and the
  projection is never `compatible` behind it. The project's and the
  locks' `Requires-Python` come from the [runtime lifecycle](#runtime-lifecycle) capture:
  `requires-python` and Poetry `python` for the project; `uv.lock` and `pylock.toml`
  `requires-python`, `poetry.lock` `python-versions`, `pdm.lock` target `requires_python` and
  the `Pipfile.lock` interpreter for the locks. Intersect the project constraints to derive both
  its tested range and any project blocker. A lock admits the union of its recorded alternatives.
  Partial admission by a lock or locked release adds `patch_dependent`. Unreadable or truncated
  declarations add `project_requires_python_unknown` or `lock_requires_python_unknown:<file>`.
  Missing locked artifacts and unreadable locked-release constraints add package-specific
  limits. The plan then
  starts with `runtime-upgrade`, keeps the current actions in order and appends each action only the
  projection finds with `basis: projected` and `prerequisite: runtime-upgrade`, keeping its
  recommendation's original advisories. A current recommendation is matched by its
  controller, or by an affected copy when the line links a controller the current graph left
  open. A copy only the line reaches gets a separate `changes` entry with current status
  `absent` and its original `advisory_ids`, including when the controller already appears in
  the current evidence. Blocked and unknown projected outcomes are recorded even without an
  action. Projected actions link to the evidence for newly reached copies. An action that names no advisory is not appended, with the
  limit `projected_action_unlinked:<package>`. An input whose graph cannot be built adds
  `projected_graph_unavailable:<file>`, and a reason or run-wide limit the projected assessment
  reaches that the current one does not, such as an evidence budget stop or an edge gap, is kept
  among the limits. The projection is `blocked` when the project's own `Requires-Python`
  excludes the line, `unknown` when no recommendation could be judged on it, `compatible` when
  nothing changes or limits it, else `conditional`. An appended action's target needs the
  recommended runtime in the digest (`needs_recommended`). Nothing is resolved: a case that needs a fresh resolution is
  `unknown`.
- **Impact by line.** Impact is also computed on the current bound value, so a row for
  the current line appears even when nothing moves. Each row names its `line` and `reason`:
  `requires_newer` when every release the range admits is newer than that line;
  `requires_newer_patch` when the range admits the current line, but only from a later patch
  than the bound value (`^24.15.0` against an `engines` floor of 24.0.0); else `excludes_line`,
  when an upper bound or exclusion removes the line. On a floor, a `requires_newer_patch` row on
  the current line shows the floor is stale within its line, and a `requires_newer` row that the
  floor's whole line is too old for a locked package. A locked `requires_newer` row on the
  target adds `recommended_below_locked_minimum`. Audit includes the impact of newer lines
  it stepped over and records which lines have no compatible destination. Composer uses
  numeric constraint boundaries to distinguish a later patch from a newer line, including a
  minimum beyond the saved schedule.
- **Prerequisite links.** When the plan moves Node.js or PHP, each package action's target
  release is matched against the current value with the eligibility matching
  (`engines.node` or the Packagist release's PHP and extension requirements against the
  pre-move Composer platform). An action whose target release declares no
  runtime requirement works on any runtime and stays independent, even when the current
  runtime is unbound. An action admitted on the current bound value stays independent; a
  floor is matched as its own release (18.0.0 for `>=18`), so a release that needs a later
  patch of the floor's line links. One admitted only on the moved line gets `basis: runtime`
  and `prerequisite: runtime-upgrade`; one whose release evidence is missing or whose
  requirement cannot be matched gets the same link with
  `prerequisite_reason: release_requirement_unknown`. An unbound current runtime links every
  other package action, with `prerequisite_reason: current_runtime_unknown`. Actions, their
  order and eligibility do not change.
- **Runtime schedule boundary.** Every schedule end date is the first unsupported day, at
  00:00 UTC. A line is end-of-life from that instant and ending when it falls within a year of
  the assessment. When a source states only the month, the line is ending from the month's
  first day and end-of-life from the next month's first day, and the status says
  `end_month_precision`. A line not yet released, still in prerelease, or missing from the
  schedule has unknown status. A maintained target has been released and is still supported.
  For Node.js, it must also have reached LTS. A snapshot with no Node.js LTS dates uses its
  fallback as the target with `stepped_down:lts_unrecorded`. With less than a year of support
  left on every maintained line, Audit reports `no_line_with_twelve_months` and has no fallback.
- **Schedule provenance.** A bundle whose runtime baseline was evaluated saves the schedule
  snapshot inline in `raw/run.json`, and each baseline names its identity.
  Replay, `audit query` and `audit report` read the saved snapshot, never the one built into
  Audit. The snapshot must satisfy its schema, match its recorded digest and stay within 1 MiB
  of canonical bytes in a manifest of at most 16 MiB. Each baseline's ID, digest and any
  recorded retrieval date must match. A
  bundle saved before schedules were saved is read and re-evaluated on `legacy-2026-12-07`, the
  conversion of the earlier built-in tables, with the limit
  `schedule_assumed:legacy-2026-12-07`. An assessment more than 90 days after the snapshot's
  retrieval date has the limit `schedule_stale:<runtime>`; one before it, `schedule_future`.
- **Evidenced routes first.** Audit first looks for a plan whose every dependency route is in
  the lockfile. When none exists because a changed release declares dependencies the lockfile
  cannot route, or a refreshed child has dependencies of its own, Audit searches again and lets
  the package manager resolve those dependencies afresh. That plan lists each such dependency
  as a `dependency-resolution` action and always requires resolution. Its coverage stays
  partial. A resolved dependency is expected at a locked copy that already satisfies every
  selector, because package managers keep it; otherwise at the highest admitted release, which
  must not be one that captured advisories mark as affected. An affected kept copy stays in
  `remaining`. An affected copy that an evidenced route no longer reaches remains with
  `requires_resolution`, unless no changed release declares its package and every
  dependency resolved afresh is a terminal release. Then the copy leaves the install and is
  covered as `removed_by_target`.
  **In-range refresh before a breaking route.** When the evidenced plan crosses a breaking
  boundary (a major, or a 0.x minor) and the in-place trial, with the controller where it is, was
  held only by `child_routes_unverified`, Audit runs the resolution pass on that trial too. For
  each dependency of a refreshed child that no locked copy serves, the pass needs the
  package's registry document and published advisories, resolves it to the release the package
  manager would install and requires that release to be clear; a live run fetches and saves them
  with the candidate inputs, and a bundle without them keeps the hold. A refresh that then
  clears every copy the breaking plan covers is the recommendation: its `child-refresh`
  actions carry `resolves_to` and join the refresh set, and the breaking release stays listed as
  the `full_coverage` alternative. A refresh that clears only some of those copies loses to the
  plan that covers more. The digest no longer notes `no_within_line_evaluated` when the in-place
  trial ran; it notes `no_within_line_candidate` when that trial found nothing.
- **Projected trees.** When a newer controller release declares dependencies the lockfile
  cannot route, the search above stops one level deep. After the search, Audit therefore
  projects the tree such a release would install from captured registry metadata: the newest
  eligible stable release of the installed line, of each of the three nearest later breaking
  lines and of the newest line, and the minimum alternative, when that release's trial holds
  `changed_dependency_route`, `child_routes_unverified` or `requires_resolution` (a release
  held only by a peer it cannot route is not projected and keeps `changed_dependency_route`).
  A dependency reuses a locked copy where the package manager would: for npm the dependent's
  own copy or the nearest admitted copy in an enclosing `node_modules`, for pnpm an admitted
  copy already reachable from the controller, for Composer and Python lockfiles the locked
  version when every selector, old and new, admits it. A reused copy keeps its locked subtree.
  Any other dependency is resolved to the highest stable release its selector admits, as the
  package manager would pick it, and expanded in turn. The projected trial replaces the
  release's entry in `evaluated[]` (`projected`, `remaining`). An affected copy the projected
  tree keeps at its location, because the release or a package it resolves afresh reuses it,
  is judged by the member rule on the selector that reuses it; a copy another declared dependency
  reaches stays `separate_controller`; otherwise the copy is `removed_by_target` when the tree
  holds no package of its name, `replaced_by_target` (with `target`, and `becomes` when the
  clean version is a reused locked copy) when it holds the name only at unaffected versions, and
  `projected_affected` when it holds an affected version. A vendored copy follows the vendored
  routes below. A projected target replaces the target the search found only when it clears strictly
  more copies and crosses no more breaking boundaries; among projected targets the lowest breaking distance wins, then the most copies
  cleared, then the highest version. A projection that installs afresh a version captured
  advisories affect (`introduces`), or whose advisory capture is incomplete, is never selected
  and clears nothing in the second case; it is listed as an alternative with reason
  `introduces_affected` or `advisory_scope_partial`. A breaking projection that clears more
  than the selected target is the `full_coverage` alternative. Unmet peers of projected
  packages are listed and do not hold; a peer whose provider the projection changes holds with
  `projection_peer_unresolved`. A projection stops, leaving the trial `unknown`, with
  `projection_limit` (more than 2,000 package versions, the controller's visit allowance, or
  120 seconds of projection fetches in the run), `projection_metadata_incomplete` (a missing or
  incomplete packument, or the projection's own run-wide allowance of 2,000 lookups, separate
  from the capture's), `projection_opaque_dependency`, `projection_selector_unknown` or
  `projection_conflict`. `limits` names `projection_lookups` or `projection_time` when the run
  reached them. Every stop is saved with the candidate inputs, so a raw replay stops at the same
  package. A selected projection is a forecast: it keeps `requires_resolution` and the
  package manager's preview remains the proof. Why: a later line that drops a deprecated
  package was reported `unknown`, although the captured metadata showed which copies leave.
- **Peers.** An optional peer the project does not install constrains nothing. An optional
  peer the dependent would resolve to an installed copy of must admit that copy. An installed
  peer stays in place while the new peer selector still admits it.
- **Overrides.** npm and pnpm apply overrides only from the project's root manifest, so the
  overrides a dependency release publishes are ignored. A root override that Audit does not
  model, such as `lru-cache@^11` or an override scoped to one parent, holds only the packages
  it can pin. A `$name` value follows the root declaration. A root override of the form
  `name: range` that the locked copy satisfies replaces the ranges its dependents declare:
  every check treats a release the override admits as admitted for every dependent, and a
  refresh forecast (`resolves_to`) is the highest release of the override's range, subject to
  the release age, not of the dependents' ranges. A copy it governs is therefore cleared by a
  refresh of the package, and `audit query release` answers `clears` for a release of its range
  that the dependents exclude. A release outside the override's range still needs the override
  changed: the recommendation lists `remove-override` and holds the copy
  `override_removal_requires_resolution`. The first-pass candidate list keeps its own hold,
  `override_unverified`, for every copy that carries an override. Why: a copy kept outside its
  parents' ranges by an override was credited to a parent upgrade that npm does not act on.
- **pnpm overrides.** pnpm overrides are read from the lockfile, `pnpm-workspace.yaml` and the
  member manifests. A plain `name: range` override is the selector for its package exactly as
  an npm one is (above): a copy the range admits is cleared by a refresh, the forecast is the
  range's highest release, and `audit query release` answers by the range. The same name with
  two different ranges, or also pinned by a scoped key, is held. Any other key (`name@range`,
  `parent>name`) is not modelled: the package it pins, the last name of a `parent>name` chain,
  is held as an unverified override (`override_unverified`; Audit names no route for its copies)
  and the rest of the project is assessed. A key of another shape, or an unreadable declaration,
  holds the project (`overrides_incompletely_captured`, `declarations_unavailable`).
- **Every published advisory.** When OSV is a selected source, Audit also asks OSV for every
  advisory published for each package whose releases it looks up, and saves the answer with
  the release evidence for replay. Every target, next step and resolved release is checked
  against those advisories as well as the ones found on installed copies, so Audit never names
  a release that a known advisory covers. Withdrawn advisories are ignored. When the lookup
  is offline or fails, Audit checks only the advisories found on installed copies.
- **Advisory bounds.** An npm OSV bound written as `13.0` is read as `13.0.0`. A Composer
  pre-release bound such as `6.0.0-BETA1` orders every stable release as its base release does.
- **Composer relations.** A release that conflicts with a locked version is ineligible, and so
  is a release that a locked package declares a conflict with. A
  release that changes the packages its installed release provides or replaces stays unknown.
- **Release age.** Audit never names an npm or pnpm release younger than its floor, one day
  by default, measured from the registry publish time to the saved assessment time. Compromised
  and malicious releases are usually found and unpublished within hours, so a day-old minimum
  keeps a planned upgrade from installing one, and pnpm 11 refuses younger releases by default
  anyway. The project's own minimum applies when it is longer: pnpm `minimumReleaseAge` in
  `pnpm-workspace.yaml` (minutes), `minimum-release-age` in `.npmrc` before pnpm 11, the pnpm 11
  default of 1,440 minutes, or npm `min-release-age` in `.npmrc` (days), from the
  [supported locations](#pinned-package-manager). The project's
  `minimumReleaseAgeExclude` entries, including those beside the pnpm 11 default, relax only the
  project's minimum, never the floor; as in pnpm, `*` in an entry matches any characters. A
  release that is too new is not a target; when it is the lowest clearing release, the step is
  `upgrade-blocked` with `release_too_new` and its publish time, so a re-run after the wait
  names it. A release without a publish time stays unknown, and an installed release is never
  held. `--min-release-age` takes whole minutes; `0` turns the
  floor off, and a longer value such as `72h` raises it. Composer and Python releases have no
  floor yet. Every run saves the declaration and, with candidate evaluation, the floor and the
  effective minimum as [`projects[].release_age_policy`](findings-schema.md#projects), with or
  without `--remediation-facts`. The run conditions of the report, `summary.md` and `digest.md`
  state it for each npm and pnpm project before any finding, in the same words: `Release age:
  declared 60 minutes (pnpm-workspace.yaml); effective 1440 minutes (zazzles-floor).`, with
  `declared none`, `declared disabled (.npmrc)` for an explicit zero, `declared unknown` when the
  pnpm version is unknown, or `effective: not applied (candidate evaluation off)`. A bundle saved
  before the record has no captured policy; when its companion records the minimum the
  candidates applied (`candidates[].release_age`), the line reads `Release age: declared not
  captured; effective 1440 minutes (zazzles-floor).` from that record, and otherwise `Release age:
  not captured.` Replay never infers a policy that was not captured. A release-age wait, also called a dependency cooldown, is a common defense: pnpm
  11 turns it on for every install, and Renovate and Dependabot offer it for update pull
  requests. Dependabot skips its cooldown for security updates; Audit applies the floor to fixes
  too, because a compromised fix release is the same risk, and shows the waiting fix so you can
  decide. [pnpm supply-chain security](https://pnpm.io/supply-chain-security) ·
  [pnpm 11 release notes](https://pnpm.io/blog/releases/11.0) ·
  [Renovate minimum release age](https://docs.renovatebot.com/key-concepts/minimum-release-age/) ·
  [Dependabot cooldown](https://github.blog/security/supply-chain-security/the-case-for-a-cooldown-why-dependabot-now-waits-before-issuing-version-updates/) ·
  [Datadog Security Labs on dependency cooldowns](https://securitylabs.datadoghq.com/articles/dependency-cooldowns/)
- **Deprecated releases.** A deprecated npm release is never named as a new target or step. A copy
  whose clearing releases are all deprecated, or whose package's newest release is deprecated
  with none clearing, gets a `replace` step with `no_clearing_release_deprecated`. An installed
  release can stay even when deprecated; a controller's flag is reported as
  `installed_deprecated`. Packagist's `abandoned` flag covers every release of a
  package, so it does not hold a Composer upgrade.
- **Plan and next steps.** Audit combines a project's recommendations into one plan that
  covers the most affected copies, merges identical actions and names conflicting targets.
  For each copy a recommendation leaves, Audit names the highest compatible eligible clearing
  release, on the same major line as the lowest one, and how to reach it: a lock refresh when the selectors already admit it, a manifest range to edit,
  a parent release that admits it, or an override (npm and pnpm only). A parent upgrade is
  named only when it can be carried out: every selector of that parent admits the new parent
  release, or is a root declaration the step lists for editing. A refresh also names the
  release the package manager selects today, the highest stable release every selector
  admits, and whether that release is clear. The plan lists only actions that change
  something, and names each recommendation it leaves out with the reason: a conflicting
  target, no added coverage, or the recommendation's own status. When a clearing release
  exists but cannot be installed, the step is `upgrade-blocked` and names the unbound runtime,
  extension, Composer conflict or parent selector. `replace` means no release clears the copy.
  A copy that depends on what the package manager resolves (`requires_resolution`), or whose
  release evidence is incomplete, gets no step. When a newer runtime would let the controller clear,
  the recommendation names that release and its `engines`. When the chosen target is above
  the lowest candidate release, the minimum is listed as an alternative.
- **A parent move that keeps the locked child.** A `parent-upgrade` step names a parent release
  only when that release's declaration excludes the child's locked version. A release whose
  declaration still admits it leaves the child where it is, because the package manager keeps a
  locked version that satisfies every selector; the step would clear nothing alone and is
  skipped for the next release. Audit does not name the two-command route (move the parent, then
  refresh the child) as a step; a recommendation names it as a `child-refresh` action.
- **Steps on the planned graph.** Next steps are judged on the graph the recommendation's own
  plan produces, so a step names the parent release the plan installs, not the one locked
  today. A parent-upgrade step skips parent releases that a known advisory covers. When the
  parent is pinned by a single other package, Audit also looks one level higher and names the
  grandparent release whose refresh installs a clearing copy, listing the releases it expects
  in `through`, when the parent's other selectors admit that parent release or are root
  declarations the step lists for editing. When a changed release makes the package manager reuse another locked copy
  that is still affected, the copy is `becomes_locked_copy` and names that location in
  `becomes`; that copy's own entry carries the steps. A recommendation's own steps stay on its
  own graph, so a reader of one recommendation sees a self-consistent answer. A refresh of an
  intermediate that makes the package manager select another locked copy of the parent, so the
  copy's route disappears, is not a step: the copy keeps the override or other route the steps
  name, and the package manager's `why` command shows the shorter one.
- **Plan on the combined graph.** Audit judges the plan on the graph that all its picked
  recommendations produce together: the union of their controller and intermediate releases and
  the releases the plan's refreshes install (`resolves_to`, the release the package manager
  selects, else `target`), routed from every controller the recommendations
  were computed for. Each affected copy those changes reach gets the same clearing rule a single
  recommendation uses, so the plan and the recommendations agree on what clears; a copy they do
  not reach keeps its disposition. A copy the combined graph no longer selects is judged only
  against the dependencies resolved afresh by the recommendations that reach it, because
  another recommendation's resolved subtree could at most install a new copy elsewhere. A
  picked recommendation whose target rests on a projected tree routes through that tree on the
  combined graph, so the residuals beneath it get steps instead of
  `consolidated_graph_unknown`; a copy the projection drops that other declarations still
  select is judged on their selectors. A covered copy the combined graph no longer clears returns to
  `remaining` and the refresh that served only it is dropped; a refresh whose target the
  combined selectors exclude moves to the highest admitted clearing release on its line, else
  the lowest; a remaining copy the combined graph clears is covered, with a `child-refresh`
  appended when it needs one. When that retargets, removes or appends a refresh the graph
  routes through, Audit builds the graph again through what the plan now installs, at most three
  times. `plan.reconciled` lists each such change. The steps of what
  remains are searched on the combined graph, so a parent step for a package the plan moves
  starts from the plan's release and offers only higher ones. A parent or manifest step that
  leaves other selectors excluding every clearing release lists them in
  `remaining_selectors`, because it does not clear the copy alone. Where the combined graph
  cannot be built (an unknown route, two picks moving one location differently, an ambiguous
  dependency route or a spent allowance), the copies it reaches keep their own reason, get no
  step and carry `hold`; nothing is derived from missing evidence. Why: a step judged on one
  recommendation's graph can name a release the plan already passes, or a parent move that a
  second pin defeats, and a planner acting on it would do work that clears nothing.
- **Controllers moved together.** After the plan is reconciled, Audit tries sets of two or
  three declared dependencies that the evidence names: the declarations that reach a copy the
  plan leaves (a copy reached by four or more is skipped), a controller whose trial release is
  held by another's peer or selector, and a controller whose release declares another. Sets are
  ordered by production scope, worst band and number of the copies the plan leaves beneath
  them, and at most 32 are tried (`joint_limit` otherwise). Each member contributes its selected
  target, the newest eligible release of its installed line and the newest eligible release of
  the nearest later line that has one, using only releases its own search evaluated or
  projected, so the pass looks nothing up. At most nine combinations per set are tried, lowest
  total breaking distance first; a set stops at its first success. A combination is the plan's
  combined graph with every member moved: each member must be eligible on its own, with peers
  between members judged at their moved releases; its manifest declaration is edited and every
  other selector must admit it; a release 06 projected routes through its projected tree, any
  other resolves only its own new dependencies afresh. It succeeds when it covers a copy the
  plan does not, no member clears that copy alone (with the others left installed), it
  introduces no affected version and it leaves no copy the plan covers. The plan picks such a
  joint recommendation when its targets equal the picked actions, replace a lower target of a
  member's own single recommendation, or meet no picked action; any other difference is a
  conflict. A pick supersedes (`superseded_by_joint`) every picked single recommendation of a
  member that does not stay at its own selected target, whatever its actions, because the trial
  judged the member without it; its actions leave the plan. Then the plan is reconciled again on
  the final actions, and a pick none of whose copies the reconciled plan covers is dropped and
  the plan built again; each action of a picked joint recommendation carries `joint`, and a
  pick's `covered` and `added` are the copies the plan covers through it. Each graph build of a
  combination has the allowance of 200,000 visits, an evaluation at most three builds, and a
  combination its evaluation and one per member alone. Why: a copy two controllers pin
  together is cleared by neither alone, and without trying them together the only route left is
  an override.
- **Vendored copies.** A copy installed inside another package's published archive (npm and
  pnpm bundled dependencies) cannot move on its own. Audit groups such affected copies by the
  package that vendors them, the owner, and routes each group at the declared dependencies whose
  paths reach the owner (`candidates[].vendored`). A trial covers a vendored copy only when its
  projected or evidenced tree no longer reaches the owner on any path and installs no other
  release of it (`vendored_owner_removed`), or when it moves the owner to a release whose
  published archive was inspected, matches its registry release and vendors the package at an
  unaffected version (`verified_archive`; an affected archived version leaves the copy with
  `affected_release`). Such a release counts the copies as cleared when the controller's target
  is chosen. For a group the plan leaves open, each controller's own outcome is read from its
  selected target and the newest release of each line its search tried: `owner_removed`,
  `owner_updated_verified` or `owner_updated_unverified` when a release drops or moves the
  owner, `owner_kept` when every such release keeps it, `no_later_release` when the controller
  has no eligible later release (an opaque declaration has none), `shared_owner` when another
  declared dependency still reaches the owner (such groups are also tried as joint sets), and
  `unknown` when the trials could not tell. When the owner's own copy is affected and its route
  is an override to another release, the group's outcome is `owner_overridden`: its copies keep
  reason `vendored_owner_override_unverified` and an `owner-override` step naming the owner, the
  forced release and `verify: "inspect-artifacts"`; with a verified clear archive the override
  row clears them. Otherwise the group takes the outcome of its first controller in the order
  `owner_kept`, `no_later_release`, `owner_updated_unverified`, then the others: reasons
  `vendored_owner_kept` and `vendored_no_route` (route: replace the controller),
  `vendored_owner_update_unverified` with an `owner-upgrade` step naming the controller, its
  target, the owner's new release and `verify`, `vendored_owner_removed` (or `verified_archive`)
  with a `parent-upgrade` step when a controller release above the plan's target that is not the
  controller's target removes the owner (or moves it with a clear archive), or the projection's stop reason (`bundle_unverified`
  when no controller was projected). An override or refresh is never proposed for a vendored
  copy. Why: registry metadata names vendored packages but not their versions, so only a removed
  owner or an inspected archive is evidence; an owner upgrade without inspection is a step.
- **Archive inspection.** `--inspect-artifacts` requires `--remediation-facts` and stays off by
  default. It downloads the published archives of vendoring owners at the releases a trial
  considers, at most 50 archives, 16 MiB each and 128 MiB in total, compressed, checks each
  against the registry's integrity digest before reading it, reads only the packaged
  `package.json` files and executes nothing. It turns `owner_updated_unverified` and
  `owner_overridden` into a verified result. The archive evidence is saved with the candidate
  inputs, so raw replay reads it back without a request; the digest's run conditions name the
  number of archive entries in the saved candidate inputs, which includes entries not downloaded
  (archive limit, offline) and archives that failed the integrity check. Why: a gate audit should not download archives by default, and
  the digest says when inspection would settle a group.
- **Unmet peers.** A refresh or resolution names the peers a release it installs requires and
  an installed copy does not satisfy, as `unmet_peers` on the plan action. Every installed copy
  of the peer is checked, so an entry can name a copy the dependent would not use. They are
  reported for the planner and do not hold the recommendation.
- **Change size and refactors.** Each controller action and each manifest edit, parent
  upgrade, override or blocked upgrade records its `change_size`. A change that crosses a
  major, or a minor below 1.0, sets `refactor_required`, because such a release may remove or
  change APIs and the planner writes a refactor specification first. A child moved inside its
  parent's own range is part of the parent's change and is not flagged.
- **Highest compatible target.** A controller moves to the highest release on the same major
  line as the lowest release with the best coverage (the same minor for 0.x), as long as it is
  eligible, covers at least as many copies and needs no more actions, resolutions or
  conditional copies. Semver promises such a release needs no rework, and it carries later
  fixes, so it outlasts the minimum. A new major is never chosen for this reason.
- **Bounds.** One controller search visits at most 200,000 graph locations, and the
  resolution search has its own allowance. The combined plan graph has its own allowance of
  200,000 visits, and its step search 20,000 release scans per picked recommendation; a spent
  allowance holds the copies not yet judged with `consolidated_limit`, which the project
  reasons name. A trial changes at most two intermediate packages
  at once. The search on the current declarations may spend a quarter of the remaining
  allowance and each controller release an eighth, so higher controller releases are still
  tried on large graphs; a cut-short search leaves the minimum unknown. A tenth of the
  allowance is kept for the controller's newest stable release, and a controller that leaves
  copies also tries the exact versions its sibling controllers move to, because publishers
  release companions in step. A target found only that way leaves the minimum unknown.
  Evaluated releases held by `range_excludes` name the excluding selectors. A run looks up at most 2,000 packages and 1 GiB of
  metadata, and keeps at most 256 MiB of candidate evidence for replay.

- **Digest rows.** `digest.md` and `dependencies.jsonl` turn the plan into one row per declared
  direct dependency, plus a runtime row and the refresh, parent and override sets. Every count
  is in affected copies, and each affected copy is cleared by exactly one row or left in exactly
  one line of `## Left open`. Per-location refreshes of one package merge into one package
  record. A refresh whose selectors all come from releases another plan action installs, whose
  locked release those selectors exclude and which the ranges locked today do not admit, runs
  when that action does: it is no refresh-set or parent-set member, the row that moves the
  controller clears its copies, and an intermediate the controller installs gets no row. A
  copy that becomes another locked copy (`becomes_locked_copy`) is cleared by the row that
  clears that copy, counts in that row's `Clears` and not in its `Alone`, and is no longer
  left. A refresh set member shows the release the package manager selects (`resolves_to`).
  A left copy whose refresh step `clears` joins the refresh set; a parent move of a
  package that is not a declared dependency joins the parent set, or the override set when its
  dependents' ranges exclude the target. A step naming a declared dependency without its own
  action becomes that row's action, marked `step`. A package keeps each location's own target;
  a record lists `moves` when they differ. When the plan or an earlier chosen route already
  moves a step's package at that location to the same or a higher target, the copy joins that
  move, whatever the file order. A step is dropped when its copy is already covered or when its
  `current` differs from what the plan leaves there; the count is a run condition. From
  evaluator 6 the plan's steps are already judged on the combined graph, so for its companions
  this check finds nothing; it stays for companions of earlier evaluators. A step with
  `remaining_selectors` is never a clearing route: the copy takes the next route that has
  none, or is left with that step's route. A location `plan.reconciled` marks `covered` is
  cleared by the controller row its `moved_by` names, since only that recommendation's changed
  releases select it and it cannot move before that row; otherwise by its `child-refresh` row,
  else by the controller action of the first recommendation it names, and a held copy with no step is left with its `hold` as reason. When a
  refresh or parent set moves a declared dependency's own copy at least as far as the
  dependency's own action, the set's move replaces that action; when the own action goes
  further, the set no longer names it.
- **Joint rows.** The members of a picked joint recommendation keep their own rows in the
  canonical order, each with its own class, target and command; `action.with` names the other
  members and the flag `joint:#n` points from an earlier member to the member last in canonical
  order, and from that member to the first. The copies only the combination clears count in
  `clears` of that last member and in its `joint_clears`, so `open_after` holds once every
  member is applied, and in no member's `standalone_clears` or `leaves`. When a member's usage is
  `not-found`, the rows are not shown as joint: the removal claims what removal clears and the
  other members keep their rows; a copy only the combination cleared goes to a member it is
  reached from, and when none is it is left with `own_action_removed`.
- **Override commands.** With npm 12 an override member writes one key per installed version,
  `overrides[<name>@<from>]=<to>`, so it forces only the copies the record covers. Without that
  confirmed template a flat key is written only when every installed copy of the name is a
  member copy with one target and no other row moves the name. A command that would change a
  copy an earlier row moves to another version is withheld (`command_conflicts_earlier_row`)
  and counted in the run conditions.
- **Route preference for a left copy.** First available wins: a refresh that `clears`, a parent
  move inside the breaking line, an override inside it, a parent move across it, an override
  across it, then replace. A parent step naming a package that is not a declared dependency is
  not chosen, and an override is never written into a vendored copy.
- **Action classes.** Each row has one class, chosen in this order: `remove-unused` (the usage
  scan found no reference in any category; see [Usage evidence](#usage-evidence)), `replace` (no release of the
  dependency clears a copy, every left copy it alone controls has a `replace` step for it, or
  every such copy is in a vendored group whose outcome is `no_later_release` or `owner_kept`,
  and nothing it reaches is cleared; when a release or set clears some of its copies the class
  comes from what clears them and the record carries `partial_replace`),
  `major`, `bump` or `parent-led` for a row with its own action (across the breaking line, own
  copy affected, own copy clear; a move of the dependency's own copy to a release its declared
  range admits needs no manifest edit and is a refresh, not a `bump`), then `override` or
  `refresh-in-range` when a set clears its
  copies, else `none`. Rows sort by class, then the copies each row clears alone, worst band,
  production first, name and ID. With an unbound runtime, a target whose runtime requirement
  every line of the runtime schedule released at the assessment time satisfies needs no runtime
  move. A Python line counts only when the requirement admits all its releases.
  [Record fields](findings-schema.md#digest-and-dependency-records)

Public registry requests require evidence of the locked dependency's origin. Private,
direct-URL, VCS, local, and ambiguous dependencies can leave candidate evidence unavailable.
Offline evaluation uses eligible cached inputs. Raw replay uses only the evidence captured
at the saved assessment time. OSV contributes affected-version evidence where captured.
NVD, CISA KEV, and FIRST EPSS availability describes advisory enrichment and prioritization.
Those sources do not supply package selectors or published dependency releases.

## Usage evidence

### What audit does

`run` scans the files of each npm and pnpm project with affected copies for references to the
declared direct dependencies those copies are reached from, and captures the result in
`raw/projects/<n>/usage.json`. The scan root is the project directory, which for a workspace
is the workspace root, so a dependency one member declares is matched in every member's files
and each count and status is for the whole project; the repository-root CI files are read too.
A dependency declared in a manifest below the project root lists its sample locations (the
`Used at` locations of its row) under that manifest's directory first, then the rest; a
root-manifest declaration that a nested manifest also declares lists the locations outside every
nested declaring directory first. Each group keeps path order, and counts and status do not
change. The walk has its own skip rule, not the discovery
list: it never enters `node_modules`, `.git`, `.hg`, `.svn`, `.zazzles`, `--out`, `.venv`,
`venv`, `site-packages`, the agent tool folders `.agents`, `.claude`, `.codex` and `.cursor` at the
repository root, `__pycache__`, `.next`, `.nuxt`, `.svelte-kit`, `.turbo`, `.cache`,
`.parcel-cache`, `coverage`, `.nyc_output`, `.pnpm-store` or `.yarn`, and it walks directories
with ambiguous names such as `build`, `out`, `dist`, `vendor`, `bin`, `target` and `tmp`, where
hand-written source also lives. It reads regular files only and follows no symlink: a link whose
target is inside the scan root is skipped because the target is read on its own path, and any
other link (out of the scan root, into a skipped directory, dangling) makes the scan incomplete
with the limit `symlink`.

Each file goes to one surface (`ci`, `scripts`, `config`, `code`, `markup`, or `other` for any
other text file). Shell files anywhere (`.sh`, `.bash`, `.zsh`, extensionless files with a shell
`#!` line, everything under `.husky/`) are `scripts`, every line a command line, and a leading
`#!` line in any file is a command line. `package.json` is one `config` file whose `scripts` are
matched as `scripts` lines and whose dependency sections are never matched. In `.vue`, `.svelte`
and `.astro` files only the `<script>` blocks and Astro frontmatter are read as code; the rest
is read as markup. Seven categories are checked: `import` (a module specifier), `loader` (a
name passed to a loading call or listed under a key such as `plugins` or `preset`, including
each piece of a webpack loader string such as `style!css`, with or without `-loader`), `bin` (a
command word naming one of the package's commands, or `npx`, `pnpm exec` and `yarn` forms),
`argument` (the name as a whole word on a command line), `path` (`node_modules/<name>/`,
adjacent `"node_modules", "<name>"` literals, `~<name>/`), `config-key` (the name as a
configuration key) and `mention` (the name as a word anywhere else, a code string literal, or
one of the package's commands as a command word in a `config`, `other` or `markup` file).
Matching is lexical, exact on the name and blind to comments in the first six categories; an
unterminated `/*`, or one right after a word or a `>` (JSX text), is not a comment. A text file
with a NUL byte is decoded as UTF-16 when it has a byte-order mark, and otherwise leaves a
category unscanned.

The agent tool folders hold installed skills and rules, not application code, so a reference
there is not application usage: a dependency named only there is `not-found` when nothing else
refers to it. That makes it a `remove-unused` candidate, which the usage scan only suggests;
confirm it with your own search before removing it. The same names below the repository root
are ordinary directories and are scanned.

A match in the first six makes the dependency `referenced`. A dependency is `not-found` only
when the scan was complete, all seven categories were evaluated, nothing matched and no guard
applied; a stored `not-found` that fails this on replay is read as `inconclusive`. Otherwise it
is `inconclusive` with its guards: a mention only, unknown bin names, a dynamic load anywhere, a
peer of another package, a name a declared host loads by convention, a `@types/` package, an
install script, a workspace sibling, a git, URL or path declaration, an unscanned category, or
an incomplete scan. A dynamic load is a `require`, `import()` or loading call (a callee whose
name contains `load` or `plugin`) with an argument that is not a string literal, or such a
function used as a value instead of called (`list.forEach(grunt.loadNpmTasks)`,
`names.map(require)`). In a minified file (`.min.` in its name, or a line longer than 5,000
bytes) the name-based parts do not apply: a call or value whose name contains `load` or
`plugin` is ignored there, while `require`, `require.resolve`, `import()`,
`createRequire(...)(x)` and `require` passed as a value still count, because minified code has mangled or library-internal names (`this.$element.load(url)` in a browser
bundle) that carry no signal, while a real module loader call keeps its meaning. A non-literal argument does not count when it is anchored to a file
location and names a directory: it starts with `__dirname`, `__filename`, `import.meta.url` or
`import.meta.dirname`, with a `path.join`, `path.resolve`, `join`, `resolve`, `new URL` or
`fileURLToPath` call whose first argument starts with one of those, or with a string or
template literal beginning `./`, `../` or `/`; and the literal text after that start, before the
first expression, holds a named directory (`__dirname + "/../config/env/" + name`,
`path.join(__dirname, "config", name)`), while no literal text, adjacent pieces joined, contains
`node_modules`.
[Usage fields](findings-schema.md#usage-evidence)

### What we recommend

Treat `remove-unused` as a recommendation. Confirm it with your own usage search, uninstall,
then run the project's install, build and tests before merging. Read an `inconclusive` row's
guards and mentions: they say where to look. Use `--usage-scan=off` when the files must not be
read.

### Why

A false `not-found` breaks a build when the removal is applied unattended, while a false
`inconclusive` costs one look. The scan therefore errs toward `inconclusive`, and a removal is
still verified twice outside the audit, by a usage pass and by the build and tests.

## Dependency maintenance

### What audit does

Vulnerability auditing checks resolved direct and transitive versions in the selected lockfile
scope. With `--package-freshness`, Audit uses the direct declarations recorded in the npm or pnpm
lockfile to select maintenance rows. The exact locked version is the baseline for release age,
publisher deprecation and stable updates. An explicit `--package-freshness-include NAME` adds
a locked transitive package when present in scope. Audit flags a locked version at least
365 days old even when no newer stable version is available. It separately flags a package with
no known npm release in 365 days, counting prereleases as activity. This measures publishing
cadence. Maintainers may still support a package between releases. An update is overdue when a newer stable,
non-deprecated release has been available for at least 365 days. Audit evaluates declared
ranges for direct dependencies. The table shows the locked publication date and lists the
latest package publication under maintenance evidence.
It checks runtime declarations against the pinned release schedule saved with the bundle:
Node.js minima, version files, `Dockerfile` stages and workflow setup steps of npm and pnpm
projects, and the same files of Python and PHP projects (`requires-python`, `require.php`,
`config.platform.php`, `.python-version`, `.php-version`, `setup-python`, `setup-php`). It
records missing minima, unknown evidence, lines whose support ends within twelve months
(`ending`) and EOL release lines. Python and PHP projects get runtime rows only; package rows
stay npm and pnpm, so they send no request.

### What we recommend

Review deprecation and EOL findings first. For an overdue update, check the range and the
package's other compatibility requirements before selecting a target. For a transitive advisory,
follow the dependency path to the direct package you can upgrade and verify the new resolution.

### Why

A release date captures age, and deprecation and EOL have separately sourced meanings. A
version can remain useful for years. Keeping the date, status and version evidence visible
lets you make a maintenance decision without treating it as a CVE or changing `--fail-on`.
See the [findings schema](findings-schema.md#runtime-and-package-maintenance).

### Shared maintenance terminology

Use the same report labels for equivalent evidence across npm, pnpm, PyPI, and Composer.
Package dates and version comparisons use the source registry's metadata and ecosystem rules.

| Report label | Meaning |
| --- | --- |
| **Locked version**, **Locked publish date**, **Release age** | The exact resolved version, its observed publication date, and its age at the report date. |
| **Last published** | The most recent observed release, including prereleases. |
| **Available update**, **Update overdue** | A newer stable release and whether it has been available long enough to exceed the update threshold. Show compatibility evidence when available. |
| **No recent release** | No publication was observed in the stated period. This measures publication cadence. |
| **Publisher status** | Show the source's exact status and what it applies to. Examples include an npm version marked deprecated, an archived PyPI project, and a Composer package marked abandoned. |
| **Replacement** | A package explicitly named by the publisher as a replacement. Leave the replacement unknown when the source gives none. |
| **Known advisories** | The advisory findings for the audited version and scope. Zero applies when vulnerability coverage completed. Incomplete coverage has its own status. |

A yanked PyPI file is evidence about the affected release. The package's support status needs
separate evidence. An old locked version can coexist with recent upstream releases.
Package freshness currently covers npm and pnpm. Composer package abandonment uses these labels
today ([abandoned packages](#abandoned-packages)); PyPI maintenance will use them where it has
equivalent evidence.

## Advisory enrichment

### Four public advisory sources

#### What audit does

OSV resolves public advisory IDs and supplies aliases. NVD, KEV, and EPSS use the CVEs. Only
the identifiers leave audit, and KEV is matched locally. Internal registry IDs stay in the
tool evidence. See [Advisory sources](advisory-sources.md) and the
[findings schema](findings-schema.md#enrichment-and-ordering).

#### What we recommend

Leave enrichment enabled for normal runs.

#### Why

The tools often provide a GitHub advisory without a CVE. OSV can connect it to the other sources
without sending target files, package names, or versions. A project in which the detection
tool found no advisory sends no identifier, so the run conditions state each source as `none to
look up: no advisories found`, which does not limit trust; `no captured advisory lookups` remains
for a project that was not audited or whose lookups were not recorded.

### Source provenance

#### What audit does

Keeps advisory-source evidence beside the audit tool's fields. Each source's severity, vector,
and references appear with their provenance. The ordering score comes from one source.

#### What we recommend

When labels disagree, use the ordering source to understand the row's position and open the
source details to compare their evidence.

#### Why

Different sources may score the same issue differently. Keeping each answer visible preserves
the evidence behind each point of view.

### CVSS ordering and the CI gate

#### What audit does

Uses NVD CVSS 3.1, then NVD 4.0, then an available OSV or tool score, then the tool's severity
label. Each scope table lists critical and high findings first. Within a band, higher scores
come first. KEV membership, higher EPSS, and package name break ties. A library takes its highest
advisory and receives a `rank`. With a score, `--fail-on` compares the CVSS band, mapping medium
to the flag's `moderate` value. Without a score or with `--offline`, it uses the tool label.
Unknown severity meets every threshold.

#### What we recommend

Work critical then high findings in report order. Use the saved `rank` when scheduling fixes
with Remediation Skills.

#### Why

The report and CI use the same severity evidence. The ordering makes ties predictable without
combining different kinds of scores.

### Known exploitation and EPSS

#### What audit does

Shows CISA's KEV date added, due date, known ransomware use, and required action for listed CVEs.
EPSS provides the estimated 30-day exploitation probability, percentile, and score date.

#### What we recommend

Among equal scores, address KEV-listed vulnerabilities first. Meet CISA's due date where your
policy follows it.

#### Why

Observed exploitation helps prioritize issues with similar severity. EPSS adds a separate
probability estimate.

### Missing advisory evidence

#### What audit does

Records fetched, inapplicable, skipped, missing, or failed answers by source. Failures appear
in limits and the summary. The bulk KEV lookup can establish that a CVE is unlisted.

#### What we recommend

Treat failed or missing answers as unknown. Use `audit enrich` after recovering service access.

#### Why

An unsuccessful lookup leaves the tool's vulnerability evidence in place and cannot establish
whether a detail would have been present at the source.

### Mechanisms, functions, and NVD links

#### What audit does

Shows the source description, the names explicitly tied to an affected package and release
where available, and one NVD page link per known CVE. Each mechanism and symbol includes where
the source named it.

#### What we recommend

Read those descriptions and named functions before inspecting dependency use. Open the CVE's NVD
record to check its details and references.

#### Why

The description explains the vulnerability in the source's terms. Named APIs give you specific
calls to inspect in the application.

### Exact fixed releases

#### What audit does

Fills an unresolved fix from a matching OSV range with an explicit fixed release. A matching NVD
record can supply a single exact fixed release for the affected line if OSV has none. Audit then
recomputes the library target from the highest minimum and saves its provenance.

#### What we recommend

Check `fix.source` and the advisory's version evidence before planning an upgrade.

#### Why

A patch or affected-version bound can help explain an issue, while an exact applicable release
is required for an actionable upgrade target.

### Offline and cached results

#### What audit does

Reuses responses from the [shared cache](README.md#shared-cache) outside the output directory:
24 hours for OSV, EPSS, KEV and registry documents and 168 hours for NVD, or an explicit
`--max-age` for every source. `--offline` makes no advisory request; lookups the cache answers
get the status `cached`, the rest `skipped`, and `advisory_details` is `cached` or `partial`.
`--offline --no-cache` reads nothing. `audit report` redraws findings, and `audit ingest --raw`
replays tool evidence without a network or the cache. A fresh package-manager audit has its
usual registry behavior.

#### What we recommend

Use `--offline` when advisory network access is unavailable. Run `audit enrich` when saved
answers are older than a day or use `--max-age 0` to fetch immediately. Delete the cache
directory at any time to reclaim space.

#### Why

Every audit writes to a fresh output directory, so only a cache outside it helps repeat runs.
The run folder keeps the evidence it used, so it never needs the cache to be replayed.

### NVD access and retries

#### What audit does

Paces NVD to five requests per 30 seconds without a key and 50 with one. The advisory client
retries only transient failures and respects the service's retry delay.

#### What we recommend

Follow the [NVD API key setup](README.md#setup-nvd-api-key) to use the higher quota for routine runs.

#### Why

Keyless runs take longer when many advisories need NVD lookups. Pacing protects both quotas.

## Python

### Pinned requirements

#### What audit does

Audit accepts exact `==` pins with optional extras, environment markers, and hashes. It checks
local `-r` and `-c` includes before passing a flattened snapshot of exact pins and markers to
pip-audit. It retains the original files, including hashes, in raw evidence. Wildcards, ranges, direct
URLs, editable installs, and unsafe includes leave coverage incomplete. Constraints alone add no packages.

#### What we recommend

Commit a fully pinned file from `pip-compile`, `uv pip compile`, or `pip freeze`.

#### Why

A snapshot of known versions keeps the tool from resolving dependencies or executing build code.

### Listed packages

#### What audit does

pip-audit checks the packages listed in the requirements snapshot for the active Python marker
environment. A fully compiled file can include transitive pins. Flattened inputs leave directness
unknown.

#### What we recommend

Lock transitive dependencies too. Start upgrade planning from declared dependency groups in
`pyproject.toml` or the maintained requirements input.

#### Why

A top-level-only file leaves transitive packages outside coverage. Fixing one can require updating a
declared parent or refreshing the lock within existing constraints.

### Requirements scope

#### What audit does

File names and directory segments with the words `dev`, `test`, `tests`, `lint`, `docs`, or `ci`
identify development inputs. A package version also found through a production file stays production.
The project records its scope rule.

#### What we recommend

Use these names for development dependencies, and include the base file with `-r`.

#### Why

Python projects use different layouts. A recorded scope rule makes the assignment inspectable.

### Lockfile precedence

#### What audit does

Audit uses OSV-Scanner on each `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, or
`pylock.toml`. It lists requirements files alongside a lockfile as skipped.

#### What we recommend

Commit the lockfile your project tool produces.

#### Why

A lockfile records exact transitive package versions. Auditing exports alongside the lockfile can
repeat the same findings.

### Lockfile scope

#### What audit does

Audit labels packages that appear only in `Pipfile.lock`'s `develop` group as development.
TOML lockfiles report all packages as production and include a scope limit.

#### What we recommend

For TOML lockfiles, check project dependency groups when triaging development tools.

#### Why

OSV-Scanner's advisory groups describe aliases. The audit JSON does not identify development
dependency groups.

### Projects without an auditable input

#### What audit does

Audit reports `no_lockfile` and prints the command for the detected project tool when it finds only
Python project metadata.

#### What we recommend

Run `uv lock`, `poetry lock`, `pipenv lock`, or `pdm lock` in a trusted checkout. Review and commit
the result.

#### Why

Lockfile creation can resolve packages and execute build code. Audit leaves that operation with
the maintainer.

### Advisory lookups

#### What audit does

pip-audit queries the PyPI advisory service for listed names and versions. OSV-Scanner queries OSV
from one lockfile at a time with resolution off. Local `osv-scanner.toml` can suppress findings.
Audit includes the config path in the report limits.

#### What we recommend

Review the package names and project scanner config before running against an unfamiliar project.
Review raw evidence before sharing it.

#### Why

The services use package identities to return matching advisories. Raw evidence retains the
original input and response bytes.

### Python severity

#### What audit does

Audit records the severity the tool supplies and uses `unknown` when no severity is available.

#### What we recommend

Use advisory enrichment for the additional evidence from OSV and NVD.

#### Why

An advisory ID or available fix alone provides no severity score.

### Python upgrade targets

#### What audit does

Audit orders Python versions by PEP 440, finds the applicable fixed version for each advisory,
and checks the combined candidate against known affected intervals. The candidate can leave
unresolved advisories.

#### What we recommend

Read `fix.unresolved` before adopting a candidate and rerun the audit after updating the lockfile.

#### Why

An advisory can reappear in a later release line. An upgrade supported for one advisory can leave
another affected.

See the [findings schema](findings-schema.md#python-inputs) for the Python evidence fields.

## PHP

See [PHP setup](install-tools.md#php-and-composer), the [Composer workflow](how-it-works.md#php-audits),
and the [findings schema](findings-schema.md#composer-inputs).

### Locked audits

#### What audit does

Audits the resolved versions in `composer.lock`, using a private snapshot of the lockfile and
`composer.json`. It disables Composer scripts and plugins. Missing lockfiles, unverified
repository or policy settings, unversioned branches, and failed or conflicting passes leave
coverage incomplete.

#### What we recommend

Commit `composer.lock` and review project coverage before interpreting the findings.

#### Why

The lockfile records the versions Composer resolved. Plugin behavior, runtime support, CMS
components outside Composer and source-level reachability are outside this audit.

### Production and development scope

#### What audit does

Labels `packages` as production and `packages-dev` as development. It cross-checks the
all-packages and production results when both passes are requested.

#### What we recommend

Declare development tools under `require-dev` so the resolved lockfile identifies them as
development-only.

#### Why

Scope reflects the dependencies selected for a production install and helps prioritize findings.

### Vulnerability scope and upgrades

#### What audit does

Reports advisories for direct and transitive packages in the Composer lockfile, by project
directory and requested scope.

#### What we recommend

Review constraints under `require` and `require-dev` in `composer.json`. For a transitive
advisory, review the direct dependency that brings in the affected package and verify the
resulting version in `composer.lock`.

#### Why

Direct dependency declarations control which versions Composer can resolve for the project.

### Abandoned packages

#### What audit does

Shows **Abandoned** as publisher status, with the replacement when Composer names one.
Abandonment-only records appear separately from advisory counts and the CI gate.

#### What we recommend

Plan a replacement. Consider the publisher's suggested package when one is available.

#### Why

An abandoned package may no longer receive security fixes. See the
[shared maintenance terminology](#shared-maintenance-terminology).

### Composer severity

#### What audit does

Keeps the severity supplied by Composer or uses `unknown` when it is absent.

#### What we recommend

Enable [advisory enrichment](#advisory-enrichment) so OSV and NVD can supply scoring evidence.

#### Why

Scoring coverage varies across advisories and sources.

### Composer fix targets

#### What audit does

Records each Composer advisory as unresolved. A precise OSV fixed event for the matching
Packagist package and affected release can supply a target.

#### What we recommend

Enable advisory enrichment and review which advisory and release line support the target.

#### Why

Composer's affected range describes vulnerable versions. A fix requires separate evidence of a
safe release.
