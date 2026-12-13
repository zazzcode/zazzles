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
