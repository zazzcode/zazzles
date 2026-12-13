# How audit works

[Dependency Audit documentation](README.md) · [Architecture](../../.zazz/architecture/sca-design.md)

## Capability

Audit checks exact dependency versions from supported lockfiles or pinned requirements. It labels
scope, reports coverage and records possible fix targets. Optional npm and pnpm maintenance uses
direct declarations and resolved versions to report publication dates and upgrade evidence. [Audit limits](rules.md#limits)

## Pipeline

The command discovers projects, checks their package managers, captures the requested audit
passes and lockfiles, normalizes the advisory evidence, and renders a report and CI summary.
Once a run has been saved, normalization and rendering can be repeated independently.
[Run folder rules](rules.md#run-folders)

## Repository discovery

A single application, a workspace and a monorepo use the same inventory. A workspace shares
one lockfile, and its members appear in paths and in the project section. A monorepo can
contain both audited and unsupported projects. [Repository layout](rules.md#repository-layout)

Audit follows the lockfile graph separately from each workspace importer's root edges.
This gives each copy a scope for each member and gives each member a closure of linked
workspaces. The digest counts affected copies by severity and scope for each member. When
`audit run --member` selects a member, it places the whole plan first, then reports the
selected copies and any actions needed to clear them. Saved queries and report rendering
use the selection recorded in `raw/run.json`.

## Tools and advisory data

Audit supports npm, pnpm, Python, and Composer-based PHP projects. Yarn and Bun are planned.

| Ecosystem | Detection tool | Advisory sources and OSV role |
|---|---|---|
| npm | npm audit | GitHub advisories through the npm registry |
| pnpm | pnpm audit | GitHub advisories through the npm registry |
| Python requirements | pip-audit | PyPA advisory data through the PyPI JSON API |
| Python lockfiles | OSV-Scanner | OSV detection and fix minimums |
| PHP | Composer audit | Packagist advisories from GitHub and FriendsOfPHP |
| Yarn and Bun | OSV-Scanner | OSV detection |

Advisory enrichment uses OSV and NVD for descriptions, scoring and fix evidence where available.
KEV adds known-exploited status and EPSS adds exploitation probability. The report shows affected
functions when an applicable source supplies them and links known CVEs to NVD.
[Advisory sources](advisory-sources.md)

## Python audits

Audit discovers Python project directories and selects the tool from the files present.

- **Lockfiles.** Audit passes each supported lockfile to OSV-Scanner with resolution disabled.
  Supported inputs are `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, and `pylock.toml`.
  Lockfiles cover resolved transitive dependencies. Audit labels packages found only in the
  Pipfile `develop` group as development. For TOML lockfiles, it reports all packages as
  production and records that it could not distinguish development packages.
- **Pinned requirements.** In a directory without a supported lockfile, Audit validates exact pins
  and local includes, then passes a snapshot to pip-audit with `--no-deps` and `--disable-pip`.
  Coverage extends to listed packages active in the recorded Python marker environment. Audit
  labels scope using file names and includes. Requirements alongside a supported lockfile
  are listed as skipped.

Both tools read validated inputs with dependency resolution disabled. An unpinned or unsafe
input leaves coverage incomplete. A project with only Python metadata appears as
`no_lockfile`. Audit keeps findings from completed inputs when another input fails.
[Python setup](install-tools.md#python) · [Python rules](rules.md#python)

## PHP audits

Audit discovers each directory with `composer.json` or `composer.lock` and skips `vendor/`
and `.git/`. A manifest without a lockfile has `no_lockfile` coverage. A locked audit
requires both files and validates them before passing exact copies to Composer. The snapshot
contains just those two files. Composer runs with isolated home, cache and temporary
directories, with plugins and scripts disabled. It audits locked packages without installing
them or resolving versions.

The lockfile supplies the exact versions and labels `packages` production and `packages-dev`
development. Audit compares an all-packages pass and a `--no-dev` pass for all or development
scope. A production-only run uses `--no-dev`. If a pass is missing, a source is unreachable,
or evidence disagrees with the lockfile or the other pass, coverage is incomplete and the
report retains supported findings. Composer skips unversioned branches in advisory
checks, which also leaves coverage incomplete. Repository and audit policy overrides
are outside verified public Packagist coverage.

The report lists Composer's abandoned packages separately, with the named replacement when
available. Advisory enrichment queries the OSV API using public advisory IDs. A matching
Packagist range with an explicit fixed event can supply a fix for the affected release.
[PHP setup](install-tools.md#php-and-composer) · [PHP rules](rules.md#php)

## What leaves the machine

During a live audit, npm and pnpm can send dependency information to their configured registry.
pip-audit queries PyPI and OSV-Scanner queries OSV using package names and versions. Advisory enrichment sends validated identifiers to public advisory sources.
Composer sends package names to public Packagist’s advisory endpoint and matches returned ranges
against locked versions locally. When
package freshness is enabled, Audit looks up eligible public package names at the npm registry.
A manually approved Node lockfile operation can also resolve dependencies using the configured
registries. Saved evidence can contain private registry names, paths or other sensitive data. Review it before sharing. [Tool boundaries](rules.md#what-audit-never-does)

## Files in a run

`findings.json` holds project status, normalized advisories, scope, fixes, repository totals and
the run's effective options and tool provenance. `remediation.json`, when copies were assessed,
holds the installed copies, each with a version-free `id`, and the remediation candidates.
`report.html` is a standalone report that opens on the decision and works with scripts off, and
`summary.md` is its first screen in Markdown for CI and pull-request comments, under 60,000
bytes. Both render the same records as `digest.md`; the per-copy lines of the report come
from the copy placement rebuilt in memory, and give way to the records' own lists and
`audit query dep <id>` if the two disagree. `evidence.json` states each count by unit and scope
with the projects it covers, every source's state, open disagreements between sources, lock
consistency and the member locks Audit did not audit; it is built from the run folder alone,
and the report and summary show its values ([run evidence](rules.md#run-evidence)). The `raw/`
directory holds tool stdout, captured input bytes, the gzip-compressed candidate inputs and the
replay manifest, which records the path and digest of every file, `findings.json` and
`remediation.json` included. Each file is kept once, and each JSON file has a published
[schema](findings-schema.md#schemas-and-encoding). [Run folder rules](rules.md#run-folders)

Advisory and registry responses are not kept in the run folder. They go to a shared cache
outside it, so audits in fresh output directories reuse each other's responses within each
source's age limit. Freshness and candidate capture share one registry client, so a run
requests each registry document at most once. OSV lookups and registry fetches run up to 4 at a
time; NVD keeps its own pacing. A run folder never needs the cache: `ingest --raw` and `report`
work from the folder alone. [Shared cache](README.md#shared-cache)

## Rule layers

Upgrade targets come from rules in three layers. Audit implements the first two in Go:
package-manager behavior, such as root-only npm and pnpm overrides or Composer conflicts, and
framework, plugin and runtime conventions, such as Symfony Flex's `extra.symfony.require`, applied
only when the lockfile or manifest shows the tool. The third layer, how to carry out and verify a
named change, lives in the Remediation Framework skill. Audit names every version, so a planner
never researches one. [From audit to fixed dependencies](../dependency-remediation-flow.md#the-three-rule-layers)

## How a route is chosen

For each affected copy Audit names the first route that works, in this order: a refresh of the
package inside the ranges its dependents already declare, a move of a parent inside its current
major line, an override inside that line, a parent move across a major line, an override across
it, and last a replacement when no release clears the copy. A move of a dependency you declare to a
release its declared range already admits is a refresh (`npm update`), not a bump that rewrites
the range. When the first plan Audit finds is a breaking
upgrade but an in-range refresh could clear the same copies, Audit checks that refresh too: it
reads the registry documents and advisories of the dependencies the refreshed package brings
that the lockfile does not hold, works out what the package manager would install for them, and
accepts the refresh only if none of it is affected. A refresh that passes is the recommendation,
shown as a `child-refresh` in the refresh set with the release the package manager is expected
to select, and the breaking upgrade stays listed as the full-coverage alternative. A live run
saves the documents it read, so a replay gives the same answer; a saved run without them keeps
the breaking upgrade and records the refresh as held for want of that check. [Route preference](rules.md#how-targets-are-chosen-on-real-graphs)

## Overrides and kept versions

A plain override in the root manifest (`name: range` in npm or pnpm) replaces the ranges the
dependents of that package declare, so Audit treats it as the one selector for the package: a
release the override admits is a refresh away, and the release `resolves_to` forecasts is the
highest one the override admits. A package manager also keeps a locked version that still
satisfies every selector, so moving a parent to a release whose range still admits the locked
child clears nothing on its own; Audit does not name such a move as a step, and a plan that
needs the child to move lists the refresh of the child. A pnpm key that names a parent
(`parent>child`) or a version range (`name@range`) is not modelled: Audit holds the package it
pins as an unverified override, names no route for its copies and assesses the rest of the
project. Any other shape, or a file it cannot read, holds the whole project. [Overrides](rules.md#how-targets-are-chosen-on-real-graphs)

## Which row gets the credit

Counts are credited to the row whose change makes the move possible. A child that is admissible
only after a parent moves is counted on the parent's row, not in the refresh set at the top of
the table, because the refresh could not run before the parent's change. A copy that turns into
another copy already in the lockfile once its parent moves is counted on the row that clears
that other copy. A refresh the current ranges already admit stays in the refresh set. Each
row's `Clears` and `Open` hold in the order the table prints. [Digest rows](rules.md#how-targets-are-chosen-on-real-graphs)

## The runtime line

The run conditions name the runtime the plan assumes. Audit reads the Node.js baseline from an
exact `.nvmrc` or `.node-version`, else from the lowest version `engines.node` admits, and for
a nested project from the nearest parent directory that declares one. It reads no CI
configuration for this. When the project declares container images for the same runtime, they
are shown beside the baseline, for example a declared floor of 20 next to an image on 22, so a
reader sees both. The baseline is only compared with the support schedule; the images do not
change it. [Runtime floor and baseline](rules.md#how-targets-are-chosen-on-real-graphs)

## Advisory sources on a clean result

Detection comes from the package manager's audit. The advisory sources enrich the advisories it
found, and only their identifiers are sent. A project with no advisory sends nothing, so each
source reads `none to look up: no advisories found`, which does not limit trust. A source that
failed or was skipped is reported as such. [Advisory sources](rules.md#four-public-advisory-sources)

## How usage is attributed

Audit scans a project's files once, from the project root, and reports for each declared
dependency whether the files reference it. A dependency one workspace member declares is matched
in every member's files, so the counts and the status are for the whole project. Which sample
locations a row shows follows its declaration: a dependency declared in a manifest below the
root lists the locations under that manifest's directory first, and a root declaration that a
nested manifest also declares lists the locations outside the nested directories first, so two
declarations of one package no longer show the same samples. The scan skips install directories, version control, caches, and the agent tool folders at the
repository root (`.agents`, `.claude`, `.codex`, `.cursor`) and Audit's own `.zazzles` folder, which hold
installed skills and rules rather than application code. The scan is lexical. It says
whether something refers to the package, not whether that code runs. [Usage evidence](rules.md#usage-evidence)

## Database and container declarations

The audit reads Dockerfile stages, Compose services, and supported CI and package-script image
declarations as text. It records each reference with its environment and source location.
MongoDB driver reporting reads locked packages across Node.js, Python and PHP, including
Symfony's Doctrine MongoDB integrations. The server version comes from a database declaration.
The locked driver version and any version the audit proposes are evaluated separately against
vendor compatibility evidence.

Use `--php-runtime-evidence` with a JSON file containing the project directory relative to the
audit target, an environment, and an exact `php` or `ext_mongodb` version observed for that
environment. A Composer platform override is a declared input to dependency resolution.
The audit retains that declaration separately from native extension evidence.
[Database and image declaration fields](findings-schema.md#database-and-image-declarations)

## Runtime lifecycle

Every run also reads each recognized project's Node, Python and PHP declarations, without
executing anything: `engines.node`, `.nvmrc`, `.node-version`, `requires-python`, Python
lockfile metadata, `.python-version`, `require.php`, `config.platform.php`, `.php-version`,
GitHub Actions setup steps and the `node`, `python` and `php` images the platform inventory
finds. `findings.runtimes` states the support status of every line in use, one row per
project, environment and deployable, on the schedule snapshot saved in the bundle. A floating
alias or an unresolved variable stays `unknown`. Lifecycle evidence changes no count, exit code
or `--fail-on`.

Each row suggests a target and fallback from the saved schedule and its governing line.
With recommendations, the companion adds the project's target and reason after checking locked
Node.js or PHP constraints or running the bounded Python projection. The target starts at the
newest maintained Node.js LTS, Python stable line or PHP supported branch. Audit records why it
steps down and the impact on a fallback with at least twelve months of security support. A
The report, summary and runtime query surface blockers or uncertainty from a
recorded Python fallback projection separately from the evaluated target's blockers.

Use `--runtime-evidence` with a `zazzles.audit.runtime-observation/v1` record to add a release
measured in an environment, such as `{"schema": "zazzles.audit.runtime-observation/v1",
"project": "services/api", "environment": "production", "runtime": "python", "version":
"3.11.9"}`. It gets an `observed:production` row of its own and never governs a declared row.
A `--php-runtime-evidence` record's `php` version yields the same row; the flag is an alias that
also accepts the `ext_mongodb` fields above. A measured-release record is bound to the run by
its `record_sha256`. The flag accepts release lines with up to four digits per component.
[Runtime lifecycle rules](rules.md#runtime-lifecycle) and
[fields](findings-schema.md#runtime-lifecycle)

### Sources, environments and statuses

A declaration's `source` names where it was read, for example `engines`, `nvmrc`,
`requires_python`, `python_version_file`, `composer_require`, `composer_platform`,
`lock_platform_override`, `setup_node`, `container_stage` or `runtime_evidence`. Its
`environment` is `project`, `lock`, `platform`, `local`, `ci`, `build`, `runtime`,
`audit_tool` or `observed:<name>`, and the `context` separates deployables: `<workflow>#<job>` in CI, the
Dockerfile or `<compose file>#<service>` for images. A summary row
holds the most severe status of the lines it admits: `eol`, then `ending` (support ends within a
year of the assessment), `unknown`, `supported`. A row whose pins disagree is marked `conflict`;
every declaration stays listed. The companion's runtime baseline of every runtime names the
kind of its bound value in `current_basis`: an exact pin or release is `exact`, a bound major or
minor line is `line`, a declared lower bound is a `floor` (never the running release), and
nothing bound is `unbound`. Node.js binds an `.nvmrc` or `.node-version` pin, then an
`engines.node` floor; PHP a `config.platform.php` or lock `platform-overrides.php` pin, then a
`require.php` floor. A disabled Composer platform check remains visible without a PHP manifest
requirement or pin. Python binds an exact or line `.python-version`, then an exact or line lock record,
then its `Requires-Python` floor as written, so only Python yields `line`.
[Statuses and sources](rules.md#runtime-lifecycle) and
[baseline fields](findings-schema.md#candidate-evidence)

### Where it is shown

The report's run conditions end with a runtime lifecycle block of at most four lines after the
run evidence block, and `summary.md` holds the same block after its evidence block:

- the worst status of each runtime, with the count of rows in each status;
- the assessment: `fresh`, or `replayed` by `ingest_raw` or `enrich` when `raw/run.json`
  records `lifecycle_replayed_by`, with `assessed_at`, the schedule identity and its age; when a
  companion exists, its `candidate_assessed_at` and schedule are shown beside them;
- the evidence not available, from five statements: "recommendations not requested",
  "recommendation provider failed", "recommendation provider skipped", "package freshness not
  requested" and "lifecycle not recorded (older bundle)";
- a pointer to the `Runtime lifecycle` section and `audit query runtime`.

Below the block, `summary.md` lists the rows needing attention (`eol`, `ending` or `unknown`) in
summary order, at most 10: affected root, runtime, environment and context, status with its
reasons and `conflict` when the row's declarations disagree, end dates with their precision, the
suggested target, reason and fallback, the first declaration source by file, line and field (its text stays in the
report section and the query), the evaluation runtime with the first blocker or "no blockers"
when a runtime baseline exists, else "not evaluated", and the missing evidence (the row's
limits); a last line counts the rest and points to `audit query runtime`. When `summary.md` would exceed 60,000 bytes, the block and the
rows collapse to one line after the run evidence block does. The `Runtime lifecycle` section of the report lists one row per project,
runtime, environment and context: affected root, environment, declaration source, status, end
date with its precision, suggested target and fallback, evaluation runtime, blockers and missing evidence. A row
lists its first declaration and folds the rest; 30 rows are shown and the rest fold below them.
Runtime maintenance, package deprecation, abandoned packages and advisories keep separate
labels. The digest's run conditions state every project's runtime baseline, in the companion's
terms, including the current release, the evaluation runtime when it moved, the target and
the fallback. For a project without a runtime baseline, the digest reports the worst lifecycle
status plus the schedule-based suggestion, reason and fallback when present.

The schedule identity is the snapshot `id` and the SHA-256 of its canonical bytes; its age is
counted from the snapshot's retrieval date. An assessment more than 90 days after it has the
limit `schedule_stale:<runtime>`, and the block says the schedule is stale.

`audit query runtime` prints the same rows as JSON lines in summary order. Filter with
`--project`, `--runtime node|python|php` and `--environment`; add `--declarations` to expand
each row's declarations. [Query a saved audit](query.md#runtime)

### Saved capture

`raw/run.json` holds the lifecycle capture inline: `runtime_schedules` with the schedule snapshot
and the SHA-256 of its canonical bytes, and `runtime_lifecycle` with the declarations read.
`ingest --raw`, `enrich`, `audit query validate` and `audit query runtime` derive
`findings.runtimes` from those objects. They check saved lifecycle rows when the bundle carries
them as evidence, and reject a mismatch. Plain ingest preserves the historical target derivation
of an older bundle. Enrichment publishes adaptive rows on the original lifecycle assessment
time and snapshot. The new candidate assessment records its own time separately. A later plain
ingest reproduces the enriched rows even when advisory enrichment produced no saved evidence.
`audit report` checks the two objects against the bundle's projects and schedule and renders
`findings.runtimes` as saved. No raw file
is added for lifecycle, because the Agent copies only the bundle files it recognizes, and a new
bound file would be dropped from a copied bundle.

### Evaluator migration

After an evaluator change, a saved bundle from the older evaluator is refused until it is
migrated offline into a new folder:

```bash
./bin/audit ingest --raw ./audit-results/raw --reevaluate --out ./audit-results-migrated
```

The new folder holds the reevaluated companion and records `reevaluated_from`; the original
folder is not changed. Reevaluation reads only the saved inputs and needs no network.

### What the Agent consumes

The remediation Agent reads `findings.runtimes` and the companion's runtime baseline and plan
(`basis`, `prerequisite`, `observed[]` and `current_basis`), and copies only the bound files it
recognizes. The inline lifecycle and schedule fields contain no `{path, sha256}` pairs.
A project's `lockfile` and the manifest's `excluded_locks` carry target-relative paths, even
when those paths start with `raw/`. [How the Agent works](../agent/how-it-works.md)

## Container OS packages

Supply a Trivy v2 image report for a discovered image with `audit run --image-report`. Audit
checks the report hash, concrete manifest digest and OCI platform. For a multi-platform image,
the original index bytes establish which child descriptor was scanned. A tag without a binding
has unknown observed OS coverage. [Binding format](image-os-evidence.md)

For Debian and Alpine, Audit reports lifecycle and coverage separately from OS package findings.
It preserves Trivy's installed and fixed distribution revisions and retains validated findings
from an incomplete scan. The saved run contains normalized image evidence for offline replay.

## Commands

- `audit tools` checks the default local package managers.
- `audit run` discovers a target and runs the package managers.
- `audit ingest` uses a saved run or supplied audit JSON and lockfiles.
- `audit enrich` refreshes advisory evidence for a saved run.
- `audit report` regenerates HTML and Markdown from saved findings.
- `audit query` reads a saved run folder, and `audit query runtime` its runtime lifecycle.
- `audit compare` compares two saved run folders. `--format evidence|html` prints the
  comparison evidence. With `--format evidence` or `html`, `--parent DIR` adds the
  intermediate folder of a chain, and `--advisory ID` or `--library NAME[@ECOSYSTEM]` prints
  one advisory's or library's tracking.
  Runtime lifecycle is not a finding, so a change in it alone clears and transitions nothing.
  [Compare two saved audits](query.md#compare-two-saved-audits)

[Usage and flags](README.md#first-steps)

<a id="local-use-ci-and-zazzles-agent"></a>

## Local use, CI and Remediation Skills

Locally, open the HTML report and start with coverage and scope. In CI, record the Markdown
summary and configure a gate on the selected scope. Exit 0 indicates an eligible completed audit
without a threshold hit. Exit 1 means a threshold was met, exit 2 indicates invalid arguments,
and exit 3 means incomplete coverage or an operational failure. A coding agent with Remediation Skills can read the versioned findings to fix them. [Exit-code rules](rules.md#failures-and-exit-codes)
