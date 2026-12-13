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

Use `--runtime-evidence` with a `zazzles.audit.runtime-observation/v1` record to add a release
measured in an environment, such as `{"schema": "zazzles.audit.runtime-observation/v1",
"project": "services/api", "environment": "production", "runtime": "python", "version":
"3.11.9"}`. It gets an `observed:production` row of its own and never governs a declared row.
A `--php-runtime-evidence` record's `php` version yields the same row.
[Runtime lifecycle rules](rules.md#runtime-lifecycle) and
[fields](findings-schema.md#runtime-lifecycle)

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

[Usage and flags](README.md#first-steps)

<a id="local-use-ci-and-zazzles-agent"></a>

## Local use, CI and Remediation Skills

Locally, open the HTML report and start with coverage and scope. In CI, record the Markdown
summary and configure a gate on the selected scope. Exit 0 indicates an eligible completed audit
without a threshold hit. Exit 1 means a threshold was met, exit 2 indicates invalid arguments,
and exit 3 means incomplete coverage or an operational failure. A coding agent with Remediation Skills can read the versioned findings to fix them. [Exit-code rules](rules.md#failures-and-exit-codes)
