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
| `disagreements` | An npm lock and its audited findings project, one package per disagreement reason (read directly, no tool run) |
| `graph/npm`, `graph/pnpm` | Locks whose declarations exercise each lock-consistency result and unchecked class (read directly) |
| `member-lock` | npm workspace root that declares one member, `apps/legacy`, which keeps its own `package-lock.json`; that lock predates the member's addition of `late` |
| `member-lock-relocked` | Overlay: `apps/legacy`'s lock regenerated after `late` was added (another digest) |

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
| `GHSA-em01-aaaa-aaaa` (npm 4101) | `rootdep` | `<1.1.0` | `member-lock`: `node_modules/rootdep` |
| `GHSA-em02-aaaa-aaaa` (npm 4102) | `memberdep` | `<1.1.0` | `member-lock`: `node_modules/memberdep` in the root lock and in the member lock |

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

### Disagreements (`TestEvidenceDisagreements`, `disagreements/`)

`disagreements/` is one npm project at the root: `package-lock.json` locks each package below at
`node_modules/<name>`, version `1.0.0`, as a production root, and `project.json` holds its audited
findings project. The npm detector also reports `npm-advisory:4001` at `node_modules/conflict`.
The run enriched advisory details with `osv` and `nvd`. Every detector range is `<2.0.0` except
`conflict`'s `<1.0.0`.

| Package | Advisories | Saved source evidence |
| --- | --- | --- |
| `conflict` | `GHSA-dg01-aaaa-aaaa` (npm 4001) | detector range `<1.0.0`, reported at the location |
| `unordered` | `GHSA-dg02-aaaa-aaaa` | OSV range `introduced 2.0.0, fixed 1.0.0` |
| `badbound` | `GHSA-dg03-aaaa-aaaa` | OSV range `introduced 0, fixed release-2` |
| `absent` | `GHSA-dg04-aaaa-aaaa` | OSV lookup `not_found` |
| `twoids` | `GHSA-dg05-aaaa-aaaa` (alias `CVE-2026-0051`), `CVE-2026-0050`, `CVE-2026-0051` | none relating `CVE-2026-0050` |
| `fixes` | `GHSA-dg06-aaaa-aaaa` (`CVE-2026-0006`) | OSV `introduced 0, fixed 1.2.0`; NVD fixed release `1.3.0` |
| `eq` | `GHSA-dg07-aaaa-aaaa` | OSV `introduced 2.0.0, fixed 3.0.0` |

Copies (status and reason, unchanged by the range classifier): `conflict` is `unknown`
`advisory_conflict`; every other copy is `affected` with no reason.

Rows, each `state: open`, claims sorted by source then advisory. A claim is `source advisory range range_state claim`; `-` is a null
range. `eq` is the equal-totals case: the detector and OSV each state one affected interval, on
different versions, so the row stands and no agreement fact is written.

| Tuple | Reason | Claims | `alias_basis` | `next_step` |
| --- | --- | --- | --- | --- |
| `conflict@1.0.0`, its copy | `range_excludes_reported_version` | `detector GHSA-dg01 - absent affected`; `detector GHSA-dg01 <1.0.0 valid not_affected` | `same_advisory` | `source_reconciliation` |
| `unordered@1.0.0` | `range_invalid_interval` | `detector GHSA-dg02 <2.0.0 valid affected`; `osv GHSA-dg02 introduced:2.0.0 fixed:1.0.0 invalid_interval unknown` | `same_id` | `supported_advisory_range` |
| `badbound@1.0.0` | `range_unsupported_syntax` | `detector GHSA-dg03 <2.0.0 valid affected`; `osv GHSA-dg03 introduced:0 fixed:release-2 unsupported_syntax unknown` | `same_id` | `supported_advisory_range` |
| `absent@1.0.0` | `advisory_absent_from_source` | `detector GHSA-dg04 <2.0.0 valid affected`; `osv GHSA-dg04 - absent unknown` | `same_id` | `source_reconciliation` |
| `twoids@1.0.0` | `alias_unlinked` | `detector CVE-2026-0050 <2.0.0 valid affected`; `detector GHSA-dg05 <2.0.0 valid affected` | `none` | `alias_evidence` |
| `fixes@1.0.0` | `fix_version_disagrees` | `nvd CVE-2026-0006 <1.3.0 valid affected`; `osv GHSA-dg06 introduced:0 fixed:1.2.0 valid affected` | `same_id` | `source_reconciliation` |
| `eq@1.0.0` | `range_excludes_reported_version` | `detector GHSA-dg07 <2.0.0 valid affected`; `osv GHSA-dg07 introduced:2.0.0 fixed:3.0.0 valid not_affected` | `same_id` | `source_reconciliation` |

`CVE-2026-0050` and `CVE-2026-0051` share a namespace, and `GHSA-dg05` names `CVE-2026-0051` as
an alias, so neither pair is unlinked. The limits hold no `osv_ranges_absent`.

Without advisory details (the same project, enrichment removed, not enriched): the limit
`osv_ranges_absent`, no claim from `osv` or `nvd`, and only the `conflict` row and two `twoids`
`alias_unlinked` rows, since without the captured alias `GHSA-dg05` no longer names
`CVE-2026-0051`.

### Lock consistency (`TestEvidenceGraphConsistency`, `graph/`)

`graph/npm/package-lock.json` (root manifest declarations, each locked at `node_modules/<name>`
unless stated) with the override `ov` captured from the manifest:

| Declaration | Lock | Result |
| --- | --- | --- |
| `low ^2.0.0` | `1.0.0` | inconsistent `range_unsatisfied`, from `package.json`, resolved `1.0.0` |
| `missing ^1.0.0` | no entry | inconsistent `declared_not_locked`, from `package.json`, resolved null |
| `ok ^1.0.0` | `1.0.0` | consistent, counted nowhere |
| `ov ^1.0.0` | `3.0.0`, overridden | unchecked `override` |
| `al npm:real@^1.0.0` | `real 1.0.0` | unchecked `alias_spec` |
| `loc file:../loc` | a link | unchecked `local_spec` |
| `g github:owner/g` | `1.0.0` from git | unchecked `vcs_or_tarball_spec` |
| `bp ^1.0.0` → `bc ^2.0.0` | `bc 1.0.0` bundled in `bp` | `bp` consistent; `bc` unchecked `bundled` |
| `pp ^1.0.0` → optional peer `opt ^1.0.0` | `opt` absent | `pp` consistent; `opt` unchecked `excluded` |
| `tag latest` | `1.0.0` | unchecked `unparseable_range` |

`graph/pnpm/pnpm-lock.yaml`, importer `.` (the lock's own `overrides` pin `pov`):

| Declaration | Lock | Result |
| --- | --- | --- |
| `plow ^2.0.0` | `1.0.0` | inconsistent `range_unsatisfied` |
| `pmiss ^1.0.0` | `1.0.0` without a snapshot | inconsistent `declared_not_locked` |
| `pov ^1.0.0` | `3.0.0`, overridden | unchecked `override` |
| `pw workspace:^1.0.0` | `link:packages/pw` | unchecked `local_spec` |

Totals over both projects: inconsistent 4; unchecked `override` 2, `alias_spec` 1, `local_spec`
2, `vcs_or_tarball_spec` 1, `bundled` 1, `excluded` 1, `unparseable_range` 1. Gaps are the copy
graph's edge reasons: npm `optional_peer_absent` is excluded, so the gaps are npm
`unresolved_dependency` 2 (`missing`, `loc`), `unavailable_range` 1 (`g`) and pnpm
`missing_snapshot` 1. Evidence needs: `graph_validation`, `hosted_checks`, `installation`,
`installed_inventory` and `tests`, each `not_observed_by_audit`, owner `framework`;
`deployment_context` only with an excluded lock.

### Legacy bundles (`TestEvidenceLegacyBundles`)

| Bundle | Result |
| --- | --- |
| `../recommendations/legacy08` (old layout, raw only) | builds; schema-valid; no `legacy_bundle` limit (it has `raw/run.json`, its lock and declarations) |
| the old-layout fixture bundle without `raw/` | builds; limit `legacy_bundle:raw/run.json`; empty graph section; all five needs |

### Member lock (`TestEvidenceMemberLock`, `member-lock`)

The root lock resolves the member, `memberdep 1.0.0` and `late 2.0.0`; the member's own lock
locks `memberdep 1.0.0` only, because it predates `late ^2.0.0` in `apps/legacy/package.json`.

| Case | Result |
| --- | --- |
| Owner `raw/run.json` | `excluded_locks`: owner `.`, member `apps/legacy`, path `apps/legacy/package-lock.json`, the file's size and SHA-256, `declared_not_locked` [`late`]; no `manifest_drift` (the root lock covers both manifests) |
| Owner evidence | the same lock beside the totals, `reason` `member_lock_not_audited`, `deployment_gap` `open`, `next_step` `audit_member_separately`; limit `excluded_lock:.:apps/legacy`; `complete: false`; needs add `deployment_context` |
| Owner counts, all scope | `affected_copies` 2 (1/1), `advisory_associations` 2, `affected_records` 2, `distinct_advisories` 2; prod the same; dev 0; identical with the member lock removed |
| Member audited alone (target `legacy`) | `raw/run.json` project `.` `manifest_drift` [`package.json late ^2.0.0`]; graph `inconsistent_edges` `. package.json late ^2.0.0` `declared_not_locked`; all scope 1 copy (`memberdep`) |
| `--link` the member bundle | `linked`, `side_id` the member bundle's comparison side ID, `project` `.`, `context_reason` `context_not_captured`, the member's own all scope count 1 copy, its `declared_not_locked` edge; the owner's counts unchanged |
| `--link` the member bundle with the `npm` comparison context | `linked`, `installation_context` resolver `npm 12.2.0`, runtime `node 24 linux-x64`, project roots `.` |
| `--link` a member bundle of `member-lock-relocked` | `stale_digest`, `recovery` `reaudit_member_at_this_lock`, no counts |
| `--link` a tampered bundle | exit 3, nothing printed to standard output |

Every observation has `deployment_gap` `open` with `deployment_gap_reason`
`context_unverified_by_audit`. A bundle without an excluded lock or drift has neither key in its
`raw/run.json`.
