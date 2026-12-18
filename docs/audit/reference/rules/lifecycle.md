# Runtime lifecycle rules

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Check runtime support](../../guides/maintenance.md) · [Runtime baseline](runtime.md)

## Runtime lifecycle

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

**What we recommend.** Upgrade `eol` and `ending` lines first where they run: the `runtime` and `observed` rows. Read a
floor row as the oldest line the project still admits, not the line it runs. Supply a measured
release with `--runtime-evidence` when deployments are not declared in the repository.

**Why.** A dependency audit can be clean on an end-of-life runtime. Keeping each declaration with its
source, environment and binding shows which line a deployment actually uses, instead of one
inferred version. Lifecycle is evidence, not a finding: it changes no count, total, exit code
or `--fail-on`.
