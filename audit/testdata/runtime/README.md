# Runtime lifecycle fixtures

Synthetic targets for runtime lifecycle discovery. Every package is a `zz-` placeholder; no
fixture names a real project. The keys below are written by hand from the schedule snapshot
and checked by the tests named with each fixture. Statuses are at 2026-12-12T00:00Z.

## `eol-node` (`TestLifecycleEOLZeroFindings/node`)

An npm project with engines `>=16` and `.nvmrc` `16.20.2`, and no advisories.

| Row | Governing | Lines | Status |
| --- | --- | --- | --- |
| `project` | floor | 16 | `eol` |
| `local` | exact | 16 | `eol` |

## `eol-python` (`TestLifecycleEOLZeroFindings/python`)

A requirements project with `requires-python >=3.7` and `.python-version` `3.9.18`.

| Row | Governing | Lines | Status |
| --- | --- | --- | --- |
| `project` | floor | 3.7 | `eol` |
| `local` | exact | 3.9 | `eol` |

## `eol-php` (`TestLifecycleEOLZeroFindings/php`)

`require.php` `^7.3 || ^8.1` and `config.platform.php` `8.1.27`; no `.php-version`.

| Row | Governing | Lines | Status |
| --- | --- | --- | --- |
| `project` | floor (range) | 7.3 | `eol`, `older_than_oldest_listed_eol` |
| `platform` | exact | 8.1 | `eol` |

## `multi` (`TestLifecycleProvenance`)

A root pnpm workspace (`packages/*`, engines `>=18`), root CI, a root multi-stage Dockerfile,
`services/api` (Python) and `apps/web` (npm, outside the workspace globs, no engines).

| Project | Row | Binding | Lines | Status | Notes |
| --- | --- | --- | --- | --- | --- |
| `.` | `project` | direct | 18 | `eol` | engines floor |
| `.` | `ci` `#test` | indirect | 20, 22, 24 | `eol` | matrix; no conflict; suggested `24` |
| `.` | `ci` `#e2e` | indirect | 20, 22 | `eol` | `container: node:20` and `setup-node` 22; conflict |
| `.` | `build` `Dockerfile` | direct | 24 | `supported` | `node:24 AS build` |
| `.` | `runtime` `Dockerfile` | direct | 22 | `ending` | final `node:22-slim` |
| `apps/web` | `project` | inherited | 18 | `eol` | root engines |
| `apps/web` | `ci`, `build`, `runtime` | indirect | as root | as root | root CI and root Dockerfile |
| `services/api` | `local` | direct | 3.12 | `supported` | `.python-version` 3.12.7 |
| `services/api` | `build` | direct | 3.12 | `supported` | `python:3.12-slim AS base` |
| `services/api` | `runtime` | direct | 3.12 | `supported` | `FROM base AS runtime`, through the alias |

With `--runtime-evidence` records for `apps/web` (node 22.11.0) and `services/api` (python
3.11.9), each project gains an `observed:production` row (`binding: observed`).

## `bindings` (`TestLifecycleBindings`)

One project or file per case; run with `--ecosystems npm,python,php`. None yields a guessed line.

| Case | Where | Row | Result |
| --- | --- | --- | --- |
| No declaration | `node-none` | `project` | `unknown`, `no_declaration`, `deployment_unobserved` |
| `python-version-file` | `.github/workflows/ci.yml#file` | `ci` | `file_reference`, `unknown` |
| `lts/*` | `node-lts/.nvmrc` | `local` | `floating`, `unknown` |
| `python:3` | `py-images/Dockerfile` | `runtime` | `floating`, `unknown` |
| `php:8` | `php-floating/Dockerfile` | `runtime` | `floating`, `unknown` |
| `latest` | `node-latest/Dockerfile` | `runtime` | `floating`, `unknown` |
| `config.platform.php: false` | `php-disabled` | `platform` | `disabled`, `unknown` |
| `config.platform-check: false` | `php-check` | `project` | limit `platform_check_disabled` |
| `.nvmrc` 18 vs `.node-version` 20 | `node-pins` | `local` | conflict |
| `config.platform` 8.1.27 vs lock override 8.2.0 | `php-override` | `platform` | conflict |
| `${{ matrix.py }}` include-only | `.github/workflows/ci.yml#include` | `ci` | `unresolved`, `matrix_include_unsupported` |
| `ARG PHP_VERSION` without default | `php-arg/Dockerfile` | `runtime` | `unresolved`, `variable_unresolved`, `server` |
| Incomplete Dockerfile | `node-incomplete/Dockerfile` | `build` | `undetermined`, `dockerfile_incomplete` |
| `pypy3.10` | `py-images/.python-version` | `local` | `unsupported_implementation` |
| `python:3.9-slim-bookworm` | `py-images/Dockerfile.bookworm` | `runtime` | 3.9 `eol`, no reason |
| `ubuntu:24.04` | `py-images/Dockerfile.ubuntu` | none | no declaration |
| `node:0.6` | `node-old/Dockerfile` | `runtime` | `eol`, `older_than_oldest_listed_eol` |
| Detector interpreter | `py-images` | `audit_tool` | `unknown`, `detector_interpreter` |
| Excluded by `--ecosystems` | `pnpm-excluded` | none | limit `runtime_project_excluded:pnpm-excluded` |

## `hostile` (`TestLifecycleHostileInputs`)

engines text with HTML and a local-path sentinel, an `.nvmrc` with control characters and a
300-byte `.node-version` (`declaration_oversized`). The test adds a 2 MiB `.python-version`, a
symlinked `.php-version` and 2,001 Dockerfile stages in a temporary copy.

## Maintenance rows (`TestMaintenanceRuntimeRowsPythonPHP`)

`--package-freshness` on `eol-python` and `eol-php`: `packages: []`, the notice
`Package freshness covers npm, pnpm and Yarn.` and these runtime rows, in this order. No request is
sent. `source` is the runtime's first schedule source.

| Fixture | `file` | `declaration` | `version` | `status` | `eol` |
| --- | --- | --- | --- | --- | --- |
| `eol-python` | `pyproject.toml` | `>=3.7` | `3.7` | `eol` | `2023-06-27` |
| `eol-python` | `.python-version` | `3.9.18` | `3.9.18` | `eol` | `2025-10-31` |
| `eol-php` | `composer.json` | `^7.3 \|\| ^8.1` | `7.3` | `eol` | none (older than the schedule) |
| `eol-php` | `composer.json` | `8.1.27` | `8.1.27` | `eol` | `2025-12-31` |

The `scope` subtest adds to `eol-python` a `Dockerfile` (`python:3.11-slim AS build`, final
`python:3.13-slim`), a workflow `setup-python` `3.12` and a measured 3.12.7 record. The rows
gain `3.11` `ending` (`2027-10`) and `3.13` `supported` (`2029-10`) from the `Dockerfile`, then
`3.12` `supported` (`2028-10`) from the workflow; the measured release adds no row.

## Pre-discovery copier control

`pre19/copier-refs.json` pins the complete raw path and SHA-256 pairs from the pre-discovery
Audit code at `93b061f2`. The captures used today's fixture inputs and the same deterministic
fake tools and clocks as `TestRuntimeCaptureAddsNoBundleReference`. It also pins the stored
recommendation manifests as they existed at that commit. The test compares the current
capture to these pairs and checks each inline lifecycle and schedule object recursively.
A comparison context records the candidate evaluator, so the five `compare/*` digests of
`raw/comparison-context.json` follow each raise of `candidate_evaluation_version`; they were
last updated for evaluator 13. The four `declarations.json` digests of the pnpm projects follow the
`pnpm_project` record that the capture gained on 2026-12-22 for the pnpm commands.

`pre-target/` holds bundles frozen by evaluator 11 before the adaptive runtime target (19H).
Plain replay and `enrich` refuse them; the tests re-evaluate them.

## Baseline evidence (19E)

Each fixture carries its local registry responses under `registry/` (npm documents by name,
Packagist `p2` documents by vendor and package), served by the test transport and removed from
the audited copy with `audit/` and `evidence/`. `ordering/*.base.json` holds, per run, the
plan, recommendations and evaluated move-line impact. The tests compare the adaptive plan
and omit derived prerequisite-link and impact classification fields from the ordering control.

| Fixture | Inputs | Expected at 2026-12-12 | Test |
| --- | --- | --- | --- |
| `php-conflict` | `require.php` `>=8.1 <8.3`, `config.platform.php` 8.1.27, lock override 8.2.0; `zz/easy` fix 1.0.1 needs `>=8.1`, `zz/fixable` fix 1.1.0 needs `^8.2`; `evidence/` records production 8.2.10 and cli 8.1.2 | 8.1.27 `exact` `eol`, target `8.6.x` and fallback `8.3.x`, with impact from `composer.json` and the pin on both lines (`excludes_line`); one `platform` conflict 8.1/8.2; observed cli 8.1.2 `eol`, production 8.2.10 `ending`; `zz/fixable` links to the runtime action, `zz/easy` does not | `TestPHPRuntimeConflictImpact`, `TestRuntimePrerequisiteLinks` |
| `php-conflict`, `config.platform.php: false` | as above | baseline `platform-disabled`, `unbound`, `unknown`, no move; target `8.6.x` and fallback `8.3.x`; recommendations `runtime_incompatible` | `TestPHPRuntimeDisabledVisible` |
| `php-conflict`, only `require.php` `^8.1`, or none | as above | `floor` 8.1.0; or `unbound` with every package action linked (`current_runtime_unknown`) | `TestRuntimeCurrentBasis`, `TestRuntimePrerequisiteLinks` |
| `node-ordering` | engines `>=18`, `.nvmrc` 18.19.0; `zz-server` fix 2.0.0 needs `>=20` | `exact`; plan `runtime-upgrade` `26.x` then `zz-server` 2.0.0, with fallback `24.x` | `TestRuntimeOrderingUnchanged`, `TestRuntimeCurrentBasis` |
| `node-floor` | engines `>=18`, no pin; locked `zz-modern` needs `>=26`, `zz-legacy` `>=14 <20`; `zz-easy` fix 1.0.1 needs `>=16`, `zz-hard` fix 2.0.0 `>=20` | `floor` 18.0.0; impact `zz-modern` `requires_newer` on 18 and `zz-legacy` `excludes_line` on 26; diagnostic target with `every_maintained_line_excluded` and `no_compatible_fallback`; `zz-hard` links, `zz-easy` does not; the test's variant with `zz-modern` at `^18.20.0 \|\| >=20` gives one `requires_newer_patch` row on 18 and no limit | `TestRuntimeImpactCurrentLine`, `TestRuntimePrerequisiteLinks` |
| `node-floor` variants | `.nvmrc` 24.11.1; no engines; a production 22.11.0 record | no move, line-24 blockers and diagnostic target; `unbound` with every action linked; observed 22.11.0 `ending` with `current` unchanged | `TestRuntimeImpactCurrentLine`, `TestRuntimePrerequisiteLinks`, `TestRuntimeCurrentBasis` |

`vuln-nextjs` (`pnpm/`) and `vuln-symfony` (`composer/`, with a generic Packagist stub that
answers the locked release and 99.0.0) are the real-application ordering controls.

## Python projection (19D)

Each fixture is a uv project audited with `ingest --osv-python` from its saved
`osv-python.json`, with its PyPI responses under `registry/pypi/` (`<name>.json` and
`<name>/<version>.json`). `ordering/python-eol-plan.base.json` holds the slice base's companion
used to verify package recommendations and candidate evidence independently of the runtime
baseline and plan.

| Fixture | Inputs | Expected at 2026-12-12 | Test |
| --- | --- | --- | --- |
| `python-eol-plan` | `requires-python >=3.9`, `.python-version` 3.9.18; affected `zz-easy` 1.0.0, fix 1.0.1 declares no `Requires-Python`; affected `zz-web` 1.0.0, fix 2.0.0 needs `>=3.10`; affected `zz-tool` 1.0.0, fix 3.0.0 needs `>=3.13` | 3.9.18 `exact` `eol`, target `3.15.x` and fallback `3.12.x`; target projection tested `>=3.15,<3.16`; plan `runtime-upgrade`, the current `zz-easy` 1.0.1, then projected `zz-tool` 3.0.0 and `zz-web` 2.0.0 with the runtime prerequisite; fallback projection keeps `zz-tool` blocked with `requires_newer_than_recommended:3.13`; a 500 for `zz-web` 2.0.0 gives `metadata_unavailable` on that change only | `TestPythonProjectionPlan`, `TestPythonProjectionPartialProvider`, `TestPythonNoInventedPatch`, `TestAgentIntakeBundlesCurrent` |
| `python-eol-plan` variants | `.python-version` removed with `requires-python` `>=3.9.2`, `>=3.9` or `>3.9,<4`; `.python-version` 3.12 or 3.11.9 with a `Pipfile.lock` on 3.12.7 | `floor` 3.9.2, `3.9`, `3.9`; `line` 3.12; `python_current_conflict:3.11.9\|3.12.7` | `TestPythonCurrentBinding` |
| `python-markers` | affected `zz-patch` (fix needs `>=3.12.4`), `zz-minor` (`!=3.12.*`), `zz-gone` (no release document), `zz-backport` behind `python_version < '3.11'`; locked `zz-capped` `<3.12`; `lint` group `zz-lint` behind `python_version < '3.12'`; `docs` extra; PyPy and `win32` markers; a `Pipfile.lock` on 3.9.18 | `patch_dependent`; `excludes_recommended:!=3.12.*`; `metadata_unavailable`; `zz-backport` and `zz-lint` edges `removed` (`affected` kept, counts unchanged); `zz-capped` blocker and `uv.lock` regeneration; `group_not_evaluated:docs`, `implementation_unknown`, `marker_unbound:sys_platform`; `Pipfile.lock` `lock_requires_python` | `TestPythonProjectionMarkers` |
