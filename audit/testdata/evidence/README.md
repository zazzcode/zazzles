# Audit 18A run evidence fixtures

Synthetic, offline fixtures for `evidence.json` (`zazzles.audit.evidence/v1`). Package names,
advisory IDs and URLs are invented; no file holds a real project, registry address, credential or
host path. The fake package managers under `../fake-tools` replay each fixture's saved `all.json`
and `prod.json`. The keys below were written by hand from these files before any evidence output
was generated; `audit/cli/evidence_test.go` and `audit/internal/evidence` assert them.

| Path | What it is |
| --- | --- |
| `units/npm` | npm: production roots `a` and `b` each nest `vuln@1.0.0`; both depend on `shared@1.0.0`, a child of two roots; development root `d` (locked `dev`) pulls `devonly@1.0.0`; development root `u` is locked without `dev`, so its child `uk@1.0.0` is an unknown-scope copy. Derived entries `a`, `b`, `d` and `u` carry no advisory of their own |
| `units/pnpm` | pnpm workspace: members `apps/a` and `apps/b` share one copy of `ps@1.0.0`; the root's development dependency `pd@1.0.0` |
| `../compare/composer/record/before` | Reused: Composer at record precision; `acme/lib` (production) and `acme/devtool` (development) |
| `sources/failed` | `units/npm` with both passes exiting 2 (a rejected detector) |
| `sources/prod-rejected` | `units/npm` whose production pass exits 2 while the all pass is accepted |

## Advisories

| ID | Package | Range | Copies |
| --- | --- | --- | --- |
| `GHSA-ev01-aaaa-aaaa` (npm 2001) | `vuln` | `<1.1.0` | `node_modules/a/node_modules/vuln`, `node_modules/b/node_modules/vuln` |
| `GHSA-ev02-aaaa-aaaa` (npm 2002) | `shared` | `<2.0.0` | `node_modules/shared` |
| `GHSA-ev03-aaaa-aaaa` (npm 2003) | `shared` | `<1.5.0` | `node_modules/shared` |
| `GHSA-ev04-aaaa-aaaa` (npm 2004) | `devonly` | `<3.0.0` | `node_modules/devonly` |
| `GHSA-ev05-aaaa-aaaa` (npm 2005) | `uk` | `<1.2.0` | `node_modules/uk` |
| `GHSA-ep01-aaaa-aaaa` (pnpm 3001) | `ps` | `<2.0.0` | one copy, members `apps/a` and `apps/b` |
| `GHSA-ep02-aaaa-aaaa` (pnpm 3002) | `pd` | `<2.0.0` | one copy, root development dependency |

`uk` is locked without `dev`, so npm reports it in the production pass and its record is
`prod`, while its only route starts at a development root: the copy's scope is `unknown`.

## Answer keys

A count is written `value (covered/total)`; `null:reason` is a null value with that reason and
0 covered. Every project not excluded by `--ecosystems` is in each count's total.

### Exposure (`TestEvidenceUnits`)

| Case | Scope | `affected_copies` | `advisory_associations` | `affected_records` | `distinct_advisories` |
| --- | --- | --- | --- | --- | --- |
| `units/npm`, `--scope all` | all | 5 (1/1) | 6 (1/1) | 4 (1/1) | 5 (1/1) |
| | prod | 3 | 4 | 3 | 4 |
| | dev | 1 | 1 | 1 | 1 |
| | unknown | 1 | 1 | `null:record_scope_not_tracked` | `null:record_scope_not_tracked` |
| `units/npm`, `--scope prod` | all, dev, unknown | `null:scope_not_audited` | same | same | same |
| | prod | 3 (1/1) | 4 | 3 | 4 |
| `units/pnpm` | all | 2 (1/1) | 2 | 2 | 2 |
| | prod | 1 | 1 | 1 | 1 |
| | dev | 1 | 1 | 1 | 1 |
| | unknown | 0 | 0 | `null:record_scope_not_tracked` | `null:record_scope_not_tracked` |
| Composer `record/before` | all | `null:copies_not_computed` (0/1) | 2 (1/1) | 2 | 2 |
| | prod | `null:copies_not_computed` | 1 | 1 | 1 |
| | dev | `null:copies_not_computed` | 1 | 1 | 1 |
| | unknown | `null:copies_not_computed` | `null:record_scope_not_tracked` | `null:record_scope_not_tracked` | `null:record_scope_not_tracked` |

Associations are labelled `copy` for the npm and pnpm projects and `record` for Composer, which
also carries the limit `locations_record_precision:.`. The `--scope prod` run carries
`scope_not_audited:all`, `scope_not_audited:dev` and `scope_not_audited:unknown`.

Overlap (non-additive), all scope:

| Case | `advisories_in_both_scopes` | `records_with_several_copies` | `copies_with_several_advisories` | `copies_shared_by_members` |
| --- | --- | --- | --- | --- |
| `units/npm` | 0 | 1 (`vuln@1.0.0`) | 1 (`shared`) | 0 |
| `units/pnpm` | 0 | 0 | 0 | 1 (`ps`) |

No exposure value equals the sum of two different units.

### Native records (`TestEvidenceNativeRecords`)

| Case | `tool` | `unit` | `value` | `reason` | `reconciliation` |
| --- | --- | --- | --- | --- | --- |
| `units/npm` all pass | npm | `vulnerable_packages` | 8 | null | `{advisory_entries: 4, derived_entries: 4}` |
| `units/npm` all pass, metadata total forged to 9 | npm | `vulnerable_packages` | 9 | `native_total_mismatch` | `{4, 4}` |
| `units/pnpm` all pass | pnpm | `advisories` | 2 | `native_unit_unreconciled` | null |
| Composer | composer | null | null | `native_total_absent` | null |

### Locations (`TestEvidenceLocations`, `units/npm --scope all`)

Rows in location order; every origin is `lockfile`.

| Location | Scope | Roots (`manifest`, `name`, `range`) | Parents (`name`, `version`, `range`) | Advisories |
| --- | --- | --- | --- | --- |
| `node_modules/a/node_modules/vuln` | prod | `package.json a 1.0.0` | `a 1.0.0 ^1.0.0` | ev01 |
| `node_modules/b/node_modules/vuln` | prod | `package.json b 1.0.0` | `b 1.0.0 1.0.0` | ev01 |
| `node_modules/devonly` | dev | `package.json d 1.0.0` | `d 1.0.0 ^1.0.0` | ev04 |
| `node_modules/shared` | prod | `package.json a 1.0.0`, `package.json b 1.0.0` | `a 1.0.0 ^1.0.0`, `b 1.0.0 ~1.0.0` | ev02, ev03 |
| `node_modules/uk` | unknown | `package.json u 1.0.0` | `u 1.0.0 ^1.0.0` | ev05 |

A copy whose affected claim comes only from the native report (`unmatched_advisory`) has origin
`native_report`. Roots and parents are capped at five with their totals.

### Source states (`TestEvidenceSourceStates`)

Detector rows, `units/npm` and the `sources/` variants (offline, so every requested enrichment
source is `missing_input` with `skipped_offline` and `enable_source`):

| Case | Row | `state` | `reason` | `next_step` | Counts |
| --- | --- | --- | --- | --- | --- |
| `units/npm` | `.` all, `.` prod | `matches` | null | null | measured |
| `sources/failed` | `.` all, `.` prod | `failed` | `exit_code` | `rerun_source` | every count `null:detector_not_complete` (0/1), `complete: false` |
| `sources/prod-rejected` | `.` all | `partial` | `production_pass_not_accepted` | `rerun_source` | `null:detector_not_complete` |
| | `.` prod | `failed` | `exit_code` | `rerun_source` | |
| `../compare/npm/base` | `.` all, `.` prod | `matches` | null | null | two rows with the same `response_sha256` |
| `npm` not on `PATH` | `.` all, `.` prod | `missing_input` | `tool_unavailable` | `install_tool` | `null:detector_not_complete` |

Every pinned failure-text prefix maps as the table in `audit/internal/evidence/states.go` and its
test state; unmapped text is `failed` with `unclassified_failure`.

### Feed identity and acquisition (`TestEvidenceFeedIdentity`)

| Case | Row | `feed.snapshot` | `snapshot_reason` | `acquired` | `response_sha256` |
| --- | --- | --- | --- | --- | --- |
| `units/npm` | detector | null | `live_source` | `to` = `generated_at`, `upper_bound_bundle_written` | pass digest, `pass` |
| `../compare/npm/base` with a frozen fixture capture | detector | the observed fixture digest | null | same | pass digest |
| KEV entries with `catalog_version` `2026.11.01` | `kev` | `2026.11.01` | null | | null, gap `response_not_captured` |
| NVD details modified `2026-10-01T00:00:00Z` and `2026-11-02T00:00:00Z` | `nvd` | `2026-11-02T00:00:00Z` | null | | null |
| OSV fetched | `osv` | null | `live_source` | | null |
| OSV answered from the cache, oldest hit 3600 s | `osv` | | | `from` 1 hour before `to`, `cache_window` | |
| External mode | detector | | | null, gap `supplied_output` | |
