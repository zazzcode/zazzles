# Audit 13.05 — `audit query`

**Drafted:** 2026-12-07. **State:** draft for owner review. **Branch:** `audit-13-05-query`,
on `audit-13-04-usage`. **Size:** medium. **Evaluator change:** none.

## 0. Capability

An agent or a person asks a saved bundle a narrow question and gets a small answer, without
loading `findings.json` or `remediation.json` and without the network.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 4, 7 and 8.
- [Specification 02](02-bundle-slimming-and-schemas.md) for IDs, schemas and the trace, and
  [03](03-per-dependency-digest.md) for records.
- Code to trace: `Run` and `flags` in `audit/cli/main.go`; `loadFindings` in
  `audit/cli/output.go`; the bundle loader used by `report` (`audit/cli/report.go`,
  `checkCompanionForReport`); `restoreCandidateInputs` in `audit/cli/candidate_evidence.go`;
  `facts.EvaluateRecommendations` and the per-release checks in
  `audit/internal/facts/candidate_routes.go` (`evaluateRelease`); the exported per-release
  entry point `ExplainRelease` in `audit/internal/facts/explain.go`, which
  [03](03-per-dependency-digest.md) adds and `release` reuses; `namedFunctions` in `audit/internal/report/advisories.go`.

**Evidence.** There is no query command. In three trials planners wrote ad hoc scripts over a
16 MB companion, and one did not open the 76 MB candidate inputs at all because nothing said
which question they answer.

## 2. Invariants

- `query` never writes to the bundle, the target or the cache, and never constructs a network
  transport.
- Output is derived only from files whose digests `run.json` records; a file that fails its
  digest is an error (exit 3), not a partial answer.
- A bundle written by an older build or evaluator is read in legacy validation mode
  ([02](02-bundle-slimming-and-schemas.md)); `query` does not exit 3 for it. The one stated
  exception is `release` on a bundle from another evaluator, which exits 3 with
  `evaluator_mismatch`, because it must run the current evaluator's check on the saved inputs.
- Lines printed by `deps` and the first line of `dep` are the exact bytes stored in
  `dependencies.jsonl`.
- Text from package metadata in table output is printed with control characters removed.
- Every error object (`{"error": ...}`) is written to standard error, and nothing is written to
  standard output when the exit code is 2 or 3.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/cli/query.go` | New | Dispatch, flags, bundle loading with digest checks |
| `audit/cli/query_views.go` | New | One function per subcommand |
| `audit/cli/query_release.go` | New | On-demand release explanation |
| `audit/cli/main.go` | Modified | `case "query"`; usage text |
| `docs/audit/README.md`, new `docs/audit/query.md`, `docs/README.md` | Modified, new | User guide with every subcommand |
| `audit/testdata/query/` | New | Golden output per subcommand and fixture |

### Command line

```text
audit query <subcommand> [arguments] --bundle <dir> [--format jsonl|table] [filters]
```

| Flag | Applies to | Meaning |
| --- | --- | --- |
| `--bundle <dir>` | all but `schema` | Bundle directory (the one that holds `findings.json`). Required |
| `--format jsonl\|table` | all but `schema` | Default `jsonl` |
| `--project <dir>` | all | Restrict to one project directory |
| `--scope prod\|dev` | `deps`, `residual`, `advisories` | Filter by scope |
| `--class <list>` | `deps` | Comma-separated action classes |
| `--decision` | `deps` | Every record of the decision set (README section 6), residual groups included; ignores `--kind` and combines with the other filters |
| `--kind <list>` | `deps` | Comma-separated record kinds; default `dependency,runtime,set` |
| `--id <list>` | `advisories` | Comma-separated primary advisory IDs or aliases; only those advisories |
| `--band <list>` | `deps`, `advisories`, `residual` | Comma-separated bands (`critical`, `high`, `moderate`, `low`, `unknown`). On `deps`, a record matches when the worst band with a non-zero count in its `affected.by_band` is listed; on `advisories`, the advisory's band; on `residual`, the group's worst band |
| `--by controller\|owner\|reason` | `residual` | Grouping; default `controller` |
| `--units` | `summary` | Add the other counting units, labelled |
| `--limit <n>` | list outputs | Default 200; a final line `{"more": n}` reports what was cut |

Exit codes: 0 success, including an empty result; 2 usage error, unknown subcommand, unknown ID
or name; 3 unreadable bundle, digest mismatch, or a file that is invalid in the validation mode that
applies to its bundle (current or legacy).

### Subcommands and output shapes

| Subcommand | Arguments | Output object fields |
| --- | --- | --- |
| `summary` | none | `unit`, `total`, `prod`, `dev`, `by_band`, `planned`, `planned_on_steps`, `left`, `rows` (object with counts per record kind: `dependency`, `runtime`, `set`, `package`), `residual_lines`, `code_change_likely`, `order`, `complete`, `limits`, `evaluator`; with `--units`: `units` holding `affected_package_versions` (`totals.records`), `advisories` (distinct primary advisory IDs), `advisory_id_sets` (`totals.advisories`, summed), `occurrences`, `native_tool_count` and `native_tool` |
| `deps` | none | Record lines from `dependencies.jsonl` |
| `dep` | ID, or a name (exit 2 when the name matches several records, listing the IDs) | The record, then one line per reachable affected copy: `copy`, `name`, `version`, `scope`, `band`, `disposition` (`cleared` or `left`), `by` (row ID) or `reason`, `shared_with` |
| `copy` | Copy ID or locator | `copy`, `name`, `version`, `scope`, `locator`, `vendored_in`, `advisories` (`id`, `band`, `affected`, `fixed`), `dependents` (`from`, `range`, `pin`), `controllers`, `disposition`, `by` or `reason`, `next_steps` |
| `why` | `name` or `name@version` | Per matching copy: `copy`, `roots` (count of declarations that reach the copy), `shortest` (array of `name@version` from the declared root), `controllers`, `vendored_in` |
| `residual` | none | Per group: the grouping key, `copies`, `shared`, `by_band`, `by_reason`, `scope`, `route`. With `--by controller`, `copies` counts left copies that only this controller reaches and `shared` those it reaches together with others |
| `advisories` | none | `id`, `aliases`, `package`, `versions`, `affected`, `fixed`, `band`, `band_source`, `epss`, `kev`, `symbols` (named affected functions, at most 10), `copies` (IDs, at most 20), `url` |
| `release` | `name version` | `evaluator`, then one line per (affected copy, action) for every affected copy whose candidate actions include the named package: `copy`, `package` (the copy's own package name), `action` (the candidate action), `result` (`clears`, `rejected`, `unknown`), `reason`, `blocking` (edges as `from`, `range`) |
| `schema` | `findings`, `remediation`, `run`, `candidate-inputs`, `dependency` or `usage` | The embedded schema file, verbatim |
| `validate` | none | Per file: `file`, `schema`, `mode` (`current` or `legacy`), `result` (`valid`, `valid-legacy`, `invalid` or `absent`), and `error` with a JSON pointer when invalid. The files are `findings.json`, `remediation.json`, `raw/run.json`, the decompressed candidate inputs, every `raw/projects/<n>/usage.json` and `dependencies.jsonl`, whose every line is validated and reported by line number when invalid |

`deps --decision` computes membership from record fields with the rule of
[03](03-per-dependency-digest.md) and README section 6. A `dependency`, `runtime` or `set` record
is a member when any of these holds:

- `action.class` is `major`, `replace`, `none` or `override` (a dependency row of class
  `override` is one whose copies are cleared only by forced versions);
- `action.class` is `runtime-prerequisite` and the runtime record's `runtime.impact` is not empty;
- a flag holds: `code-change` (`code_change.hint` equal to `likely`), `step` (`basis` equal to
  `step`), `peers` (a non-empty `target.compatibility`), `opaque` (an `opaque` object) or
  `usage?` (`usage.status` equal to `inconclusive`). `step` is read from the record's own
  `basis`, which describes its own action only; a record whose copies a set row clears
  (`clears.via`) does not inherit that set's `step`;
- it is the dependency named by a `higher_step_available` step. 03 writes `alternatives` only on
  decision-set rows, and this rule always adds a `full-coverage` alternative, so a record with a
  non-empty `alternatives` list is a member; a dependency that only reaches another dependency's
  `higher_step_available` copy is not selected by that copy's reason;
- one of its `residual[]` entries has `route.class` `replace` or `none`, or `worst_band`
  `critical` or `high`.

A `residual-group` record is a member when `group.route.class` is `replace` or `none`, or
`group.worst_band` is `critical` or `high`. `package` records are never members. Membership does
not parse `digest.md`.

`symbols` in `advisories` is the union of `enrichment.osv.affected_symbols[].name` and
`enrichment.nvd[].affected_symbols[].name`, sorted and deduplicated as `namedFunctions` in
`audit/internal/report/advisories.go` builds them, cut at 10. The field is omitted when the
union is empty.

`release` reads `raw/remediation-inputs.json.gz` and runs the current evaluator's copy-level
check for that package and version, through `ExplainRelease` in
`audit/internal/facts/explain.go` that [03](03-per-dependency-digest.md) adds. It checks every
affected copy whose candidate actions include the named package, once per such action, and prints
one line per (copy, action); `package` is the copy's own package, which differs from the named
one when the named package is a controller above the copy. It writes
`{"error":"evaluator_mismatch","saved":4,"current":5}` to standard error with exit 3 when the
bundle was written by another evaluator (the stated exception to the legacy invariant), and
`{"error":"inputs_missing"}` with exit 3 when the bundle has no candidate inputs. When the bundle
has an evaluation trace, `release` still computes; the trace is not an input.

**Legacy bundles.** A bundle written before [02](02-bundle-slimming-and-schemas.md) stores no
copy IDs, and one written before [03](03-per-dependency-digest.md) has no
`dependencies.jsonl`. `query` then computes records and copy IDs in memory with the same builder
the writing commands use. Copy anchors need the saved graph in `raw/`; without `raw/`, copy IDs
use the locator fallback (`unattributed>` plus the locator, `anchor_fallback: true`).

Table format prints a header row and space-padded columns for the fields a person scans; the
column sets are fixed by the goldens. Example outputs are in
[README section 8](README.md#8-audit-query).

### Rules added after the pull request review

Where these differ from the subcommand table above, these hold.

- **`release`.** One line per (affected copy, action, install of the named package). Each line
  carries `at`, the install location of the named package the check acts on. Lines are unique
  per (`copy`, `action`, `at`) and sorted by them.
- **`advisories --id`.** Every listed ID that matches an advisory's primary ID or an alias is
  matched; an advisory matched by several listed IDs is printed once.
- **`validate`.** Beyond the schema, a line of `dependencies.jsonl` is invalid with `reason`
  `record_over_cap` (over 4,096 bytes), `duplicate_id` or `invalid_utf8`, reported with its
  line number. `deps` and `dep` exit 3 on such a file.
- **`summary`.** `limits` holds the items of the digest's Limits run condition, run-level and
  project-level, with the same text in the same order.
- **`residual`.** With `--by controller` and `--by reason`, `route` is printed only when every
  copy the line counts has the same route object; otherwise `routes` gives the count of those
  copies per route class. `--by owner` lines print the route their residual line stores.
- **Compressed inputs.** They are decompressed through a size-limited reader that counts at
  most the limit plus one byte before holding any; a stream past 256 MiB is refused without
  being buffered.
- **Without `raw/`.** `why` prints a version only for the copy's own step; the steps above it
  are names, because the path chains in `findings.json` carry no versions.

## 4. Out of scope

- Any write, re-render or re-evaluation that changes a bundle (`report`, `enrich`,
  `ingest --raw --reevaluate` own those).
- A query language, JSONPath or arbitrary field selection; `jq` over the JSON Lines covers it.
- Reordering rows and recomputing `clears` for a different order. Recorded as a possible later
  subcommand in the initiative plan's critique.

## 5. Decisions

1. **`--bundle`, not `--out`.** The command never writes; `--out` would suggest it does.
2. **JSON Lines by default.** The caller is usually an agent; a table is one flag away.
3. **`release` computes instead of reading a stored ledger.** It is the only reader the ledger
   would have had, and it needs one package's rows, not 25,000.
4. **Names are accepted where IDs are, and ambiguity is an error.** A silent first match would
   mislead in workspaces.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Each subcommand's `jsonl` and `table` output equals its golden on two fixtures: the two-controller graph of 03 and a pnpm workspace with one dependency declared in two members. The goldens include `residual --by owner` and `residual --by reason`, `why` with its `roots` count, and a package whose metadata text holds control characters, which the table output prints with them removed. | `TestQueryGoldens` in `audit/cli/query_test.go` (table over subcommand, fixture, format) |
| AC2 | `deps` lines and the first line of `dep` are byte-equal to the corresponding lines of `dependencies.jsonl`; filters combine with AND; `deps --band high` selects a record whose worst non-zero band in `affected.by_band` is `high` and not one whose worst is `critical`; `--limit` adds the `more` line. | `TestQueryDepsBytesAndFilters` in `audit/cli/query_test.go` |
| AC3 | Unknown subcommand, unknown ID and ambiguous name exit 2 with a message on standard error and nothing on standard output; a tampered `remediation.json` exits 3 naming the file; `release` on an evaluator mismatch and on missing inputs exits 3 with its error object on standard error and nothing on standard output. | `TestQueryErrors` (table) in `audit/cli/query_test.go` |
| AC4 | No subcommand constructs an HTTP transport or writes a file: the test environment's transport fails on use and the bundle directory is read-only. | `TestQueryIsOfflineAndReadOnly` |
| AC5 | `release` prints one line per (affected copy, action) for every affected copy whose candidate actions include the named package, and for each (copy, action) the same result, reason and blocking edges the evaluation trace of 02 holds; the fixture includes a named controller whose copies belong to other packages and a copy with two candidate actions; evaluator mismatch and missing inputs produce the stated errors. | `TestQueryReleaseMatchesTrace` in `audit/cli/query_test.go` |
| AC6 | `schema` prints each embedded schema byte for byte, `usage` included; `validate` reports every file of a good bundle `valid`, including each `usage.json` and every line of `dependencies.jsonl`, reports an evaluator-4 fixture and the pre-change `legacy08` bundle `valid-legacy`, names the JSON pointer for a corrupted file and the line number for a corrupted `dependencies.jsonl` line, and reports a missing `dependencies.jsonl` as `absent`; every other subcommand answers on the legacy bundles with records and copy IDs computed in memory, and with `raw/` removed copy IDs use the locator fallback. | `TestQuerySchemaAndValidate` in `audit/cli/query_test.go` |
| AC7 | `summary` totals equal the digest verdict for the same bundle; `summary --units` labels every extra count. | `TestQuerySummaryMatchesDigest` in `audit/cli/query_test.go` |
| AC8 | Bounded work on the synthetic large graph of 02, on a bundle that has `dependencies.jsonl`: no subcommand except `release` and `validate` decompresses the candidate inputs; `summary` without `--units` and `deps` do not decode `findings.json`. Exempt: `dep` and `summary --units` may decode `findings.json`; `release` decompresses the inputs; `validate` reads every file it checks; a legacy bundle without `dependencies.jsonl` builds its records in memory and is not measured. | `TestQueryReadsOnlyWhatItNeeds` in `audit/cli/query_test.go` (counting file-system double); measured times are recorded in the pull request, not asserted |
| AC9 | On the saved NodeGoat bundle after replay (environment variable of 02): `release request 2.88.0` prints no duplicate line; `residual --by controller` lists `grunt-npm-install` first with `copies` 38 (and `shared` 0); `why request@2.88.0` names `cypress` as controller. Skipped by default because the bundles are not in the repository; the lead of the implementing session runs it with `ZAZZLES_AUDIT_SAVED_BUNDLES` naming copies of the saved audits, and the pull request states the result or "not run". | `TestSavedBundleQueries` in `audit/cli/query_test.go` |
| AC10 | `deps --decision` returns exactly the records whose rows and left-open groups the digest's verdict line names, byte for byte as in `dependencies.jsonl`, including a dependency record selected only by a `residual[]` entry (route `none`, or `worst_band` `high`), a dependency record of class `override`, a runtime record selected by a non-empty `runtime.impact` and a `residual-group` record selected by `group.route` or `group.worst_band`, whatever `--kind` says, and nothing when the set is empty; a dependency whose copies a `step`-basis set row clears is not selected by the set's `step`, and a dependency that only reaches another dependency's `higher_step_available` copy is not selected; the membership is computed from record fields, and the counting file-system double of AC8 records no read of `digest.md`. `advisories` prints `symbols` as the sorted, deduplicated union of the OSV and NVD affected-symbol names, at most 10, and omits the field when there are none; `advisories --id` returns only the named advisories, matched by primary ID or alias, and exits 2 for an ID the bundle does not hold. | `TestQueryDecisionSet`, `TestQueryAdvisorySymbols`, `TestQueryAdvisoryID` in `audit/cli/query_test.go` |

## 7. Verification scenarios

1. A planner writing the work order for one row runs `dep <id>` and gets the copies and their
   dispositions in under 3 KB for a typical dependency.
2. An implementer whose gate shows an unexpected copy runs `copy <locator>` and `why`.
3. A reviewer asks why a newer release was not chosen and runs `release <name> <version>`.
4. A CI step runs `validate` before uploading the bundle.

All scenarios run on local files.

## 8. Backward compatibility and migration

- New command; no output file changes. `audit query` on a bundle without `dependencies.jsonl`
  (written before 03) or without copy IDs (written before 02) builds the records and copy IDs in
  memory with the same builder and answers; `validate` reports a missing `dependencies.jsonl` as
  `absent`, not invalid.
- Installed skills do not call it. The framework restructure adds it to the planner's and
  implementer's tool list.

## 9. What the implementer must not change

Any file a bundle holds; `recommendationEvaluator`; evaluator behaviour (the exported entry
point reuses the existing checks without altering them); the record bytes; anything under
`agent/` or `scan/`.

## 10. Implementation rules, sequence and definition of done

Start with `summary`, `deps` and `dep` against the 03 fixture, then `copy`, `why`, `residual`,
`advisories`, `schema`, `validate`, and `release` last. Run `go test -count=1 ./audit/...`,
`go vet ./audit/...`, `CGO_ENABLED=0 go build ./audit/...` and the Markdown lint.

- [ ] AC1 to AC8 and AC10 pass, including the third-review extensions (control characters,
  `residual --by owner|reason`, `--band`, `roots`, per-(copy, action) `release`, `usage` schema,
  `dependencies.jsonl` line validation, error objects on standard error, the AC8 exemptions and
  the `override` and non-inherited `step` cases of AC10).
- [ ] AC9 run by the lead and recorded, or reported as "not run".
- [ ] `docs/audit/query.md` exists and is listed in `docs/audit/README.md` and `docs/README.md`.

## 11. Open questions

None.

## 12. Implementation prompt

Implement `audit query` with the subcommands, flags, exit codes and output fields in this
specification. It is read-only and offline. Reuse the bundle loader and the evaluator's release
check. Add goldens for both formats.

## 13. Implementation and review change log

- 2026-12-08, owner direction: added `deps --decision`, `symbols` in `advisories` output and
  AC10.
- 2026-12-08, second review of those additions: R1 (the per-release entry point
  `audit/internal/facts/explain.go` is defined in 03 and reused here; removed from this scope),
  R4 (`--decision` returns residual groups and ignores `--kind`), R7 (definition of done covers
  AC10), R9 (`advisories --id`) and R21 (`symbols` source fields; `--decision` membership from
  record fields, not from `digest.md`) applied.
- 2026-12-08, third review (independent read and bundle sampling): S38 applied — `release` prints
  one line per (affected copy, action) with the copy's own `package` and the `action`, AC5
  compares per (copy, action); S39 applied — AC8 limits the `findings.json` rule to `summary`
  without `--units` and `deps` and states the exemptions; S40 applied — `release` on an evaluator
  mismatch is the stated exception to the legacy invariant, legacy records and copy IDs computed
  in memory with the locator fallback without `raw/`, error objects only on standard error (AC3);
  S41 applied — `schema usage`, `validate` covers `usage.json` and every `dependencies.jsonl`
  line, `--band` on `deps` uses the worst band of `affected.by_band`, `why` `paths` renamed
  `roots`, AC1 covers control characters and `residual --by owner|reason`; S10/Q2 applied —
  `--decision` membership adds class `override`, `step` is never inherited from a set, nested
  `runtime.impact` and `group.route` paths, membership no longer reads `leaves.by_reason` now
  that `leaves` is final.

- 2026-12-08, implementation (lead decisions on points the documents left open):
  - AC9 figures corrected to the digest as built: `grunt-npm-install` has `copies` 38 and
    `shared` 0, not 39 and 10. After the 03 review (targets per location, joined moves) rows
    clear its `range_excludes` copy and the copies it used to share; the 38 left are vendored
    copies only it reaches. `why request@2.88.0` matches as written.
  - Every bundle file is read through `os.Root`, a link is refused, and each file has the size
    limit the audit's own readers use (findings 64 MiB, companion and inputs 256 MiB,
    dependencies 16 MiB, usage 1 MiB). `ValidateBundle` is built on the same reader.
  - `summary` with stored records reads its totals from `digest.md`, checked against its
    digest in `raw/run.json`; with `--project`, or without records, it builds in memory.
    `complete` is false when a copy has unknown status, a project's copies are partial, or
    copies were not computed.
  - Copy dispositions come from an in-memory build without trials. When the stored records'
    `clears` differ from that build, `query` exits 3 with `records_mismatch`.
  - `by` names the table row whose `Clears` counts the copy. `residual --by owner` groups by
    the `## Left open` line, so every left copy appears once; lines are ordered by `copies`,
    then `shared`, descending.
  - `validate` with an invalid file exits 3 and writes its per-file report to standard error;
    a digest mismatch makes that file invalid; each invalid record line is reported with its
    line number.
  - `release` on inputs with no evaluator version reports `saved: 1`. A package absent from
    every graph exits 2. A flag that does not apply to the subcommand, or an unknown
    `--project`, is a usage error. `--limit` is at least 1 and applies to list outputs.
  - The AC1 two-controller fixture is an end-to-end analogue of the 03 builder fixture; the
    pnpm workspace fixture is the vuln-nextjs lockfile fixture.
  - Measured on the replayed NodeGoat bundle: `summary` and `deps` under 10 ms; `dep`,
    `residual`, `advisories` and `why` 60 to 70 ms; `validate` 140 ms; `release` 180 ms.
- 2026-12-08, independent review of the pull request (2 rocks, 4 pebbles, 3 sand), all fixed;
  the rules are in "Rules added after the pull request review":
  - R1: `release` dropped the install location, so NodeGoat's `release request 2.88.0`
    printed 6 duplicated lines, some with different results. Lines now carry `at`. AC5
    compares each line with the evaluator's ledger per (copy, action, at), on a fixture with a
    copy reached through two installs; the evaluation trace records no install.
  - R2: `advisories --id` with an ID and its own alias exited 2.
  - R3: `validate` accepted an over-cap line, a duplicate ID and invalid UTF-8.
  - R4: `summary.limits` omitted project-level limits.
  - R5: a gzip stream expanding to 300 MiB was refused only after 624 MB of memory; now 23 MB.
  - R6: `residual` printed one route for a line that mixes routes.
  - Sand: `why` versions without `raw/`; C1 control sequences in table cells; AC7 now also
    compares `summary` totals with an in-memory build from `findings.json`.
