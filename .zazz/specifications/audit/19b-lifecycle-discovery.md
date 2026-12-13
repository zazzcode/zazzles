# Audit 19B — Lifecycle discovery and capture

Size: large. Depends on 19A. Golden regeneration waits until Audit 18 is complete.

## 0. Capability

On every `run` and external `ingest`, Audit inventories runtime declarations for recognized npm,
pnpm, Python and PHP projects with bounded reads confined to the target root. It saves them in
`raw/run.json` as the inline object `runtime_lifecycle` (plan decision 16) and derives `findings.runtimes` with algorithm `audit-lifecycle-1`: each
declaration with its provenance, plus a summary per project, runtime, environment and context.
`findings.runtimes` is present without `--remediation-facts` and with zero package findings,
so a consumer such as the remediation Agent can read lifecycle status from every bundle; it
uses the same status terms as the companion's runtime baseline. The inline object is named
`runtime_lifecycle` so it does not collide with the Agent's `runtime_evidence_missing` reason.
A `--runtime-evidence` record supplies a measured release for Node, Python or PHP, kept apart
from declared floors and pins; `--php-runtime-evidence` stays as an alias (plan decision 19).

## 1. Required reading

- Plan decisions 1, 5, 6, 9, 11, 12, 15, 16, 17, 19; owner spec §1; 19A §4.4 and §4.6.
- `audit/internal/run/detect.go`; `audit/internal/platform/discover*.go`; `audit/cli/platform.go`;
  `audit/cli/copy_evidence.go:69-94` (always-on capture precedent);
  `audit/cli/recommendation_node_platform.go`; `audit/internal/parse/python/copy_graph.go:54-73`;
  `audit/internal/parse/composer/copy_graph.go:275-299`; `audit/cli/{replay,ingest}.go`;
  `audit/internal/report/json.go`; `audit/cli/compare_integrity_test.go:166-187`.
- [18A §5](18a-run-evidence.md) and [18B §7](18b-comparison-evidence.md).
- Agent consumers this slice must not break: `agent/internal/intake/capture.go` (`gatherRefs`
  copies every `{path, sha256}` pair whose path starts with `raw/`) and
  `agent/internal/intake/binding.go` (`committedInputs` requires an exact comparison-context role
  set).

## 2. Invariants

1. Lifecycle never changes `libraries`, `counts`, `totals`, copies, exit codes or `--fail-on`.
2. Regular files only (`Lstat` plus `SameFile`), 1 MiB per file, the platform walk's caps and
   skip list; no symlink followed; no write, tool invocation or network.
3. A pre-19 bundle replays with no `runtimes` field.
4. **Named byte changes**, for every bundle with a recognized project: `findings.json` gains
   `runtimes`; `raw/run.json` gains the inline objects `runtime_lifecycle` and
   `runtime_schedules`; no raw file is added (plan decision 16). Goldens:
   `audit/testdata/golden/*.findings.json`, `vuln-nextjs.run.json`,
   `audit/testdata/enrich/vuln-nextjs.enriched.findings.json`,
   `audit/testdata/query/*/validate.{jsonl,table}`, the fixture bundle
   `audit/testdata/recommendations/bundle` (`findings.json` and `raw/run.json`), and
   `audit/testdata/compare/golden/*.jsonl` in side and comparison IDs and `findings.json`
   digests only (decision 9). `legacy08` and `legacy10` keep their bytes. Any `report.html` or `summary.md` change waits until Audit 18
   is complete and is listed in the run log. `raw/platform.json` keeps its bytes.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/lifecycle/*.go` and tests | New | Types, normalization, environments, contexts, binding, summary, caps, order |
| `audit/internal/platform/discover.go`, `discover_yaml.go`, `discover_docker.go` | Modified | During the existing walk, also return workflow `setup-*` steps with job IDs and the stage each `stage_alias` names, outside `model.Platform` |
| `audit/cli/platform.go`, new `audit/cli/runtime_observation.go` | Modified, new | `--runtime-evidence` flag and record reader; `--php-runtime-evidence` kept as an alias (§4.6) |
| `audit/cli/runtime_copier_test.go` | New | Copier and comparison-context controls (§4.7) |
| `audit/cli/runtimes.go` (new), `audit/cli/{run,ingest,manifest,replay,output,enrich}.go` | New, modified | Capture, bind, restore, validate, algorithm gate, one clock read, `lifecycle_replayed_by`, relaxed `--reevaluate` |
| `audit/internal/model/findings.go`, new `audit/internal/model/runtimes.go` | Modified, new | `Findings.Runtimes` |
| `audit/internal/report/json.go` | Modified | Validation |
| Schemas: `zazzles.audit.{v1,run.v1}.schema.json`, new `zazzles.audit.runtime-evidence.v1.schema.json` and `zazzles.audit.runtime-observation.v1.schema.json`, mirrors, `schema.go` | Modified, new | Schemas |
| `audit/testdata/runtime/{eol-node,eol-python,eol-php,multi,bindings,hostile}/**`, `audit/testdata/runtime/README.md` | New | Fixtures and hand-written keys |
| `audit/cli/compare_sideid_test.go`, `audit/testdata/compare/golden/pre19/*.normalized.jsonl` | New | Side-ID control (§4.5) |
| Goldens in invariant 4 | Modified | One regeneration |
| `.zazz/specifications/audit/18b-comparison-evidence.md` | Modified | §7 amendment and change-log entry (decision 9) |
| `docs/audit/{rules,findings-schema,how-it-works}.md` | Modified | Sources, terms, backport statement, `setup-node` sentence |

Out of scope: maintenance rows (19C), `.tool-versions`, `runtime.txt`, Kubernetes manifests,
vendor backport tables, binding-policy changes, rendering (19F).

## 4. Contract

### 4.1 Sources and environments (closed codes)

| Runtime | `source` | File and field | Environment | Kinds |
| --- | --- | --- | --- | --- |
| Node | `engines` | `package.json` `engines.node` | `project` | `floor`, `range`, `missing_minimum` |
| Node | `nvmrc`, `node_version_file` | `.nvmrc`, `.node-version` | `local` | `exact`; `line` for a major (`20`, `v20`, `20.x`); `floating` for `lts/*`, `lts/<name>`, `node`, `stable`, `current`, `latest` |
| Python | `requires_python` | `pyproject.toml` `project.requires-python` | `project` | `floor`, `range`, `missing_minimum` |
| Python | `poetry_python` | `pyproject.toml` `tool.poetry.dependencies.python` | `project` | as above, or `unsupported_syntax` |
| Python | `python_version_file` | `.python-version`, each non-comment line | `local` | `exact`, `line`; `pypy3.10` and other non-CPython → `unsupported_implementation` |
| Python | `lock_requires_python` | `uv.lock` `requires-python`; `poetry.lock` `metadata.python-versions`; `pdm.lock` `metadata.targets[].requires_python`; `pylock.toml` `requires-python`; `Pipfile.lock` `_meta.requires.python_version`/`python_full_version` | `lock` | `floor`, `range`, `exact`, `line` |
| Python | `environment_marker` | `tool.uv.environments`, PDM targets | `lock` | `range` with `marker`; contradictions → `marker_conflict` |
| Python | `detector_interpreter` | the pass's `python_markers.version` | `audit_tool` | `exact`; never governs a summary |
| PHP | `composer_require` | `composer.json` `require.php` | `project` | `floor`, `range` |
| PHP | `composer_platform` | `composer.json` `config.platform.php` or `config.platform-check` | `platform` | `exact` for a version; `disabled` for `false`; `config.platform-check: false` or `"php-only"` adds `platform_check_disabled` even without a PHP manifest requirement or pin |
| PHP | `lock_platform_override` | `composer.lock` `platform-overrides.php` | `platform` | `exact` |
| PHP | `php_version_file` | `.php-version` | `local` | `exact`, `line` |
| All | `runtime_evidence` | `--runtime-evidence` record (§4.6); `--php-runtime-evidence` record with `php` | `observed:<environment>` | `exact`, binding `observed` |
| All | `setup_node`, `setup_python`, `setup_php` | workflow `with.*-version` literal, finite `matrix.<key>` list, or `*-version-file` | `ci` | as for version files; other `${{ }}` → `unresolved`; include-only matrix → `unresolved` with `matrix_include_unsupported`; a list that `include` entries extend keeps the list and adds `matrix_include_unsupported`; a file input → `file_reference` |
| All | `container_stage` | `platform.images[]` whose repository's last element is `node`, `python` or `php` | `build` (non-final stage, or any stage of an incomplete Dockerfile), `runtime` (final stage, Compose service), `ci` (workflow container) | tag rules below |

Container tags: a Node major (`node:24`, `24-slim`, `24-alpine`), `3.11-slim` or `8.3-fpm` →
`line`; `24.11.1` or `3.11.4` → `exact`; `lts`, `current`, `latest`, `python:3`, `php:8` or no
tag → `floating`; an unresolved image → `unresolved`.

Container rows carry `stage_role` (`final`, `build`, or `undetermined` for an incomplete
Dockerfile with limit `dockerfile_incomplete`) and `server_role` (`server` for PHP `-fpm` and
`-apache`, `cli` for `-cli`, else `none`). A `stage_alias` stage (`FROM base AS runtime`,
`discover_docker.go:147`) takes the line of the stage it names in the same file, transitively; an
unknown alias gives `unresolved`. A distribution suffix (`python:3.9-slim-bookworm`) never
changes the upstream line's status; a distribution image (`ubuntu:24.04`) never yields a line. A
line older than the snapshot follows 19A §4.4.

**Context** separates deployables inside one environment: `ci` → `<workflow path>#<job id>`;
`build` and `runtime` → `<Dockerfile path>` or `<compose file>#<service>`; others empty.
Different CI jobs, or different Dockerfiles, are separate rows and never a conflict. A
`setup-node` step and a `container: node:20` in the same job share one context.
Flow-style YAML siblings on one line use stable occurrences. A finite setup matrix keeps its
known lines and records uncertainty for floating members. It cannot conflict as a single pin.

Python declarations test the full constraint before naming a minimum. A provable unlisted
minimum stays visible as an unknown line. Marker comparisons on `python_version` use
major.minor, while `python_full_version` considers patch intervals. Only an empty marker
intersection gets `marker_conflict`.

### 4.2 `runtime_lifecycle` in `raw/run.json` (`zazzles.audit.runtime-lifecycle/v1`)

The object is inline in `raw/run.json`, like 19A's `runtime_schedules`; no raw file is added.

```json
{"schema": "zazzles.audit.runtime-lifecycle/v1", "algorithm": "audit-lifecycle-1",
 "assessed_at": "2026-12-12T10:00:00Z", "captured_by": "run",
 "schedule": {"id": "...", "sha256": "..."},
 "projects": [{"project": "services/api", "ecosystem": "python", "status": "recognized"}],
 "declarations": [{"id": "rd:<sha256 of project|runtime|source|file|line|column|occurrence>",
   "project": "services/api", "runtime": "python", "source": "container_stage",
   "file": "services/api/Dockerfile", "line": 3, "field": "FROM", "environment": "runtime",
   "context": "services/api/Dockerfile", "stage_role": "final", "server_role": "none",
   "binding": "direct", "declaration": "python:3.11-slim", "kind": "line",
   "normalized": ["3.11"], "ref": "img:<platform image id>", "limits": []}],
 "limits": []}
```

- `assessed_at` is the single clock read of decision 5. `captured_by` is `run` or `external`.
- `binding`: `direct` (file in the project directory); `inherited` (ancestor inside the target;
  Node follows `readNodeTarget`: a directory whose `.nvmrc` and `.node-version` bind no exact
  release is passed, its declarations kept, and the nearest directory that binds one stops the
  walk; `.python-version` and `.php-version` stop at the nearest directory holding the file); `indirect` (repository-level CI, a container outside the project directory, or a file
  reference); `observed`; `detector`.
  Shared ancestors reuse normalized declaration facts and lookup results. Each project keeps
  its own declaration IDs and binding.
- `normalized` holds line keys with up to four digits per component. A floor or range lists its
  lowest admitted line, a matrix each. Values whose line keys exceed the bound are preserved
  as unsupported declarations. Measured releases with oversized keys are refused at intake.
- Declaration limits: `variable_unresolved`, `matrix_include_unsupported`, `floating_tag`,
  `marker_conflict`, `unsupported_syntax`, `unsupported_implementation`, `file_reference:<path>`,
  `platform_check_disabled`, `dockerfile_incomplete`, `declaration_oversized`. Text is cleaned
  with the existing sanitizers before it is normalized, so the saved text always normalizes to
  the saved form, and capped at 256 bytes: only text over the cap after cleaning is cut, and it
  gets `declaration_oversized`, kind `unresolved` and no line.
- Top-level limits: `runtime_declaration_cap` (2,000), `runtime_declaration_unreadable:<file>`,
  `runtime_discovery_limit`, `runtime_project_excluded:<dir>` (`--ecosystems`; no rows). Failed,
  `no_lockfile` and `unsupported` recognized projects still get rows.
  Discovery retains the first 2,000 declarations in canonical order using bounded batches.
  Declaration ownership distinguishes each recognized runtime in a shared project directory.

### 4.3 `findings.runtimes`

`{algorithm, assessed_at, schedule: {id, sha256, retrieved, age_days}, summary[], declarations[],
limits[]}`, derived only from the raw file, the saved snapshot and `assessed_at`. Summary row:

```json
{"project": ".", "ecosystem": "php", "runtime": "php", "environment": "platform",
 "context": "", "status": "eol", "reasons": [], "governing": "exact",
 "lines": [{"line": "8.1", "status": "eol", "end": "2025-12-31", "precision": "day",
            "provisional": false}],
 "listed": [{"line": "8.1", "kind": "floor"}], "conflict": false,
 "suggested": "8.3", "suggested_end": "2027-12-31", "declarations": ["rd:..."], "limits": []}
```

- One row per (project, runtime, environment, context) with declarations, plus a `project` row
  for every recognized project and runtime (`unknown`/`no_declaration` when empty).
- **Within one row an exact pin governs.** Exact or line declarations set `lines` and `status`
  (`governing: exact`), and floors appear only in `listed`; otherwise floors and ranges govern
  (`governing: floor`). `status` is the most severe line status (`eol` > `ending` > `unknown` >
  `supported`); every governing line stays listed.
- `conflict` is true when two single-valued governing declarations (kind `exact` or `line`) in
  one row normalize to different lines: `.nvmrc` 18 vs `.node-version` 20; `config.platform.php` 8.1.27 vs lock
  override 8.2.0; `setup-node` 22 vs `container: node:20` in one job. A finite matrix is never a
  conflict. No row picks the newest declaration.
- `suggested` is `Recommend` with floor = max(the `project` row's lowest line, the row's highest
  governing line), so it never suggests a line below what the row already uses.
- Row limit `deployment_unobserved` when a project has no `runtime` or `observed:*` row.

### 4.4 Replay, algorithm gate and replay marker

- Replay re-derives `findings.runtimes`, which must match.
- A saved `algorithm` other than the build's is refused unless `ingest --raw --reevaluate`,
  which re-derives with the current algorithm from the saved declarations, snapshot and
  `assessed_at`. The requirement at `audit/cli/ingest.go:117` is relaxed: `--reevaluate` is
  accepted when the bundle has a saved candidate assessment **or** a saved lifecycle `algorithm`
  that differs from the build's; otherwise the error is "--reevaluate needs a saved candidate
  assessment or an older lifecycle algorithm".
- Replay marker: `ingest --raw` sets manifest field `lifecycle_replayed_by: "ingest_raw"`, and
  `enrich` of a raw bundle sets `"enrich"`. Fresh runs and external ingests omit it. 19F reads
  only this field.
- A pre-19 bundle gets no `runtimes`; `query` and the report say so (19F).

### 4.5 Side-ID control (decision 9)

The slice's first commit, before any `-update`, writes
`audit/testdata/compare/golden/pre19/<name>.normalized.jsonl` for the three goldens of
`TestCompareReviewerGoldens`. Normalization replaces each distinct `s-<64 hex>` and `x-<64 hex>`
value, and each `run_sha256`/`manifest_sha256` value, with `<id-N>` in order of first
appearance. `TestCompareGoldensModuloSideIDs` (`audit/cli/compare_sideid_test.go`) normalizes
the regenerated goldens the same way and asserts equality with `pre19/`, after masking in both
each row's `findings.json` ref digest and the summary `detail_sha256` as `<digest-N>`. It also
decodes each side's `findings.json`, deletes `runtimes`, and requires the re-encoded bytes to
have the digest the `pre19/` copy cites.
19A already committed the `pre19/` copies and the test, because its evaluator bump moved the
side IDs first (19A §8); 19B keeps them and regenerates the goldens once.

### 4.6 Measured-release record (plan decision 19)

`audit run --runtime-evidence FILE` (repeatable, at most 100 files of 32 KiB) reads:

```json
{"schema": "zazzles.audit.runtime-observation/v1", "project": "services/api",
 "environment": "production", "runtime": "python", "version": "3.11.9"}
```

- `runtime` is `node`, `python` or `php`; `project` must be a recognized project of a matching
  ecosystem (`node` for npm or pnpm) that `--ecosystems` does not exclude. `environment` follows the existing platform pattern.
  `version` is an exact release. The path rules, size limit and errors match
  `readPHPRuntimes` (`audit/cli/platform.go:37-73`).
- A duplicate (project, runtime, environment), across both flags, is rejected.
- **Alias.** `--php-runtime-evidence` keeps its record shape and still writes
  `raw/platform.json` `php_runtimes` with the same bytes. A record with `php` also yields a
  lifecycle row, exactly as a `--runtime-evidence` record with `runtime: php`.
- Each record becomes a `runtime_lifecycle` declaration with `source: runtime_evidence`,
  `environment: observed:<environment>`, `binding: observed`, `kind: exact`, empty `file`,
  `field` naming the flag, and `record_sha256`, the SHA-256 of the record bytes. Replay reads it
  from the inline object, so no record file is bound.
- An observed release never governs a `project`, `local`, `ci`, `build` or `runtime` row. It
  has its own `observed:<environment>` row, and 19E copies it into the baseline's `observed[]`.

### 4.7 Copier and comparison-context controls (plan decisions 16 and 17)

- No new `{path, sha256}` pair. Inside `runtime_lifecycle` and `runtime_schedules` no object
  has both a `path` and a `sha256` key. Declarations name their source with `file`, schedule
  `sources` with `url`, `revision` and `sha256`, and measured records with `record_sha256`. The
  set of `{path, sha256}` pairs in `raw/run.json` whose path starts with `raw/` equals the
  slice base's set for every golden fixture.
- Comparison-context roles are unchanged. `raw/comparison-context.json` gains no observed input
  and no role: no `.python-version`, `.php-version`, Dockerfile, Compose file or workflow. The
  Agent's `committedInputs` requires the exact role set, so a new role would hold every signed
  run.

## 5. Acceptance criteria

1. **EOL with zero findings (A1).** At 2026-12-12, no flags, zero advisories, exit 0:
   `runtime/eol-node` (npm, engines `>=16`, `.nvmrc` 16.20.2) has `project` and `local` rows
   `eol`; `runtime/eol-python` (requirements, `requires-python >=3.7`, `.python-version` 3.9.18)
   has `project` (3.7) and `local` rows `eol`; `runtime/eol-php` (`require.php ^7.3 || ^8.1`,
   `config.platform.php` 8.1.27) has a `project` row (lowest admitted line 7.3) `eol` with
   `older_than_oldest_listed_eol`, a `platform` row (exact) `eol`, and no `local` row. Test:
   `TestLifecycleEOLZeroFindings`.
2. **Separate provenance (A2).** `runtime/multi` holds a root pnpm workspace (`packages/*`) with
   engines `>=18`; root CI with job `test` (`setup-node` matrix `[20, 22, 24]`) and job `e2e`
   (`container: node:20` plus `setup-node` 22); a root Dockerfile `FROM node:24 AS build` then
   final `FROM node:22-slim`; `services/api`, a Python project with `.python-version` 3.12.7 and
   stages `python:3.12-slim AS base`, `FROM base AS runtime` (alias, final); and `apps/web`, an
   npm project with its own `package-lock.json` outside the workspace globs, without engines.
   Expected: floor, the two jobs and the final image are separate rows; `e2e` has
   `conflict: true` and `test` does not; the `services/api` final row is 3.12 through the alias;
   `apps/web` inherits root engines (`inherited`) and sees root CI as `indirect`; job `test`'s
   `suggested` is `24`. Test: `TestLifecycleProvenance`.
   Shared directories, single-line YAML and long alias chains replay through
   `TestLifecycleDiscoverySharedLocations`. `TestDiscoveryBoundsCollectedDeclarations`
   checks that the collector stays bounded and retains the first records in canonical order.
3. **Conditional bindings (A3).** One table on `runtime/bindings`, one row each: no declaration;
   `python-version-file`; `lts/*`, `python:3`, `php:8`, `latest`; `config.platform.php: false`;
   `config.platform-check: false`; `.nvmrc` vs `.node-version`; `config.platform` vs lock
   override; `${{ matrix.py }}` include-only; `ARG PHP_VERSION` without default; incomplete
   Dockerfile (`undetermined`, `build`); `pypy3.10`; `python:3.9-slim-bookworm` (3.9 `eol`, no
   extension); `ubuntu:24.04` (no line); `node:0.6` (`older_than_oldest_listed_eol`); the
   detector interpreter; `deployment_unobserved`; a project excluded by `--ecosystems`. None
   yields a guessed line. Test: `TestLifecycleBindings`.
4. **Scopes, mixed, counts (A9).** `--scope all` and `--scope prod` give identical
   `findings.runtimes`. A target with npm, Python and PHP projects gives each its rows. For every
   golden fixture, `findings.json` without `runtimes` equals the slice base bytes, and `totals`
   and `counts` are unchanged. Test: `TestLifecycleScopesAndCounts`.
5. **Replay after change (A8).** `runtime/multi` captured at T1: with the clock at T2 and
   `embeddedSnapshot` replaced, `ingest --raw` reproduces `findings.runtimes` and sets
   `lifecycle_replayed_by`; a fresh run at T2 differs. A tampered `runtime_lifecycle` object
   (including a container line that no longer matches its saved image), an unknown
   image `ref`, or a different saved `algorithm` without `--reevaluate` exits 3; `--reevaluate`
   on a lifecycle-only bundle succeeds; a pre-19 bundle replays with no `runtimes`; `enrich` of
   the raw bundle keeps `assessed_at`; a fresh run has `generated_at` = `assessed_at` = the
   candidate fetch time. Tests: `TestLifecycleReplay`, `TestEnrichRawLifecycleReplay` (lifecycle
   part), `TestFreshAssessmentOneClockRead`.
6. **Legacy bundles (A9).** Every saved bundle under `audit/testdata` validates, replays and
   queries as at the slice base. Test: `TestLifecycleLegacyBundles`.
7. **Hostile and bounded (A10).** Control characters, HTML and a local-path sentinel are
   cleaned; a pin behind a byte order mark or before a zero-width space is read, and a
   220-byte declaration is kept whole, each bundle passing `query` and `ingest --raw`; a 2 MiB `.python-version` and a symlinked `.php-version` give
   `runtime_declaration_unreadable`; a 300-byte declaration gives `declaration_oversized`; 2,001
   declarations give `runtime_declaration_cap`; the target tree digest is unchanged; refusing
   transports see no request; fake-tool invocation counts equal the slice base. Test:
   `TestLifecycleHostileInputs`.
8. **Audit 18 coexistence.** `TestCompareGoldensModuloSideIDs` passes; the 18B §7 amendment and
   change-log entry are added.
9. **Measured releases (owner spec §1, plan decision 19).** On `runtime/multi`, records for
   `apps/web` (`node` 22.11.0, `production`) and `services/api` (`python` 3.11.9,
   `production`), and on `runtime/eol-php` an alias `--php-runtime-evidence` record (`php`
   8.3.14, `production`), give `observed:production` rows with `binding: observed` and
   `record_sha256`, separate from the floor, pin and image rows of the same project.
   `raw/platform.json` equals the slice base's bytes for the same alias run. A record
   whose runtime does not match the project's ecosystem, a duplicate across both flags, a
   non-exact `version`, a record for a project `--ecosystems` excludes and a 33 KiB file are
   rejected. `ingest --raw` reproduces the rows
   without the record files. Test: `TestRuntimeEvidenceRecords`.
10. **Copier and comparison roles (plan decision 17).** For every 19B fixture and golden bundle:
    no object inside `runtime_lifecycle` or `runtime_schedules` has both `path` and `sha256`; the
    `raw/`-prefixed `{path, sha256}` set equals the slice base; and the role set of every
    `raw/comparison-context.json` equals the slice base, on `eol-node` and on `multi` (Dockerfile,
    workflow and `.python-version`). The Agent's
    `go test ./agent/... -count=1` passes on the slice head. Tests:
    `TestRuntimeCaptureAddsNoBundleReference`, `TestComparisonContextRolesUnchanged`.

## 6. Test strategy and TDD entry

Keys come first in `audit/testdata/runtime/README.md`; AC 3 is one table; synthetic `zz-`
fixtures run through the fake-tool harness; the `pre19/` copies are committed before one
regeneration with `-update`. First failing test: `TestLifecycleEOLZeroFindings/python`.

1. Fixtures and keys; `pre19/` copies; AC 1–3 and AC 10 red.
2. `lifecycle` normalization, contexts and summary; platform steps and aliases.
3. Capture, bind, restore, gate, clock, marker, measured records; AC 4–9.
4. Goldens (after Audit 18 if report or summary bytes move); docs; 18B amendment.

```go
package lifecycle

const Algorithm = "audit-lifecycle-1"

type Input struct {
	Projects []model.Project
	Images   []model.PlatformImage
	Steps    []platform.RuntimeStep // setup-* steps with workflow and job
	Aliases  []platform.StageAlias  // stage_alias → named stage, same file
	Observed []model.RuntimeObservation // --runtime-evidence and alias records
	Markers  map[int]*model.PythonMarkers
	Files    func(rel string) ([]byte, error) // bounded, root-confined, regular only
}
func Discover(in Input) (Raw, error)
func Derive(raw Raw, s *freshness.Snapshot) (model.Runtimes, error)
```

## 7. Halt conditions

A needed fact requires execution (record and skip); a package count changes; a golden changes
that invariant 4 does not list; a compare golden differs beyond normalized IDs; an Agent test
fails, or the change would need a new comparison-context role or bound file.

## 8. Change log

- 2026-12-13. Sharded review SD-3–SD-5. §4.1 evaluates intersecting Python clauses
  and distinguishes minor markers, full-version markers and unlisted minima.
  `TestPythonDiscoveryAppliesFullConstraint` covers each case.

- 2026-12-13. Sharded review SD-8, SD-9 and SD-12. Capture records a disabled Composer
  platform check without a manifest pin, reports the actual TOML source line for lock
  metadata and individual PDM targets, and reuses inherited declarations. Tests:
  `TestPlatformCheckWithoutPHPDeclaration`, `TestPythonLockConstraintLocations` and
  `TestDiscoveryReadsInheritedFilesOnce`.

- 2026-12-13. Sharded review SD-1, SD-2, SD-6, SD-10 and SD-11. Capture and replay use
  stable source occurrences and indexed runtime ownership. Docker aliases resolve in stage
  order. Finite matrices preserve floating alternatives and the declaration collector
  enforces the cap during capture. Tests in AC 2 and `TestSetupMatrixUncertaintyAndConflicts`
  cover the corrected behavior. Platform image file paths must be target-relative before
  ownership lookup. `TestValidateRefsRejectsNonrelativeImageFiles` covers malformed paths, and
  `TestAliasReplayAtDeclarationCap` checks both retained and capped final stages.

- 2026-12-13. Sharded review SD-7. §4.2 applies the wire-format line bound during capture
  and measured-release intake. `TestNormalize` and `TestRuntimeEvidenceRecords` cover both paths.

- 2026-12-12. Owner direction (plan decision 18): Audit 19 integrates with the Agent. Added the
  `--runtime-evidence` record for Node, Python and PHP with `--php-runtime-evidence` as an alias
  (§4.6, AC 9), the copier and comparison-context controls (§4.7, AC 10), and the Agent consumers
  to required reading. The gate is the plan's full `go test ./agent/... -count=1`.
- 2026-12-12. Implementation (opus). Small deviations:
  - The lifecycle schema file is `zazzles.audit.runtime-lifecycle.v1.schema.json`, after the
    rename to `runtime_lifecycle`; §3's `runtime-evidence` name predates it.
  - `freshness` exports `LineKey`, `CompareLineKeys` and `AgeDays` so the lifecycle package uses
    the schedule's own line keys and age.
  - The platform walk also returns the declared text of unresolved images (`Bases`) and each
    alias's text, so `FROM php:${PHP_VERSION}-fpm` is attributed to PHP as `unresolved`.
  - Validation re-normalizes every declaration whose text alone decides its form, reading a
    `poetry.lock` `python-versions` in Poetry's syntax. Container and CI declarations are checked
    by their image `ref`, closed codes and order.
  - An unreadable nearest `.nvmrc`, `.node-version`, `.python-version` or `.php-version` stops
    the ancestor walk, so an ancestor's file never replaces it.
  - A bundle that lost `runtime_schedules` is re-derived under `--reevaluate` only when the
    build's snapshot has the identical id and digest the lifecycle object names.
  - Query and report validate the saved object; the older-algorithm gate applies to replay
    (`ingest --raw`, `enrich`, report's raw path). Report refuses a tampered object by writing no
    digest, as it does for a tampered schedule, rather than exiting 3.
  - The test helper `withoutRunRecord` also drops `lifecycle_replayed_by`, which describes the
    replaying command, like timings.
  - Files outside §3's table, each a direct consequence of it: `audit/internal/freshness`
    (exports above), `audit/internal/schema/{bundle.go,schema_test.go}` (inline lifecycle
    validation, schema list), `audit/cli/run_record.go` (the single clock read),
    `audit/cli/runtime_schedules.go` (restore hook), `audit/cli/{cache_test.go,runtime_schedules_test.go}`
    (helpers above) and `audit/internal/lifecycle` unit tests.
  - 19A's `TestEnrichRawLifecycleReplay` assertion that a bundle without a baseline holds no
    snapshot was replaced: invariant 4 binds the snapshot for every recognized project.
- 2026-12-12. Lead decisions on the two implementation halts:
  - Compare goldens: comparison rows cite `findings.json` by digest and the summary's
    `detail_sha256` hashes those rows, so both move when `findings.json` gains `runtimes`. §4.5's
    control now masks them too and proves each side's `findings.json` differs only by `runtimes`;
    plan decision 9 and the 18B §7 amendment say so.
  - `audit/testdata/recommendations/bundle` joins invariant 4's golden list and is regenerated
    once: `findings.json` gains `runtimes`, and `raw/run.json` gains the two inline objects.
- 2026-12-12. Review fixes (independent review of the 19B commit):
  - Capture cleans the declared text before normalizing it, so a byte order mark or zero-width
    rune no longer hides a pin or makes the bundle refuse to replay. The 256-byte cap is the only
    cut; `declaration_oversized` marks text over it after cleaning, and validation refuses that
    limit on text that was not cut (§4.2).
  - Only `exact` and `line` declarations count toward `conflict`. A floor or range stores one
    line, its lowest admitted line, but is not single-valued, so `requires-python` with Poetry's
    `python`, or two `pdm.lock` targets, no longer conflict (§4.3).
  - Replay derives every container declaration again from the saved platform images and
    requires the saved one: text, kind, line, stage and server role, environment, context and
    binding. A stage alias's text and an unresolved base's text come from the saved declaration;
    the alias must still name an earlier stage of the same Dockerfile. A literal `setup-*`
    version is re-normalized from its text like a version file. This replaces the earlier
    deviation that checked container and CI declarations only by their image `ref`; a matrix or
    other `${{ }}` value is still checked by closed codes only (AC 5).
  - A matrix list that `matrix.include` entries extend for the same key keeps the listed lines
    and adds `matrix_include_unsupported`, so an included CI line no longer disappears without a
    trace (§4.1).
  - `--runtime-evidence` records are checked after `--ecosystems` marks excluded projects, so a
    record for an excluded project is refused with exit 2 instead of being dropped (§4.6).
    `--php-runtime-evidence` keeps its former acceptance and `raw/platform.json` bytes; its
    lifecycle row is dropped with the project's `runtime_project_excluded:<dir>` limit.
  - Review question 1, decided from the specs: 19G §4.1's "every status, including `missing` and
    `unsupported`" names `recommendation_evidence.status` values, which intake sets in
    `agent/internal/intake/recommendations.go`. Lifecycle rows are attached whatever that status
    is, and row statuses stay closed to `supported`, `ending`, `eol` and `unknown`. 19G §4.1 is
    reworded to say so.
  - Review question 2, decided by the lead's rule (follow 19G and `readNodeTarget` unless the
    owner spec says otherwise; the owner spec asks to "use existing discovery rules for nested
    roots, inheritance and exclusions"): the Node pin walk now matches `readNodeTarget`. A
    directory whose pins bind no exact release, by `readNodePin`'s rule (an alias, a line, or two
    pins that disagree), is passed with its declarations kept, and the nearest exact pin binds
    `inherited`. For project `.nvmrc lts/*` with root `.nvmrc 20.11.0`, the `local` row lists
    the floating direct declaration and is governed by the inherited 20.11.0, the release
    binding evaluates. An unreadable file still stops the walk. Python and PHP version files
    keep the nearest-directory walk.

### PR #148 copier control

- SD-13. `TestRuntimeCaptureAddsNoBundleReference` compares each manifest's raw path and
  digest pairs against `audit/testdata/runtime/pre19/copier-refs.json`. The counts and pairs
  were captured with slice-base code at `93b061f2` and the same fake detector fixtures.
  The comparison includes the six 19B fixtures, golden fixture captures and comparison
  sides, and the three saved recommendation bundles. The test also checks both inline
  objects recursively for path and digest keys.

## Shared agent rules

Shared agent rules for every slice:

- Work on the assigned stacked branch and commit at green checkpoints.
- Keep `git diff <slice base> --stat` inside the slice's scope.
- Pass an explicit model to every subagent and begin its description with that model.
- Halt on any of these:
  - three consecutive failures of one test;
  - a file outside the scope;
  - an unprescribed standard;
  - a byte change the slice does not name.

A slice is done when its ACs are recorded, its golden diffs are logged, the plan's gates
(including `go test ./agent/... -count=1`) are green and the docs are updated.
