# Query a saved audit

[Dependency Audit guide](README.md) · [Findings schema](findings-schema.md)

`audit query` answers one narrow question about a saved run folder and prints a small answer.
It reads only that folder, never writes to it, never contacts the network and never reads the
audited target. An agent or a person uses it instead of loading `findings.json` or
`remediation.json` whole.

```bash
./bin/audit query summary --bundle ./audit-results
./bin/audit query deps --bundle ./audit-results --decision
./bin/audit query dep dep:package.json:mongodb --bundle ./audit-results --format table
```

## Command line

```text
audit query <subcommand> [arguments] --bundle <dir> [--format jsonl|table] [filters]
```

`--bundle` names the run folder that holds `findings.json`; its `raw/` child is accepted too.
Every subcommand except `schema` needs it. Arguments and flags may come in any order.

| Flag | Applies to | Meaning |
| --- | --- | --- |
| `--bundle <dir>` | all but `schema` | The run folder. Required |
| `--format jsonl\|table` | all but `schema` | JSON Lines, the default, or a plain table |
| `--project <dir>` | all | Only one project directory, such as `.` or `targets/react2shell` |
| `--member <dir>` | `summary`, `deps`, `dep`, `why`, `residual`, `advisories` | A target-relative workspace member |
| `--scope prod\|dev` | `deps`, `residual`, `advisories` | Only one scope |
| `--class <list>` | `deps` | Comma-separated action classes |
| `--kind <list>` | `deps` | Comma-separated record kinds; default `dependency,runtime,set` |
| `--decision` | `deps` | Every record of the digest's decision set, residual groups included; ignores `--kind` |
| `--band <list>` | `deps`, `residual`, `advisories` | Comma-separated bands: `critical`, `high`, `moderate`, `low`, `unknown` |
| `--id <list>` | `advisories` | Comma-separated advisory IDs or aliases |
| `--by controller\|owner\|reason` | `residual` | How left copies are grouped; default `controller` |
| `--units` | `summary` | Add the other counting units |
| `--limit <n>` | `deps`, `dep`, `why`, `residual`, `advisories`, `release` | At most n lines, default 200; a last line `{"more":n}` counts the rest |

A flag that does not apply to the subcommand is a usage error. Filters combine: a record or line
is printed only when it matches every filter given.

`--member` limits summaries, residual counts and advisories to copies reached by that
member. It matches dependency records by their cleared or remaining copies and restricts
`why` to paths from the member or its linked workspace libraries. Use `copy` to see the
full member list for a copy. A bundle without member attribution for the requested
workspace refuses the filter. Queries against a bundle created with `audit run --member`
use its saved decision view. The `copy`, `release`, `schema` and `validate` commands
continue to read the full evidence or schema.

On `deps`, `--band` matches the worst band with a non-zero count in the record's
`affected.by_band`, so `--band high` selects a row whose worst affected copy is high and not one
that also reaches a critical copy. On `residual` it matches the group's worst band, and on
`advisories` the advisory's band.

## Subcommands

### `summary`

The digest's verdict as one object: `unit` (`affected_copies`), `total`, `prod`, `dev`
(`unknown` when not 0), `by_band`, `planned`, `planned_on_steps` (copies cleared by rows whose
`basis` is `step`), `left`, `rows` (record counts for `dependency`, `runtime`, `set` and
`package`), `residual_lines`, `code_change_likely`, `order` (`canonical`), `complete`, `limits`
and `evaluator`. `limits` holds the items of the digest's `Limits` run condition, run-level and
project-level, with the same text in the same order. `complete` is false when copies of unknown status exist, when a project's copies
are partial, or when a project's copies were not computed.

`--units` adds `units` with the other counting units of the digest's run conditions:
`affected_package_versions`, `advisories` (distinct primary IDs), `advisory_id_sets`,
`occurrences`, and `native_tool_count` with `native_tool`, the vulnerable-package total the
package manager's own audit printed.

### `deps`

One line per matching record of `dependencies.jsonl`, the same bytes as in the file. The table
shows `#`, `ID`, `ACTION`, `TARGET`, `ALONE`, `CLEARS`, `LEAVES`, `OPEN` and `FLAGS` as the
digest does.

`--decision` returns exactly the rows and left-open groups the verdict's `Decision set:` line
names. Membership is computed from record fields, not from `digest.md`: a row of class `major`,
`replace`, `none` or `override`; a runtime row with a non-empty `runtime.impact`; a row flagged
`code-change`, `step`, `peers`, `opaque` or `usage?` (a row cleared by a set does not inherit the
set's `step`); a row with `alternatives`; a row with a `residual[]` entry whose route is `replace`
or `none` or whose worst band is critical or high; and a residual group by the same route and
band rule. Package records are never members.

### `dep <ID or name>`

The record, as stored, then one line per affected copy it reaches: `copy`, `name`, `version`,
`scope`, `band`, `disposition` (`cleared` or `left`), `by` (the row whose `Clears` counts it) or
`reason`, and `shared_with` (other declared dependencies that reach it). A name matches a
dependency, package or runtime; a name that matches several records is an error listing their
IDs. For a set the copies are those it clears, and for a residual group those it leaves.

### `copy <copy ID or locator>`

One installed copy: `copy`, `name`, `version`, `scope`, `locator`, `vendored_in`, `advisories`
(`id`, `band`, `affected`, `fixed`), `dependents` (`from`, `range`, `pin`), `controllers`,
`disposition` and `by` or `reason`, and the plan's `next_steps` for a left copy. A copy outside
the counting unit, such as one of unknown status, has `disposition` `not-counted` and its status
as `reason`.

### `why <name>` or `why <name@version>`

Per matching copy: `copy`, `roots` (how many declarations reach it), `shortest` (the shortest
path from a declaration as `name@version` steps), `controllers` and `vendored_in`. Without
`raw/`, the saved lockfile graph is missing, so only the copy's own step carries a version and
the steps above it are names.

### `residual`

The left copies, grouped. `--by controller` gives one line per declared dependency: `copies`
counts the left copies only it reaches and `shared` those it reaches together with others;
`by_band` and `by_reason` describe the copies it alone reaches. `--by owner` gives one line per
`## Left open` line (a `residual[]` entry or a residual group), and `--by reason` one line per
reason code; there `shared` counts copies more than one dependency reaches. Every line has
`scope`. A controller or reason line prints `route` only when every copy it counts has the same
route; otherwise it prints `routes`, the number of those copies per route class. An owner line
prints the `route` its residual line stores. Lines are ordered by `copies`, then `shared`,
descending.

### `advisories`

One line per advisory and package: `id`, `aliases`, `package`, `versions`, `affected`, `fixed`,
`band`, `band_source`, `epss`, `kev`, `symbols`, `copies` (at most 20) and `url`. `symbols` is the
sorted, deduplicated union of the affected function names OSV and NVD give, at most 10, and is
omitted when there are none, as it usually is for npm. `--id` matches a primary ID or an alias;
an ID the bundle does not hold is an error.

### `release <name> <version>`

Why a release was or was not chosen. It runs the current evaluator's copy-level check over the
saved `raw/remediation-inputs.json.gz` and prints `{"evaluator":n}`, then one line per affected
copy, candidate action and install of the named package that action moves: `copy`, `package`
(the copy's own package, which differs from the named one when the named package is a
controller above it), `action`, `at` (the install location of the named package the check acts
on), `result` (`clears`, `rejected` or `unknown`), `reason` and `blocking` (the selecting edges
that do not clear, as `from` and `range`). A copy reached through two installs of the package
has two lines, which can differ. Lines are sorted by `copy`, `action` and `at`. An evaluation
trace is not needed and not read.

### `schema <kind>`

The embedded JSON Schema, byte for byte: `findings`, `remediation`, `run`, `candidate-inputs`,
`dependency`, `usage`, `comparison`, `comparison-objective` or `comparison-context`.

### `validate`

One line per file: `file`, `schema`, `mode` (`current` or `legacy`) and `result` (`valid`,
`valid-legacy`, `invalid` or `absent`), with `error` naming the JSON pointer of the first broken
rule. It checks `raw/run.json`, `findings.json`, `remediation.json`, the decompressed candidate
inputs, every `usage.json` and every line of `dependencies.jsonl`; an invalid record line also
has `line`. Beyond the schema, a record line is invalid with a `reason` when it exceeds the
4,096-byte base allowance or the 64 KiB limit for lines with complete workspace member lists (`record_over_cap`), repeats the ID of an earlier line (`duplicate_id`) or is not valid
UTF-8 (`invalid_utf8`); `deps` and `dep` exit 3 on such a file. A file run.json records must match its recorded digest. When any file is invalid the
command exits 3 and prints its report on standard error instead of standard output, so a CI
step can run it before uploading a run folder.

## Older run folders

A run folder written by an older build or evaluator is read in legacy validation mode. A folder
without `dependencies.jsonl` gets its records built in memory with the builder the writing
commands use, and one without copy IDs gets them from its saved lockfile graph; with `raw/`
missing, copy IDs fall back to the locator. The one exception is `release` on a folder from
another evaluator, which exits 3 with `{"error":"evaluator_mismatch","saved":4,"current":5}`;
`audit ingest --raw <folder> --reevaluate --out <new>` evaluates it again.

## Reading limits and errors

Every file is read inside the run folder, within the size limit the audit's own readers apply,
and checked against the digest `raw/run.json` records. A symbolic link, a file over its limit or
a digest mismatch is an error, not a partial answer. Compressed candidate inputs are counted
before they are held, so a stream that expands past 256 MiB is refused without buffering it.

| Code | Meaning |
| ---: | --- |
| 0 | Answered, including an empty result |
| 2 | Usage error, unknown subcommand, unknown ID, name or project, or an ambiguous name |
| 3 | Unreadable run folder, digest mismatch, a file invalid in its validation mode, missing candidate inputs for `release`, or an evaluator mismatch for `release` |

Errors are one JSON object on standard error, such as `{"error":"unknown_id","id":"c-0000000000"}`,
and nothing is printed on standard output with exit 2 or 3. Table output removes control
characters and terminal sequences from every cell.

## Compare two saved audits

`audit compare` reads two saved run folders, a baseline and a candidate, and reports which
vulnerable installed copies or records were cleared, which remain, which are new and which cannot
be decided. Like `audit query` it reads only the two folders and an optional objective file. It
never writes, runs no package manager, opens no network connection and never reads either target.
The whole answer is computed before anything is printed, so the same folders always produce the
same bytes, wherever the folders are copied.

```bash
./bin/audit run --target ./app --out ./before --comparison-context ./context.json
# ...change the dependency inputs, then audit the changed state the same way...
./bin/audit run --target ./app --out ./after --comparison-context ./context.json
./bin/audit compare --before ./before --after ./after
./bin/audit compare --before ./before --after ./after --format jsonl
./bin/audit compare --before ./before --after ./after --row r-<id>
```

```text
audit compare --before DIR --after DIR [--objective FILE] [--format summary|jsonl] [--row ID | --gate]
```

| Flag | Meaning |
| --- | --- |
| `--before <dir>` | The baseline run folder. Required |
| `--after <dir>` | The run folder of the changed state. Required |
| `--objective <file>` | A comparison objective (below). Without one the comparison is descriptive |
| `--format summary\|jsonl` | One summary line, the default, or the summary followed by every detail row |
| `--row <id>` | Print one detail row by its `r-` ID; takes no `--format` |
| `--gate` | Apply the resolved lockfile promotion gate to the comparison |

### Capture context

`audit run --comparison-context <file>` is opt-in. The file is a `comparison-context`
declaration with `kind` `declaration`: an opaque project `lineage`, an immutable
`baseline_revision`, the expected `project_roots`, the `resolver` (executable and version or image
digest), the `runtime` and platform matrix, and the `evidence_origin` (`public_registry`,
`private_registry`, `frozen_fixture` or `saved_outputs`, with an optional frozen feed fixture
digest, the fixture file and request/response receipts). It cannot supply counts, matches,
aliases or coverage. When `feed_fixture_file` names the fixture (absolute, or relative to the
declaration), the run hashes the file itself, refuses a digest that differs from
`feed_fixture_sha256` (exit 2) and saves the digest it observed. A frozen capture also hashes
the running Audit executable into `audit_build_sha256`.
The run saves it with what the audit observed itself (tool versions, pass results, scope,
threshold, release-age settings, discovery) and a path/role/size/SHA-256 inventory of the
regular input files, hashed before and after the audit, in `raw/comparison-context.json`, bound
by digest from `raw/run.json`. Only each input's path, size and SHA-256 are kept, never its
content, so a registry token in `.npmrc` does not enter the folder; Composer's `auth.json` is not
an input. Without the flag the run writes exactly what it wrote before.

Two folders are **bound** when both captures name the same lineage and baseline revision, the
same project roots were observed and the inputs did not change during either audit. With the
same lineage but a differing baseline revision, inputs that changed during a capture or a declared
root that was not observed, the pair is `bound_with_reasons` and the verdict cannot be met. A
missing capture leaves the pair `unbound` (`capture_absent_before` or `capture_absent_after`); a
different lineage is a `conflict`, the result is `incomparable` and no row counts as cleared.
Without a bound pair, lineage is unproven: a copy that is merely absent afterwards earns no clear,
and a clear on a matched copy carries the `binding_unbound` reason.

An upgrade clears an advisory, for copies and records alike, on one of three bases, strongest
first. The predicate is evidenced on both sides (another unit still reports the advisory after),
or both folders share a **frozen source**: both captures name one feed fixture, Audit observed that digest from the fixture file on
each side, and every successful detector pass has a receipt for its saved response. The receipts
themselves are declared; Audit checks that they name the saved responses and the observed fixture.
On a live registry a complete fix stops the advisory from being reported, so neither applies;
the third, weaker basis `+before_predicate` then clears the upgrade when the version changed, the
new version lies outside the range the baseline recorded, detection on both sides is complete,
comparable and from the same detector version, the new version is not a prerelease, and the
changed state no longer reports the advisory or reports it with a range that also excludes the new
version. Otherwise the row is `inconclusive` with `detector_version_changed`,
`prerelease_successor` or `predicate_changed`. An objective met with such a clear carries the
`before_predicate_clears` reason. It carries the
`successor_outside_before_predicate` reason. It would be wrong only if the feed stopped reporting
the advisory while also widening its range.

### Offline npm comparison profile

Run the ordinary start Audit on the full workspace, with an npm comparison-context
declaration, and export a snapshot of a separately captured and approved public npm
catalog. Supply its exact SHA-256. This is a complete-range or exact-version catalog,
with explicit negative coverage for packages that have no advisories. An ordinary npm
audit report supplies the start reconciliation and cannot establish coverage for other
versions.

```sh
audit run --target /path/to/base --out /path/to/start-audit \
  --comparison-context start-context.json --export-frozen-input /path/to/new-snapshot \
  --frozen-catalog npm-advisories.json --frozen-catalog-sha256 "$catalog_sha"
```

The npm catalog uses `schema_version: 1`, `authority: "https://registry.npmjs.org"`, a UTC
`captured_at`, `predicate: "npm-semver-v1"`, and an object `packages` keyed by npm package
name. Each entry uses `coverage: "listed_versions"` with a `versions` array, or
`coverage: "all_versions"` when the authority captured all advisory ranges for the package.
Each entry supplies an `advisories` array, including an empty array for a covered negative.
Advisories give the npm numeric `source`, package `name`, `title`, `url`, `severity` and
`range`. The matcher supports full semver operands, comparison operators, conjunctions,
disjunctions and `*`. It holds unsupported ranges, unresolved package origins, unknown
versions and incomplete graphs.

The export directory must be new and separate from the workspace and start bundle. Export
reconciles the catalog's local results with the recorded all and production passes. It writes
`snapshot.json` with the start bundle ID, checked input and output hashes, and the catalog's
original bytes. A hold leaves the ordinary start report available.

For local replay, copy the start declaration and replace its evidence origin with
`class: "frozen_fixture"`, a label in `feed_fixture`, the path to `snapshot.json` in
`feed_fixture_file`, and the exact file SHA-256 in `feed_fixture_sha256`. Omit `receipts`.
Replay both the original lock and each candidate with that declaration:

```sh
audit run --target /path/to/base --out /path/to/local-base \
  --frozen-input --comparison-context replay-context.json
audit run --target /path/to/trial --out /path/to/local-trial \
  --frozen-input --comparison-context replay-context.json
audit compare --before /path/to/local-base --after /path/to/local-trial --gate --format jsonl
```

Local replay reads npm v2 or v3 lockfiles and project declarations from the whole workspace. It
requires the root and member manifests to agree with the lock's declarations and checks
resolved versions against their selectors. npm overrides and competing npm shrinkwrap files
hold the run, as do changes to the captured registry configuration or runtime pins.
The replay launches no detector and opens no advisory cache. The capture records
`local_npm_snapshot_v1` as the observed profile and includes receipts for the locally derived
passes. A `frozen_input_held` diagnostic means the local run could not establish its evidence.
Keep the independent fresh all-sources Audit for final clearance.

### Objective

Without `--objective` every observed project is compared at whole scope, rows are `descriptive`
and there is no verdict. An objective file (`comparison-objective`, at most 1 MiB) names the
baseline `before_id`, the `projects` and requested workspace `members`, a `scope` (`all` or
`prod`) and a `kind`:

| Kind | Met when |
| --- | --- |
| `all` | No selected affected unit remains and the needed coverage is complete |
| `threshold` | No selected unit at or above `severity_floor` is affected in the changed state, new rows included; an affected unit of unknown severity makes the result `inconclusive` (`severity_unknown`) |
| `bounded` | Every listed `targets` entry (a baseline `copy` or `record` ID plus an advisory ID or the row's qualified advisory key) is cleared at the promised precision |

```json
{"schema":"zazzles.audit.comparison-objective/v1","kind":"bounded","before_id":"s-…",
 "projects":[{"dir":".","ecosystem":"pnpm","members":["apps/a"]}],"scope":"all",
 "targets":[{"dir":".","ecosystem":"pnpm","unit":"copy","id":"c-58d3116a0a","advisory":"GHSA-…@pnpm/zz-dup"}]}
```

A result that would be met is `inconclusive` instead when the pair is not bound or a coverage
dimension it relies on is incomplete. Keys resolve once against the validated baseline. An unknown key, the wrong `before_id`, an
unknown project or a member the project does not own exits 2; an objective written for another
schema major exits 3 (`objective_schema_unsupported`). `objective_result.result` is
`met_in_compared_state`, `open` or `inconclusive`, with each target's outcome and row ID and
separate `regressions` and `collateral` counts. It states only what the compared folders show; it
does not approve any changed file. Whole-scope totals are the same with or without an objective.

### Output

The summary is one JSON object (`kind` `summary`) of at most 16 KiB:

- `before_id` and `after_id` (`s-`) identify each folder by its run manifest and the evidence read;
  `objective_id` (`o-`, null when descriptive) and `comparison_id` (`x-`) identify the question
  and the answer. Each is a domain-tagged SHA-256; `audit/testdata/compare/vectors.json` holds
  recomputable vectors.
- `status` is `complete`, `partial` or `incomparable`, with `status_reasons`. `partial` means a
  detection, graph or member-reach limitation, legacy evidence, an unbound pair or an inconclusive
  row.
- `binding` holds the binding status and reasons, each side's provenance (`manifest`, or the weaker
  `files` for a folder without `raw/run.json`) and downgrades such as `legacy_layout`,
  `legacy_evaluator_<n>` or `findings_only`.
- `counts` reconciles both sides to distinct units: `copy` totals for npm and pnpm graphs, `record`
  totals (package name and version) for Python and Composer, each `whole` and `selected`, never
  added together. A null total comes with its reason. `advisory_transitions` counts each
  advisory on each unit separately, so one advisory on two copies is two transitions.
- `coverage` lists `detection`, `graph`, `member_reach`, `release_evidence`, `enrichment`,
  `candidate_evaluation` and `source`, each `complete`, `partial`, `changed` or `unavailable`.
- `movement_counts`, up to eight `example_row_ids` per category, one line per project (omitted
  first when the summary would pass its cap, counted in `projects_omitted`), and `detail_count`
  with `detail_sha256`, the SHA-256 of the detail lines.

Each detail row has `kind` `advisory`, `movement`, `scope`, `policy`, `source` or `coverage`, a
stable `id`, the `project`, `precision` (`copy`, `record` or `inconclusive`), `association`
(`objective`, `collateral`, `unknown`, `unattributed` or `descriptive`), `before` and `after`
unit sets, `reasons` and `refs` (side, validated file, its digest and a logical key). Advisory rows
add `outcome` and `match_basis`:

| Outcome | Meaning |
| --- | --- |
| `cleared` | The same copy or record was proved no longer affected: an upgrade outside the affected range on a predicate both sides evidence, a frozen source or, on a live feed, the baseline's range alone (`+common_predicate`, `+frozen_source`, `+before_predicate`), or a removal from a complete graph of a bound pair (`route_removed`, `record_removed`) |
| `remaining` | Still affected in the changed state |
| `new` | Affected only in the changed state; `remediation_regression` when a version change caused it |
| `inconclusive` | Not decidable; for example `feed_omission_same_version` when an advisory disappeared while the version did not change, `ambiguous_lineage`, `ambiguous_replacement` when a removed copy's package reappears under another parent, `environment_unobserved` for records with no captured environment, or `binding_unbound` |

With a live registry, a complete fix usually removes the advisory from the changed state's
report, so nothing in that state evidences the advisory's range. Such a row clears on
`+before_predicate` with the `successor_outside_before_predicate` reason. A reader who needs the
stronger evidence filters on the basis, and audits both states against one frozen feed fixture
(`evidence_origin.class` `frozen_fixture` with receipts) to turn these rows into `+frozen_source`
clears. An advisory that vanished while the version stayed the same remains
`feed_omission_same_version`.

Copies are matched by their anchor and peer context, then by a unique reciprocal declaring-edge
lineage; nearest-version guesses and subtracted counts are never used. A copy affected by two
advisories with one fixed is still affected.

### Consumer checks

Read `status`, `binding` and `coverage` before any count, and each row's `precision` before
crediting a clear. Retrieve the rows behind a number with `--row` or `--format jsonl`; the
summary line of `--format jsonl` is byte-identical to the default output and each detail line to
its `--row` answer. `audit run --fail-on` evaluates the configured severity floor for one capture.

### Resolved lockfile promotion gate

Capture the parent and the exact resolved candidate in whole-workspace scope (`--scope all`,
without ecosystem filters) using the same executable, detector versions and frozen feed.
Retain the feed file and the request/response receipts. Use `--offline --no-cache` to keep
advisory enrichment out of the frozen comparison. Verify the checkout revisions and lockfile
hashes against the reviewed phase before running the gate.

Run `audit compare --before BEFORE --after AFTER --gate --objective OBJECTIVE`. Use a bounded
objective for the phase's approved findings and a separate threshold objective for the final
severity decision. Either objective can use production scope while the gate still checks the
whole workspace for new or inconclusive advisory transitions and expanded production reach of an
existing affected dependency. It also holds on incomplete or mismatched evidence, a changed
unaudited pnpm bootstrap document, or an open objective. A descriptive gate can verify a
dependency change with no promised clears. Its success certifies the evidence and regression
checks. Use a separate threshold to decide whether the remaining findings block release.

The gate writes the standard summary or JSONL to stdout. On a hold it sends
`{"error":"promotion_held","reasons":[...]}` to stderr and exits 4. Keep both streams.

### Limits and errors

Detail is bounded at 100,000 rows, 1 MiB per row and 64 MiB in all; a larger result exits 3 with
`comparison_limit` and prints nothing. Both folders are read with the limits, root confinement
and digest checks of `audit query`.

| Code | Meaning |
| ---: | --- |
| 0 | Compared in descriptive mode, or passed when `--gate` is supplied |
| 2 | Usage error, unknown row, unreadable objective path, objective syntax or an objective that does not resolve against the baseline |
| 3 | Invalid, tampered, unsafe, over-limit or unsupported input: a digest mismatch, swapped companion, symbolic link, truncated file, duplicate project, unknown schema major, an objective over 1 MiB or a detail limit |
| 4 | The comparison was computed and `--gate` held promotion |

