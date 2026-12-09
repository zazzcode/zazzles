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
`audit query dep <id>` if the two disagree. The `raw/`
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
