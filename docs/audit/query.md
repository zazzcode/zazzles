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
`dependency` or `usage`.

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
