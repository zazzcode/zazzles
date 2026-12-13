# Audit 19A — Schedule provenance, status rules and replay identity

Size: medium. Depends on nothing.

## 0. Capability

One versioned snapshot for Node.js, Python and PHP is generated offline from committed, pinned
upstream files. It records each line's release, prerelease and end dates, with precision and a
provisional flag, plus each source's identity. A test regenerates and validates it. Status and
the recommended line follow one boundary rule. A bundle saves the snapshot it used inline in
`raw/run.json`, and every replay path reads it: the baseline, the digest line listing, the Python line listing
and `NodeEvidence`.

## 1. Required reading

- Plan decisions 3, 4, 5, 7, 8, 10, 13, 14, 15, 16; owner spec §3; Part 3.
- `audit/internal/freshness/{runtime_schedule,runtime}.go` and the schedule files;
  `audit/cli/{recommendation_runtime,digest_output,manifest,ingest,candidate_evidence,enrich,freshness,output}.go`;
  `audit/internal/digest/{input,targets}.go`; `audit/internal/schema/schema.go`.
- Precedents: `audit/internal/platform/image_lifecycle.go` (table digest); package-variable test
  hooks in `audit/cli` (`userCacheDir`, `projectionLookupAllowance`); the TOML parser
  `github.com/pelletier/go-toml/v2`.

## 2. Invariants

1. Loading, validation and status read no clock and use no network.
2. The statuses are closed: `supported`, `ending`, `eol`, `unknown`, each with reasons.
3. A bundle with a saved snapshot replays with it. A bundle without one uses the canonical legacy
   snapshot and carries `schedule_assumed:legacy-2026-12-07`.
4. **Named byte changes.**
   - `remediation.json` `candidates[].runtime` gains `schedule_id`, `schedule_sha256`,
     `schedule_retrieved` (omitted for legacy), `current_end_precision`,
     `recommended_end_precision` and `limits`. Python ends change: 3.8 to 2024-10-07, 3.10 to
     2026-10-01, `YYYY-MM` for scheduled ends. Node 23 keeps 2024-10-16, as in the pinned file.
     Evaluator 10 → 11, which also changes every `evaluator` that `audit query` prints.
   - `findings.json` changes only through `remediation.sha256`, the digest of the changed
     companion.
   - When a baseline is evaluated, `raw/run.json` gains the inline object `runtime_schedules`
     `{sha256, snapshot}`: the snapshot object and the SHA-256 of its canonical bytes. No raw
     file is added (plan decision 16).
   - Digest `runtime_status` changes for unbound runtimes, because `everyLine` sees released
     lines only, Python 1.6 to 3.7 are listed, and Python lines are intervals (§4.6). For
     example, `runtime/python-unbound` moves from `met_by_current` to `needs_recommended`.
     `digest.md` and `dependencies.jsonl` change only for such rows and Python end dates.
   - Goldens: `audit/testdata/recommendations/bundle/**`, regenerated after the current copy is
     frozen as `audit/testdata/recommendations/legacy10/`;
     `audit/testdata/query/two-controllers/{summary,summary-units,release}.{jsonl,table}` (the
     evaluator only); `audit/testdata/compare/golden/*.jsonl` in side and comparison IDs only,
     checked by `TestCompareGoldensModuloSideIDs` against `pre19/` copies written from the
     slice base (19B §4.5, moved forward into this slice).
   - Unchanged: maintenance rows (`NodeEvidence` takes the legacy snapshot until 19C).
     `evidence.json` changes only through `remediation_sha256`.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/freshness/testdata/schedule-sources/{python-releases.toml,pep-0790.rst,node-schedule-facts.json,php-facts.json,sources.json}` | New | Public-domain Python files, Node and PHP fact transcriptions, identity manifest (§4.2, decision 13) |
| `audit/internal/freshness/runtime-schedules.json` | New | Generated snapshot (Part 3) |
| `audit/internal/freshness/legacy-2026-12-07.json` | New | Canonical v1 form of the shipped tables (§4.5) |
| `audit/internal/freshness/{node,php,python}-schedule.json` | Moved to `audit/internal/freshness/testdata/legacy-source/` | Inputs to the legacy conversion test |
| `audit/internal/freshness/runtime_schedule.go`, new `runtime_snapshot.go`, `runtime_snapshot_generate.go`, tests | Modified, new | `Snapshot` and its rules, generator, validator |
| `audit/internal/freshness/runtime.go` | Modified | `NodeEvidence(project, now, snapshot)` |
| `audit/internal/model/python_version.go` and test | Modified | `PythonSpecifierOnLine` (single specifiers and comma sets; 19D extends it) |
| `audit/cli/recommendation_runtime.go` (including `newestPythonMinor`), `digest_output.go`, `freshness.go`, new `runtime_schedules.go` | Modified, new | `var embeddedSnapshot = freshness.Embedded`; bundle snapshot selection; capture, bind, restore, validate; `NodeEvidence` called with `freshness.Legacy()`; bounded inline read |
| `audit/internal/digest/{input,targets}.go` | Modified | `RuntimeLines` from the bundle snapshot, released lines only; Python lines by interval |
| `audit/cli/{manifest,ingest,candidate_evidence,enrich,recommendation_inputs}.go`, `cli_test.go` | Modified | Manifest field, validation, reevaluate, rule B1, evaluator 11, harness hook |
| `audit/internal/facts/candidate_types.go`, `audit/internal/model/remediation.go`, `audit/cli/recommendation_report.go` | Modified | Baseline fields |
| `audit/schema/zazzles.audit.{run,remediation}.v1.schema.json`, new `zazzles.audit.runtime-schedules.v1.schema.json`, `audit/internal/schema/{schema,bundle}.go`, `docs/audit/schema/` mirrors | Modified, new | Schemas; `CheckBundle` validates the inline snapshot with `raw/run.json` |
| `audit/internal/digest/review_test.go`, `audit/cli/{compare_sideid_test,runtime_schedules_test}.go`, `audit/testdata/compare/golden/pre19/*.normalized.jsonl` | Modified, new | Python interval rule; side-ID control; replay, swap, legacy and rule B1 tests |
| `audit/testdata/runtime/schedules/{valid,replacement,harness,invalid-*}.json`, `audit/testdata/runtime/python-unbound/**`, `audit/testdata/recommendations/legacy10/**` | New | Synthetic, replacement and harness snapshots; Python replay fixture; frozen evaluator-10 bundle |
| `docs/audit/{rules,findings-schema}.md`, `docs/contributing.md` | Modified | Rules, fields, refresh procedure |

Out of scope: declaration discovery, `findings.json`, maintenance rows, and rendering beyond date
text.

## 4. Contract

### 4.1 Snapshot (`zazzles.audit.runtime-schedules/v1`)

Compact canonical JSON: keys in the order shown, runtimes in the order `node`, `python`, `php`,
lines sorted by version key.

```json
{"schema": "zazzles.audit.runtime-schedules/v1", "id": "runtime-schedules-2026-12-12",
 "retrieved": "2026-12-12",
 "runtimes": [{"runtime": "python", "boundary": "end_is_first_unsupported_day",
   "interpretation": "python-releases.toml end-of-life is the first unsupported day, 00:00 UTC; a scheduled YYYY-MM-01 value states the month only",
   "sources": [{"url": "https://github.com/python/peps/blob/8cc5cd3069e7ee7c709a993379d3b46e941f830a/release_management/python-releases.toml",
                "revision": "8cc5cd3069e7ee7c709a993379d3b46e941f830a",
                "sha256": "7cde08a6…", "retrieved": "2026-12-12"}],
   "lines": [{"line": "3.11", "release": "2022-10-24", "prerelease_start": "2021-10-05",
              "active_end": "2024-04-24", "security_end": "2027-10", "provisional": false}]}]}
```

- **`boundary`** is `end_is_first_unsupported_day` for every runtime; the validator rejects any
  other value. It stays as provenance.
- **`interpretation`**: Node `schedule.json end is the first unsupported day, 00:00 UTC`;
  Python as above; PHP `branches.inc get_branch_support_state returns eol when now >= security
  at midnight; security is the first unsupported day, 00:00 UTC`.
- **Precision** is the value's shape (`YYYY-MM-DD` day, `YYYY-MM` month) for `active_end` and
  `security_end`. `release` and `prerelease_start` are days.
- **`release`** (for Node, the Current start) is required. `prerelease_start` is the first alpha.
  `provisional` marks a line whose release is scheduled. `active_end` is null when the source
  publishes none.
- **Each source** has `url`, `revision` (a commit, or null for a page), `sha256` (of the pinned
  file, or of the committed transcription for a page) and `retrieved`.

### 4.2 Pinned sources and the generator

`testdata/schedule-sources/sources.json` lists each file's repository, path, commit, committer
date, SHA-256, byte count, URL, license and retrieval date (Part 3). `php-facts.json` transcribes
the php.net page table for 7.4 to 8.6 (release, active end, security end, and the page each
value came from); its 7.4, 8.0 and 8.1 releases are the shipped starts.

`GenerateSnapshot(sources fs.FS) ([]byte, error)`:

- **Node** (`node-schedule-facts.json`, a transcription of `schedule.json`): key `vN` → line `N` (`v0.8` → `0.8`); `release` = `start`,
  `prerelease_start` = `alpha`, `active_end` = `maintenance`, `security_end` = `end`;
  `provisional` when `start` is after the commit date (2026-10-31).
- **Python** (`[metadata."X.Y"]`): `release` = `first-release`; `prerelease_start` = the first
  `[[release."X.Y"]]` stage containing `alpha`, else null; `active_end` = `end-of-bugfix`;
  `security_end` = `end-of-life`. A value is `YYYY-MM` when its phase has not ended by the line's
  `status` and its day is `01` (`end-of-life` under any status but `end-of-life`; `end-of-bugfix`
  under `feature`, `prerelease` or `bugfix`). `provisional` for status `feature` or
  `prerelease`. `pep-0790.rst` must contain `3.15.0 final: <weekday>, <3.15 first-release>`.
- **PHP** (`php-facts.json`: the page table plus the transcribed `$BRANCHES` overrides): apply `get_branch_security_eol_date` (before 8.1 release + 3 years; from 8.1 December
  31 of release + 4 years) and `get_branch_bug_eol_date` (release + 2 years, December 31 from
  8.2), an override winning. Every computed value must equal the transcription, and the `8.4`
  `date` override must equal the 8.4 release. Every override's `security` must precede the 7.4
  `security_end`, which supports `older_than_oldest_listed_eol`. `provisional` when the release
  is after the page `retrieved`.
- **Identity**: every committed file's SHA-256 and byte count must equal `sources.json`; a mismatch
  fails with the file name. Verbatim Python files also match the corresponding upstream digest
  and size. Node transcription keys must be unique. The optional `AUDIT_SCHEDULE_SOURCES`
  test checks the separate Node and PHP upstream identities.

`TestRuntimeSnapshotGenerated` asserts byte equality with `runtime-schedules.json`; `-update`
rewrites it. Refresh procedure (`docs/contributing.md`): replace the pinned files from new
commits, update `sources.json` and `php-facts.json`, bump `id` and `retrieved`, run with
`-update`, review the diff.

### 4.3 Validation

Stable error codes for: unknown schema or boundary; missing source identity; unsorted or
duplicate lines; a gap (a missing minor between a major's lowest and highest listed minor for
Python and PHP; a missing major from 4 to the newest for Node, `0.x` exempt); `release`,
`active_end` or `prerelease_start` out of order; a malformed date shape; null `retrieved` outside
a `legacy-` id; non-canonical bytes (`Canonical(LoadSnapshot(b)) != b`). No clock is read.
The implementation adds `schedule_malformed_line`, `schedule_unknown_runtime` and
`schedule_too_large` (over 1 MiB), and requires `security_end` on every line.

### 4.4 Status at instant `at` (UTC)

| Step | Rule |
| --- | --- |
| Unsupported instants | Day `D`: earliest = latest = D 00:00. Month `YYYY-MM`: earliest = the 1st 00:00, latest = the next month's 1st 00:00. |
| `unknown` | `unparsable_version`; `line_not_in_schedule` (a gap the source omits); `line_newer_than_schedule`; `line_older_than_schedule` (below the oldest listed line while that line is not yet `eol`); `line_prerelease` (`prerelease_start` ≤ `at` < `release`); `line_not_released` (`at` < `release`, no prerelease phase) |
| `eol` | `at` ≥ latest; or `older_than_oldest_listed_eol` (below the oldest listed line, which is `eol` at `at`) |
| `ending` | `at` ≥ earliest (`end_month_precision`), or earliest < `at`.AddDate(1,0,0) |
| `supported` | Otherwise |

A `provisional` line adds reason `provisional_date` to any status.

Recommended line: the oldest line with `release` ≤ `at` whose earliest unsupported instant is ≥
`at` + 12 months, never below the floor line; else `no_line_with_twelve_months`.

### 4.5 Legacy snapshot

`legacy-2026-12-07.json` is the v1 document from a fixed conversion of the three shipped files:
day values, null `retrieved` and `prerelease_start`, the shipped URLs, Node `revision`
`c3e8696312969c95643cb52f05f124c161db87b2`, and for PHP and Python the `sha256` of the shipped
file bytes. Its identity is the SHA-256 of the committed bytes. A test re-runs the conversion
from `testdata/legacy-source/` and asserts byte equality and the digest.

### 4.6 Bundle identity and the four call sites

- `audit/cli` declares `var embeddedSnapshot = freshness.Embedded`; the test harness replaces it.
- A run, an external ingest or a fresh candidate evaluation that evaluated a runtime baseline
  writes `runtime_schedules` `{sha256, snapshot}` into `raw/run.json` (plan decision 16). The
  digest covers the snapshot's canonical bytes, so an indented `run.json` keeps its identity.
- Replay and enrich bound the containing `raw/run.json` to 16 MiB before decoding. The inline
  snapshot follows its schema and has at most 1 MiB of canonical bytes. Its digest must match
  `sha256`. Every runtime baseline must match the saved schedule ID, digest and any recorded
  retrieval date. A malformed companion or identity mismatch exits 3.
- Query uses the same checks for stored and rebuilt dependency records and during bundle
  validation, including bundles with no findings file.
- The baseline, `digestInput`, `newestPythonMinor` and `NodeEvidence` take the bundle snapshot:
  the saved one; else the legacy one for a pre-19 bundle under `--reevaluate`; else
  `embeddedSnapshot()` for a fresh assessment. `NodeEvidence` receives `freshness.Legacy()`
  until 19C.
- Digest `everyLine` uses only lines released at the assessment time (decision 15). For Python
  it asks `model.PythonSpecifierOnLine(requirement, line)` whether the requirement admits the
  whole line; Node and PHP keep `lineVersion` (`.0`). For the recommended Python line:
  `all` or `some` → `needs_recommended`, `none` → `exceeds_recommended`, `unknown` → `unknown`.
- Gap: no digest row reaches the Python rule today. Copies, and so dependency rows, are computed
  only for npm and pnpm, and PyPI release engines are keyed `python_full_version`, not `python`.
  The rule is unit-tested (`TestUnboundPythonRuntimeLines`) and becomes reachable once Python
  copies exist; no key mapping is added before then.

### 4.7 Rule B1: `enrich` of a raw bundle

`newCandidateEvidence` takes a new fetch time (`audit/cli/enrich.go:172`), so the companion
records its own `candidate_assessed_at`. The baseline uses the saved snapshot when there is one,
else `embeddedSnapshot()`, which it then writes into `raw/run.json`. Lifecycle (19B) keeps its saved
`assessed_at`. 19F shows both times.

### 4.8 Test clock

`fixedTime` (2026-11-29) precedes `retrieved` (2026-12-12). The `audit/cli` harness installs
`audit/testdata/runtime/schedules/harness.json`, which may differ from the embedded snapshot only
in the top-level `id` (`runtime-schedules-harness`) and the top-level `retrieved` (`2026-11-29`).
`TestHarnessSnapshotMatchesEmbedded` asserts every other byte is equal. Goldens carry the harness
identity; real-snapshot tests use a clock on or after 2026-12-12.

## 5. Acceptance criteria

1. **Generation and validation.** `TestRuntimeSnapshotGenerated` passes, and a changed byte in
   any pinned file fails with its name. The real, harness and legacy snapshots validate and are
   canonical. Each §4.3 rejection has one table row on a synthetic file. Tests:
   `TestRuntimeSnapshotGenerated`, `TestRuntimeScheduleValidate`.
2. **Boundaries.** On `audit/testdata/runtime/schedules/valid.json`:

   | Line end | Instant | Status and reason |
   | --- | --- | --- |
   | Day 2027-04-30 | 2027-04-29T23:59Z / 2027-04-30T00:00Z | `ending` / `eol` |
   | Month `2027-10` | 2027-09-30 / 2027-10-15 / 2027-11-01T00:00Z | `ending` / `ending`+`end_month_precision` / `eol` |
   | Month `2028-10` | 2027-10-01T00:00Z / 2027-10-01T00:00:01Z | `supported` / `ending` |
   | Day 2029-03-01 | 2028-02-29T00:00Z / 2028-02-29T00:00:01Z | `supported` / `ending` |
   | Day 2029-02-28 | 2028-02-29T00:00Z | `ending` |

   On 2028-02-29, `AddDate(1,0,0)` normalizes to 2029-03-01T00:00Z. Prerelease, unreleased,
   newer, gap, unparsable and below-oldest (oldest line `eol` and not `eol`) cases give their
   reasons. Test: `TestRuntimeLifecycleBoundaries`.
3. **Staleness.** 90 days after `retrieved`: no limit; 91: `schedule_stale:<runtime>`; before
   `retrieved`: `schedule_future`; `schedule_age_days` always reported. Test:
   `TestRuntimeScheduleAge`.
4. **Recommendation.** Earliest instant for month precision; never below the floor; prerelease
   and unreleased lines never recommended; `no_line_with_twelve_months`. Test:
   `TestRecommendedRuntimePrecision`.
5. **Real snapshot (A1, A7).** Every Part 3 row is present. At 2026-12-12T00:00Z:

   | Runtime | `eol` | `ending` | `supported` | `unknown` |
   | --- | --- | --- | --- | --- |
   | Node | 0.6 (`older_than_oldest_listed_eol`), 16, 20, 25 | 22 | 24, 26 | 27 (`line_prerelease`) |
   | Python | 2.7, 3.7, 3.10 | 3.11 | 3.12, 3.15 | 3.16 (`line_prerelease`, `provisional_date`) |
   | PHP | 5.6 and 7.3 (`older_than_oldest_listed_eol`), 8.1 | 8.2 | 8.3, 8.6 | — |

   Recommended: Node `24.x`, Python `3.12.x`, PHP `8.3.x`. At 2026-12-31T00:00Z PHP 8.2 is
   `eol` and 8.3 `supported`; one second later 8.3 is `ending` and the recommendation is
   `8.4.x`. Test: `TestRuntimeScheduleSnapshotLines`.
6. **Replay identity (A8).** Captured with `--remediation-facts` at T1: `vuln-symfony` (PHP) and
   `audit/testdata/runtime/python-unbound` (a uv project without `requires-python`, a candidate
   requiring `>=3.8`; no digest row, see the §4.6 gap).
   `replacement.json` equals the real snapshot except `id` `runtime-schedules-replacement`,
   Python 3.12 `security_end` `2027-06` and PHP 8.3 `security_end` `2027-06-01`. With
   `embeddedSnapshot` set to it and the clock at T2, `ingest --raw` reproduces `remediation.json`,
   `digest.md` (apart from its `generated` time, the replay's clock) and `dependencies.jsonl`,
   and preserves the canonical snapshot bytes and digest in the replay manifest. A
   fresh run at T2 differs in `schedule_id`, the recommended line (Python `3.13.x`, PHP `8.4.x`)
   and that line's end; a tampered inline snapshot exits 3. Test:
   `TestRuntimeScheduleReplayIdentity`.
7. **Swapped companion or snapshot.** A valid different inline snapshot with its digest
   rewritten, or a companion whose `schedule_sha256` differs from the saved snapshot, exits 3.
   Test:
   `TestRuntimeScheduleSwappedCompanionRejected`, `TestQueryChecksSavedScheduleOnEveryRead`,
   `TestRuntimeBaselineScheduleIdentity`, `TestReplayChecksCompleteScheduleShape` and
   `TestRuntimeReplayManifestSize`.
8. **Legacy, enrich and offline.** `legacy10` validates in legacy mode; `ingest --raw
   --reevaluate` uses `legacy-2026-12-07` with its limit and no `schedule_retrieved`; the legacy
   conversion test passes; legacy `Status` equals the shipped `RuntimeLine` on a date grid; rule
   B1 holds for the baseline; refusing transports throughout; maintenance rows equal the slice
   base. Tests: `TestRuntimeScheduleLegacyBundle`, `TestLegacySnapshotMatchesShippedRules`,
   `TestEnrichRawLifecycleReplay` (baseline part), and the existing `TestBuildBaselineMovePolicy`,
   `TestRuntimeScheduleStatusAndRecommendation` and `TestNodeLifecycle` pinned to `Legacy()`.

## 6. Test strategy and TDD entry

Boundary and validation tables use synthetic snapshots, so live dates never decide a boundary.
One generator test pins the sources, one real-snapshot test pins Part 3, and there is one replay
test per runtime family that reads schedules. First failing test:
`TestRuntimeSnapshotGenerated/node`.

1. Commit the pinned sources and `sources.json`; generator; AC 1.
2. Synthetic snapshots; `Snapshot` and its rules; legacy conversion; AC 2–5.
3. Capture, bind, the four call sites, rule B1; evaluator 11; freeze `legacy10`, regenerate;
   AC 6–8.
4. Schemas, docs, refresh procedure.

```go
package freshness

type Snapshot struct {
	Schema, ID string
	Retrieved  *string
	Runtimes   []RuntimeSchedule
	raw        []byte
}
type LineStatus struct {
	Line, Status, End, Precision string
	Reasons                      []string
}
func GenerateSnapshot(sources fs.FS) ([]byte, error)
func LoadSnapshot(data []byte) (*Snapshot, error)
func Canonical(s *Snapshot) []byte
func Embedded() *Snapshot
func Legacy() *Snapshot
func (s *Snapshot) Validate() error
func (s *Snapshot) SHA256() string
func (s *Snapshot) Status(runtime, version string, at time.Time) LineStatus
func (s *Snapshot) Recommend(runtime, floor string, at time.Time) (line, end, reason string)
func (s *Snapshot) Lines(runtime string, releasedAt time.Time) []string
func (s *Snapshot) Limits(at time.Time) []string
func NodeEvidence(project string, now time.Time, s *Snapshot) []model.RuntimeHealth
```

## 7. Halt conditions

A generated value disagrees with Part 3; a pinned file's digest disagrees with `sources.json`; a
byte change falls outside invariant 4; a golden regeneration is needed before Audit 18 is
complete (stop the commit, continue the code); a change outside `audit/` and `docs/`, including
`agent/`, is needed (plan decision 16).

## 8. Change log

### 2026-12-13 — Sharded schedule source review

- SS-7–SS-9. §4.2 verifies verbatim Python identities and rejects duplicate Node rows before
  constructing the snapshot. `TestRuntimeSnapshotGenerated` covers both refresh failures.
  `TestRuntimeLifecycleBoundaries` covers a line larger than a machine integer, which sorts
  after the known lines and stays unknown.

### 2026-12-13 — Sharded replay review

- SS-1–SS-6. §4.6 shares the limits, snapshot schema and companion identity checks across
  replay and query. ACs 6 and 7 cover the replay's written snapshot and invalid saved evidence
  with stored records, rebuilt records and absent findings.

### 2026-12-12 — Implementation findings

- Plan decision 16: the snapshot is inline in `raw/run.json` as `runtime_schedules`
  `{sha256, snapshot}`, not the bound file `raw/runtime-schedules.json`. The Agent copier
  dropped the new file, and Agent changes are out of scope. `CheckBundle` validates the inline
  snapshot with `raw/run.json`, so `audit query validate` output keeps its lines.
- AC 6: the Python digest-row assertion is dropped (§4.6 gap). The Python case asserts baseline
  identity, replay and the T2 move; the interval rule is unit-tested.
- Named goldens added in invariant 4: the `query/two-controllers` evaluator outputs, the
  `findings.json` companion digest, and compare goldens in IDs only, with the `pre19/` copies and
  `TestCompareGoldensModuloSideIDs` moved forward from 19B.
- Validator codes added: `schedule_malformed_line`, `schedule_unknown_runtime`,
  `schedule_too_large`.
- Contract gaps, decided in code: the schedule age is `Snapshot.AgeDays`, not a stored field;
  `no_line_with_twelve_months` is returned by `Recommend` with no baseline field; a baseline's
  `limits` hold only its own runtime's limits; the legacy Node `sha256` is that of the shipped
  `node-schedule.json`; `newestPythonMinor` scans every snapshot line, including unreleased
  ones; the PHP `schedule` URL stays `supported-versions.php`, and Python's becomes the pinned
  `python-releases.toml` URL.

### 2026-12-12 — Review findings

- Every reader of runtime status restores and verifies the inline snapshot as `ingest --raw`
  does: `audit query` (one read per bundle, shared by the in-memory build, copies, members,
  views and dispositions) and the `audit report` fallback to stored records. A bundle of an
  evaluator before 11 without a saved snapshot reads the legacy snapshot on every read path,
  not only under `--reevaluate`. A snapshot that fails its checks makes `query` exit 3 and
  `report` write no digest. Tests: `TestQueryReadsSavedRuntimeSchedules`,
  `TestQueryLegacyBundleReadsLegacySchedule`, `TestReportFallbackReadsSavedRuntimeSchedules`.
- The 1 MiB bound applies to the snapshot's canonical bytes (`freshness.CanonicalSnapshot`),
  not to the indented object in `run.json`. Tests: `TestCanonicalSnapshotLimit`,
  `TestRuntimeScheduleSizeIsCanonical`.
- Validator code added: `schedule_missing_runtime`, when any of `node`, `python` or `php` is
  absent; the synthetic fixtures gain a PHP runtime. `TestRuntimeScheduleValidate` has rows for
  `schedule_malformed_line`, `schedule_unknown_runtime`, `schedule_too_large` and
  `schedule_missing_runtime`.
- Added tests: the inline snapshot's schema check in `CheckBundle`
  (`TestCheckBundleInlineRuntimeSchedules`); an evaluator-11 bundle without its snapshot
  (`TestRuntimeScheduleDeletedSnapshotRejected`); enrich's own `candidate_assessed_at`
  (`TestEnrichRawLifecycleReplay`).
- Symbols only the package uses are unexported; the refresh procedure in
  `docs/contributing.md` covers `replacement.json` and the tests pinned to the retrieval date.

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

A slice is done when its ACs are recorded, its golden diffs are logged, the gates are green and
the docs are updated.

## Appendix — schedule sources and derived data

### Pinned source identities

The lead pinned these via `gh api`. Copies are in `.zazz/ephemeral/audit-19-sources/`, and the
planner re-checked their SHA-256s on 2026-12-12. 19A commits the two Python files and transcribes
the Node and PHP files (decision 13).

| File | Repository and path | Commit (committer date) | SHA-256 | Bytes | License (`sources.json`) |
| --- | --- | --- | --- | --- | --- |
| `schedule.json` | `nodejs/Release` `schedule.json` | `c3e8696312969c95643cb52f05f124c161db87b2` (2026-10-31) | `50fe35a4df02398f741fdffbc666aceca323fcdb7f46d05af93145bf610d0049` | 3,254 | No license file in repository: transcribe facts only |
| `python-releases.toml` | `python/peps` `release_management/python-releases.toml` | `8cc5cd3069e7ee7c709a993379d3b46e941f830a` (2026-12-08) | `7cde08a6073c8d59248d6f033a7a696b703b73c0187eda4157506346af486603` | 67,848 | Public domain or CC0-1.0 (file header) |
| `pep-0790.rst` | `python/peps` `peps/pep-0790.rst` | same commit | `927cf18f20d0b11654f8f9d8cadc06f2e72986d15f135448ca4b02882702f1e4` | 2,726 | PEP copyright section (public domain) |
| `branches.inc` | `php/web-php` `include/branches.inc` | `44c91c2ef04f9767d13e56531ec05448c7754b6d` (2025-06-10) | `33ab86e7c396ba8d036b04af288d495aa9d8d6c89796d67d4500b6e04cdf3f35` | 13,631 | No license file in repository: transcribe facts only |
| `php-facts.json` | Transcription of `https://www.php.net/supported-versions.php` and `https://www.php.net/eol.php`, retrieved 2026-12-12 | — | computed at commit | — | Facts only |

The php.net pages are not hashed, because they embed the current date.

### Node.js (from `schedule.json`)

Day precision.

| Line | Release | Prerelease (`alpha`) | Active end (`maintenance`) | Security end (`end`) |
| --- | --- | --- | --- | --- |
| 0.8 | 2012-06-25 | — | null | 2014-07-31 |
| 0.10 | 2013-03-11 | — | null | 2016-10-31 |
| 0.12 | 2015-02-06 | — | null | 2016-12-31 |
| 4 | 2015-09-08 | — | 2017-04-01 | 2018-04-30 |
| 5 | 2015-10-29 | — | 2016-04-30 | 2016-06-30 |
| 6 | 2016-04-26 | — | 2018-04-30 | 2019-04-30 |
| 7 | 2016-10-25 | — | 2017-04-30 | 2017-06-30 |
| 8 | 2017-05-30 | — | 2019-01-01 | 2019-12-31 |
| 9 | 2017-10-01 | — | 2018-04-01 | 2018-06-30 |
| 10 | 2018-04-24 | — | 2020-05-19 | 2021-04-30 |
| 11 | 2018-10-23 | — | 2019-04-22 | 2019-06-01 |
| 12 | 2019-04-23 | — | 2020-11-30 | 2022-04-30 |
| 13 | 2019-10-22 | — | 2020-04-01 | 2020-06-01 |
| 14 | 2020-04-21 | — | 2021-10-19 | 2023-04-30 |
| 15 | 2020-10-20 | — | 2021-04-01 | 2021-06-01 |
| 16 | 2021-04-20 | — | 2022-10-18 | 2023-09-11 |
| 17 | 2021-10-19 | — | 2022-04-01 | 2022-06-01 |
| 18 | 2022-04-19 | — | 2023-10-18 | 2025-04-30 |
| 19 | 2022-10-18 | — | 2023-04-01 | 2023-06-01 |
| 20 | 2023-04-18 | — | 2024-10-22 | 2026-04-30 |
| 21 | 2023-10-17 | — | 2024-04-01 | 2024-06-01 |
| 22 | 2024-04-24 | — | 2025-10-21 | 2027-04-30 |
| 23 | 2024-10-16 | — | 2025-04-01 | 2025-06-01 |
| 24 | 2025-05-06 | — | 2026-10-20 | 2028-04-30 |
| 25 | 2025-10-15 | — | 2026-04-01 | 2026-06-01 |
| 26 | 2026-05-05 | — | 2027-10-20 | 2029-04-30 |
| 27 | 2027-04-22 (provisional) | 2026-10-28 | null | 2030-04-30 |

- **Node 23.** The pinned file says 2024-10-16, as the shipped table did. The release page shows
  2024-10-15. The snapshot follows the pinned file.
- **Node 27.** Node 28 is not listed. Node 27 has no `maintenance` key under the new cadence.

### Python (from `python-releases.toml` metadata)

| Line | Release | Active end (`end-of-bugfix`) | Security end (`end-of-life`) | Note |
| --- | --- | --- | --- | --- |
| 1.6 | 2000-09-05 | 2000-09-05 | 2000-09-05 | |
| 2.0 | 2000-10-16 | 2001-06-22 | 2001-06-22 | |
| 2.1 | 2001-04-17 | 2002-04-09 | 2002-04-09 | |
| 2.2 | 2001-12-21 | 2003-05-30 | 2003-05-30 | |
| 2.3 | 2003-06-29 | 2008-03-11 | 2008-03-11 | |
| 2.4 | 2004-11-30 | 2008-12-19 | 2008-12-19 | |
| 2.5 | 2006-09-19 | 2011-05-26 | 2011-05-26 | |
| 2.6 | 2008-10-01 | 2010-08-24 | 2013-10-29 | |
| 2.7 | 2010-07-03 | 2020-01-01 | 2020-01-01 | |
| 3.0 | 2008-12-03 | 2009-06-27 | 2009-06-27 | |
| 3.1 | 2009-06-27 | 2011-06-11 | 2012-04-09 | |
| 3.2 | 2011-02-20 | 2013-05-13 | 2016-02-20 | |
| 3.3 | 2012-09-29 | 2014-03-08 | 2017-09-29 | |
| 3.4 | 2014-03-16 | 2017-08-09 | 2019-03-18 | |
| 3.5 | 2015-09-13 | 2017-08-08 | 2020-09-30 | |
| 3.6 | 2016-12-23 | 2018-12-24 | 2021-12-23 | |
| 3.7 | 2018-06-27 | 2020-06-27 | 2023-06-27 | |
| 3.8 | 2019-10-14 | 2021-05-03 | 2024-10-07 | The shipped table had 2024-10-31 |
| 3.9 | 2020-10-05 | 2022-05-17 | 2025-10-31 | |
| 3.10 | 2021-10-04 | 2023-04-05 | 2026-10-01 | Status `end-of-life`, so a day. The shipped table had 2026-10-31 |
| 3.11 | 2022-10-24 | 2024-04-24 | 2027-10 | Month |
| 3.12 | 2023-10-02 | 2025-04-08 | 2028-10 | Month |
| 3.13 | 2024-10-07 | 2026-10-01 | 2029-10 | Month; active end is a day (status `security`) |
| 3.14 | 2025-10-07 | 2027-10-07 | 2030-10 | Month |
| 3.15 | 2026-10-09 | 2028-10-03 | 2031-10 | Month; matches PEP 790 `3.15.0 final` |
| 3.16 | 2027-10-06 (provisional) | 2029-10-06 | 2032-10 | Status `feature`; `prerelease_start` 2026-10-13 |

`prerelease_start` comes from each line's first `alpha` entry in the toml. The generator
computes it, and Part 3 does not repeat it except for 3.16.

### PHP (`php-facts.json` and the `branches.inc` rules)

Day precision. `active_end` for 7.4, 8.0 and 8.1 comes from the `branches.inc` rule (release +
2 years, without the December 31 extension before 8.2). Every row is checked against the rule.

| Branch | Release | Active end | Security end |
| --- | --- | --- | --- |
| 7.4 | 2019-11-28 (shipped table) | 2021-11-28 | 2022-11-28 |
| 8.0 | 2020-11-26 (shipped table) | 2022-11-26 | 2023-11-26 |
| 8.1 | 2021-11-25 (shipped table) | 2023-11-25 | 2025-12-31 |
| 8.2 | 2022-12-08 | 2024-12-31 | 2026-12-31 |
| 8.3 | 2023-11-23 | 2025-12-31 | 2027-12-31 |
| 8.4 | 2024-11-21 (also the `branches.inc` `date` override) | 2026-12-31 | 2028-12-31 |
| 8.5 | 2025-11-20 | 2027-12-31 | 2029-12-31 |
| 8.6 | 2026-11-19 | 2028-12-31 | 2030-12-31 |

Lines below 7.4 are not listed. Their `branches.inc` security overrides all precede 2022-11-28:
3.0 2000-10-20, 5.3 2014-08-14, 5.4 2015-09-03, 5.5 2016-07-21, 5.6 2018-12-31 and 7.0
2019-01-10. 7.1 to 7.3 follow the release + 3 years rule from releases that are not pinned. So
every line below 7.4 is `eol` with reason `older_than_oldest_listed_eol`.

### Expected at 2026-12-12T00:00Z

| Runtime | `eol` | `ending` | `supported` | `unknown` | Recommended |
| --- | --- | --- | --- | --- | --- |
| Node | 0.8–21, 23, 25; below 0.8 by `older_than_oldest_listed_eol` | 22 | 24, 26 | 27 (`line_prerelease`, provisional) | `24.x` |
| Python | 1.6–3.10 | 3.11 (2027-10-01 < 2027-12-12) | 3.12–3.15 | 3.16 (`line_prerelease`, provisional) | `3.12.x` |
| PHP | 8.1 and older; below 7.4 by `older_than_oldest_listed_eol` | 8.2 (first unsupported instant 2026-12-31T00:00Z) | 8.3–8.6 (8.3: 2027-12-31 ≥ 2027-12-12) | — | `8.3.x` |
