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
  `audit/internal/facts/candidate_routes.go`; the exported per-release entry point in
  `audit/internal/facts/explain.go`, which [03](03-per-dependency-digest.md) adds and `release`
  reuses; `namedFunctions` in `audit/internal/report/advisories.go`.

**Evidence.** There is no query command. In three trials planners wrote ad hoc scripts over a
16 MB companion, and one did not open the 76 MB candidate inputs at all because nothing said
which question they answer.

## 2. Invariants

- `query` never writes to the bundle, the target or the cache, and never constructs a network
  transport.
- Output is derived only from files whose digests `run.json` records; a file that fails its
  digest is an error (exit 3), not a partial answer.
- A bundle written by an older build or evaluator is read in legacy validation mode
  ([02](02-bundle-slimming-and-schemas.md)); `query` does not exit 3 for it.
- Lines printed by `deps` and the first line of `dep` are the exact bytes stored in
  `dependencies.jsonl`.
- Text from package metadata in table output is printed with control characters removed.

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
| `--band <list>` | `deps`, `advisories`, `residual` | Comma-separated bands |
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
| `why` | `name` or `name@version` | Per matching copy: `copy`, `paths` (count), `shortest` (array of `name@version` from the declared root), `controllers`, `vendored_in` |
| `residual` | none | Per group: the grouping key, `copies`, `shared`, `by_band`, `by_reason`, `scope`, `route`. With `--by controller`, `copies` counts left copies that only this controller reaches and `shared` those it reaches together with others |
| `advisories` | none | `id`, `aliases`, `package`, `versions`, `affected`, `fixed`, `band`, `band_source`, `epss`, `kev`, `symbols` (named affected functions, at most 10), `copies` (IDs, at most 20), `url` |
| `release` | `name version` | `evaluator`, then per copy of that package: `copy`, `result` (`clears`, `rejected`, `unknown`), `reason`, `blocking` (edges as `from`, `range`) |
| `schema` | `findings`, `remediation`, `run`, `candidate-inputs` or `dependency` | The embedded schema file, verbatim |
| `validate` | none | Per file: `file`, `schema`, `mode` (`current` or `legacy`), `result` (`valid`, `valid-legacy` or `invalid`), and `error` with a JSON pointer when invalid |

`deps --decision` computes membership from record fields with the rule of
[03](03-per-dependency-digest.md) and README section 6: `action.class`; `code_change.hint` equal
to `likely`; `basis` equal to `step`; a non-empty `target.compatibility`; `opaque`;
`usage.status` equal to `inconclusive`; the runtime record's `impact`; `leaves.by_reason`
holding `higher_step_available`; and the `route.class` and `worst_band` of each `residual[]`
entry and residual group. It does not parse `digest.md`.

`symbols` in `advisories` is the union of `enrichment.osv.affected_symbols[].name` and
`enrichment.nvd[].affected_symbols[].name`, sorted and deduplicated as `namedFunctions` in
`audit/internal/report/advisories.go` builds them, cut at 10. The field is omitted when the
union is empty.

`release` reads `raw/remediation-inputs.json.gz` and runs the current evaluator's release check
for that package and version, through the exported entry point in
`audit/internal/facts/explain.go` that [03](03-per-dependency-digest.md) adds. It answers `{"error":"evaluator_mismatch","saved":4,"current":5}`
with exit 3 when the bundle was written by another evaluator, and
`{"error":"inputs_missing"}` with exit 3 when the bundle has no candidate inputs. When the
bundle has an evaluation trace, `release` still computes; the trace is not an input.

Table format prints a header row and space-padded columns for the fields a person scans; the
column sets are fixed by the goldens. Example outputs are in
[README section 8](README.md#8-audit-query).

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
| AC1 | Each subcommand's `jsonl` and `table` output equals its golden on two fixtures: the two-controller graph of 03 and a pnpm workspace with one dependency declared in two members. | `TestQueryGoldens` in `audit/cli/query_test.go` (table over subcommand, fixture, format) |
| AC2 | `deps` lines and the first line of `dep` are byte-equal to the corresponding lines of `dependencies.jsonl`; filters combine with AND; `--limit` adds the `more` line. | `TestQueryDepsBytesAndFilters` |
| AC3 | Unknown subcommand, unknown ID and ambiguous name exit 2 with a message on standard error and nothing on standard output; a tampered `remediation.json` exits 3 naming the file. | `TestQueryErrors` (table) |
| AC4 | No subcommand constructs an HTTP transport or writes a file: the test environment's transport fails on use and the bundle directory is read-only. | `TestQueryIsOfflineAndReadOnly` |
| AC5 | `release` returns, for a fixture release, the same result, reason and blocking edges the evaluation trace of 02 holds for that release; evaluator mismatch and missing inputs produce the stated errors. | `TestQueryReleaseMatchesTrace` |
| AC6 | `schema` prints each embedded schema byte for byte; `validate` reports every file of a good bundle `valid`, an evaluator-4-shaped fixture and a pre-change bundle `valid-legacy`, and names the JSON pointer for a corrupted one; every other subcommand answers on the legacy bundles. | `TestQuerySchemaAndValidate` |
| AC7 | `summary` totals equal the digest verdict for the same bundle; `summary --units` labels every extra count. | `TestQuerySummaryMatchesDigest` |
| AC8 | Bounded work on the synthetic large graph of 02: no subcommand except `release` decompresses the candidate inputs, and `summary`, `deps` and `dep` do not decode `findings.json`. | `TestQueryReadsOnlyWhatItNeeds` (counting file-system double); measured times are recorded in the pull request, not asserted |
| AC9 | On the saved NodeGoat bundle after replay (environment variable of 02): `residual --by controller` lists `grunt-npm-install` first with `copies` 39 (and `shared` 10); `why request@2.88.0` names `cypress` as controller. Skipped by default because the bundles are not in the repository. | `TestSavedBundleQueries` |
| AC10 | `deps --decision` returns exactly the records whose rows and left-open groups the digest's verdict line names, byte for byte as in `dependencies.jsonl`, including a dependency record selected only by a `residual[]` entry (route `none`, or `worst_band` `high`) and a `residual-group` record, whatever `--kind` says, and nothing when the set is empty; the membership is computed from record fields, and the counting file-system double of AC8 records no read of `digest.md`. `advisories` prints `symbols` as the sorted, deduplicated union of the OSV and NVD affected-symbol names, at most 10, and omits the field when there are none; `advisories --id` returns only the named advisories, matched by primary ID or alias, and exits 2 for an ID the bundle does not hold. | `TestQueryDecisionSet`, `TestQueryAdvisorySymbols`, `TestQueryAdvisoryID` |

## 7. Verification scenarios

1. A planner writing the work order for one row runs `dep <id>` and gets the copies and their
   dispositions in under 3 KB for a typical dependency.
2. An implementer whose gate shows an unexpected copy runs `copy <locator>` and `why`.
3. A reviewer asks why a newer release was not chosen and runs `release <name> <version>`.
4. A CI step runs `validate` before uploading the bundle.

All scenarios run on local files.

## 8. Backward compatibility and migration

- New command; no output file changes. `audit query` on a bundle without `dependencies.jsonl`
  (written before 03) builds the records in memory and answers; `validate` reports the file as
  absent, not invalid.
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

- [ ] AC1 to AC8 and AC10 pass; AC9 measured or reported as not run.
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

No implementation changes recorded.
