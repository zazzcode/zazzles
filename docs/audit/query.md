# Query a saved audit

[Dependency Audit](README.md) · [Data formats](findings-schema.md) · [Compare two runs](reference/compare.md) · [Agent guide](agents/README.md)

Use `audit query` to answer a question without loading all of `findings.json`
or `remediation.json`. It reads the supplied folder and explicitly linked member
bundles without writing to them, contacting the network or reading the target.

```bash
./bin/audit query summary --bundle ./audit-results
./bin/audit query deps --bundle ./audit-results --decision
```

To inspect one record, replace the example ID with an `id` returned by `deps`.

```bash
./bin/audit query dep dep:package.json:mongodb --bundle ./audit-results --format table
```

### Reading machine output

Use the default format for automation. Check the [exit status](#reading-limits-and-errors)
before parsing stdout. Table output is intended for people.

| Query | Output to expect |
|---|---|
| [`summary`](#summary) | One object with affected-copy counts. `--units` adds other units. |
| [`deps`](#deps), [`why`](#why-name-or-why-nameversion), [`residual`](#residual), [`advisories`](#advisories) | JSON Lines. An empty selection can succeed. |
| [`dep`](#dep-id-or-name) and [`copy`](#copy-copy-id-or-locator) | `dep` returns a record followed by copy lines. `copy` describes one instance. |
| [`release`](#release-name-version) and [`runtime`](#runtime) | A header followed by detail lines. |
| [`plan`](#plan) | JSON Lines, each with its `kind` and its project. Nothing when the plan is not proven. |
| [`evidence`](#evidence) and [`schema`](#schema-kind) | A single JSON document. Only `schema` works without a bundle. |
| [`validate`](#validate) | Per-file results. If any file is invalid, read the report from stderr. |

For commands that accept `--limit`, look for a final `{"more":n}`. This counts unprinted
lines. [Truncated fields within records](agents/README.md#check-for-omitted-detail)
are independent of that limit.

## Command line

```text
audit query <subcommand> [arguments] --bundle <dir> [--format jsonl|table] [filters]
audit query plan [--target <project> | --plans <dir>] [--project <dir>] [--unit <ID>]
```

`--bundle` names the run folder that holds `findings.json`; its `raw/` child is accepted too.
Every subcommand except `schema` and `plan` needs it. Without it, [`plan`](#the-plan-in-your-project) reads the plan that you saved in your project. Arguments and flags may come in any order.

| Flag | Applies to | Meaning |
| --- | --- | --- |
| `--bundle <dir>` | all but `schema` | The run folder. Required, but not for `plan` |
| `--format jsonl\|table` | Queries with [line output](#reading-machine-output) | JSON Lines by default, or a plain table. `runtime` and `plan` have no table. `evidence` and `schema` always print one JSON document. |
| `--project <dir>` | Project queries | Select one project by its target-relative directory, such as `.` or `targets/react2shell`. Use `validate` for the whole bundle and `schema` for a format definition. |
| `--member <dir>` | `summary`, `deps`, `dep`, `why`, `residual`, `advisories` | A target-relative workspace member |
| `--scope prod\|dev` | `deps`, `residual`, `advisories` | Only one scope |
| `--class <list>` | `deps` | Comma-separated action classes |
| `--kind <list>` | `deps` | Comma-separated record kinds; default `dependency,runtime,set` |
| `--decision` | `deps` | Every record of the digest's decision set, residual groups included; ignores `--kind` |
| `--band <list>` | `deps`, `residual`, `advisories` | Comma-separated bands: `critical`, `high`, `moderate`, `low`, `unknown` |
| `--id <list>` | `advisories` | Comma-separated advisory IDs or aliases |
| `--source <name>` | `advisories` | Only advisories from this source, such as `npm` or `publisher` |
| `--by controller\|owner\|reason` | `residual` | How left copies are grouped; default `controller` |
| `--units` | `summary` | Add the other counting units |
| `--limit <n>` | `deps`, `dep`, `why`, `residual`, `advisories`, `release` | At most n lines, default 200; a last line `{"more":n}` counts the rest |
| `--section <name>` | `evidence` | Only one section: `exposure`, `locations`, `sources`, `disagreements`, `graph` or `evidence_needs` |
| `--link <dir>` | `evidence` | A separately audited member's run folder; repeatable |
| `--runtime node\|python\|php\|java` | `runtime` | Only one runtime |
| `--environment <name>` | `runtime` | Only one environment, such as `ci` or `observed:production` |
| `--declarations` | `runtime` | Expand each row's declaration IDs into the declarations |
| `--unit <ID>` | `plan` | One planned pull request with its steps |
| `--target <project>` | `plan`, without `--bundle` | The project whose saved plan is read. Default: the current folder |
| `--plans <dir>` | `plan`, without `--bundle` | The exact folder of the saved plan. It wins over the setting of the project |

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

[Summary](#summary) · [Decision set](#deps) · [Dependency](#dep-id-or-name) · [Copy](#copy-copy-id-or-locator) · [Paths](#why-name-or-why-nameversion) · [Residuals](#residual) · [Advisories](#advisories) · [Release](#release-name-version) · [Evidence](#evidence) · [Runtime](#runtime) · [Plan](#plan) · [Schema](#schema-kind) · [Validation](#validate)

### `summary`

The digest's verdict as one object: `unit` (`affected_copies`), `total`, `prod`, `dev`
(`unknown` when not 0), `by_band`, `planned`, `planned_on_steps` (copies cleared by rows whose
`basis` is `step`), `left`, `rows` (record counts for `dependency`, `runtime`, `set` and
`package`), `residual_lines`, `code_change_likely`, `order` (`canonical`), `complete`, `limits`
and `evaluator`. `limits` holds the items of the digest's `Limits` run condition, run-level and
project-level, with the same text in the same order. `complete` is false when copies of unknown status exist, when a project's copies
are partial, or when a project's copies were not computed.
For each Maven or Gradle project, `limits` also says that the totals leave the project out, and why: Audit does not count its copies yet, the project failed, or it was not audited.

`--units` adds `units` with the other counting units of the digest's run conditions:
`affected_package_versions`, `advisories` (distinct primary IDs), `advisory_id_sets`,
`occurrences`, and `native_tool_count` with `native_tool`. The [native unit](reference/records.md#run-evidence)
depends on the tool. npm counts vulnerable packages and pnpm counts advisories.

For counts by scope, use [`evidence --section exposure`](#evidence). It reports
`affected_records` and `affected_copies` separately. Add `--project <dir>` to
isolate one project.

### `deps`

One line per matching record of `dependencies.jsonl`, the same bytes as in the file. The table
shows `#`, `ID`, `ACTION`, `TARGET`, `ALONE`, `CLEARS`, `LEAVES`, `OPEN` and `FLAGS` as the
digest does.

With no other filters and enough output lines, `--decision` returns exactly the rows and left-open groups that need a look. For a
project that has a table in `digest.md`, the verdict's `Decision set:` line names them. The line names no row of a project with
steps on the plan's page, and the command returns those rows too. Membership is computed from record fields, not from `digest.md`: a row of class `major`,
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
as `reason`. A Yarn copy is one locked resolution: its locator is `name@version`, and its
dependents and routes come from the saved `yarn.lock` read with the saved `yarn-declarations.json`.

### `why <name>` or `why <name@version>`

Per matching copy: `copy`, `roots` (how many declarations reach it), `shortest` (the shortest
path from a declaration as `name@version` steps), `controllers` and `vendored_in`. Without
`raw/`, the saved lockfile graph is missing, so only the copy's own step carries a version and
the steps above it are names.

### `residual`

Copies that would remain after the plan, grouped by the requested key. `--by controller` gives one line per declared dependency: `copies`
counts the left copies only it reaches and `shared` those it reaches together with others;
`by_band` and `by_reason` describe the copies it alone reaches. `--by owner` gives one line per
`## Left open` line (a `residual[]` entry or a residual group), and `--by reason` one line per
reason code; there `shared` counts copies more than one dependency reaches. Every line has
`scope`. A controller or reason line prints `route` only when every copy it counts has the same
route; otherwise it prints `routes`, the number of those copies per route class. An owner line
prints the `route` its residual line stores. Lines are ordered by `copies`, then `shared`,
descending.

### `advisories`

One line per advisory and package: `id`, `shown_id` when the report shows the advisory
[under another of its IDs](reference/rules/findings.md#advisory-names), `aliases`, `package`, `versions`, `affected`, `fixed`,
`band`, `band_source`, `epss`, `kev`, `symbols`, `copies` (at most 20) and `url`. `symbols` is the
sorted, deduplicated union of the affected function names OSV and NVD give, at most 10, and is
omitted when there are none, as it usually is for npm. `--id` matches a primary ID or an alias;
an ID the bundle does not hold is an error. An advisory from a package's publisher also has `source`
`publisher`, its `repository` and `publisher_only`; see
[Publisher advisories](findings-schema.md#publisher-advisories).

### `release <name> <version>`

Why a release was or was not chosen. It runs the current evaluator's copy-level check over the
saved `raw/remediation-inputs.json.gz` and prints `{"evaluator":n}`, then one line per affected
copy, candidate action and install of the named package that action moves: `copy`, `package`
(the copy's own package, which differs from the named one when the named package is a
controller above it), `action`, `at` (the install location of the named package the check acts
on), `result` (`clears`, `rejected` or `unknown`), `reason` and `blocking` (the selecting edges
that do not clear, as `from` and `range`). A copy reached through two installs of the package
has two lines, which can differ. Lines are sorted by `copy`, `action` and `at`. An evaluation
trace is not needed and not read. Release checks need installed copies, so only npm, pnpm and
Yarn projects are checked; a bundle or `--project` without one exits 3 with
`{"error":"copies_not_computed"}`. `copy`, `why` and `release` give the same answer for a Maven or Gradle project, because Audit does not count its
copies yet; read its vulnerable packages, with their paths and fix targets, in `findings.json`. The message also says when no vulnerable package was found, or when the project failed or was not audited. `deps` and `residual` have no line for such a
project. They print the lines of the other projects, exit 0 and write `{"note":"copies_not_computed"}` with a message to stderr. In a run
that also has other projects, `copy` and `why` give `copies_not_computed` for a package that the inventory of a Maven or Gradle project
names, and `unknown_id` for any other unknown name. For Composer and Python, read the assessments in
`remediation.json` or capture with `--evaluation-trace`.

### `evidence`

The run evidence, rebuilt from the folder as one compact JSON object: exposure by labelled unit
and scope, installed locations, the state of every source, open disagreements between sources,
lock consistency and the evidence Audit does not observe. It is the content of
[`evidence.json`](reference/records.md#run-evidence), built the same way; the saved copy is never
read. `--section` prints one section, `--project` keeps one project. The lock consistency of a
Yarn project checks each locked edge against the range in `yarn.lock`, counts a package named in
the root `resolutions` as an override, and counts the edges Audit cannot resolve by reason, such as
`unsupported_resolution` for a git or URL package or an entry Audit does not read. If the sections that cannot be trimmed exceed the 2 MiB cap,
the command exits 3 with `evidence_limit` and writes nothing to stdout.

`--link <dir>` adds what a separately audited member's run folder says about each excluded member
lock. The linked folder must pass `validate`, or the command exits 3. A project of the linked
folder with the lock's directory and ecosystem gives `linked` when its lock digest equals the
excluded lock's, and `stale_digest` with `reaudit_member_at_this_lock` when it does not; no match
gives `unmatched`. A linked entry carries the folder's side ID, its saved installation context or
`context_not_captured`, and its own counts, listed apart and never added to the owner's. The
deployment gap stays `open`. Linked output is printed only and never written into a folder.

### `runtime`

The runtime lifecycle, as JSON lines in the order of `findings.runtimes.summary`. The first line
is the header: `kind` (`header`), the bundle's `scope`, `lifecycle` (`recorded` or
`not_recorded`), `algorithm`, `assessed_at`, `assessment` (`fresh`, or `replayed` with
`replayed_by`), `schedule` (`id`, `sha256`, `retrieved`, `age_days`), `limits`,
`candidate_assessed_at` when a companion exists, and `availability`, the statements of the
report's lifecycle block. Each further line is one row: `kind` (`runtime`), `project`,
`ecosystem`, `runtime`, `environment`, `context`, `status`, `reasons`, `governing`, `lines`,
`listed` and `conflict`.
`declarations` contains IDs, or full declarations with `--declarations`. With a companion,
`baseline` includes `current`, `current_basis`, `current_status`, target `recommended`,
`recommended_reason`, `evaluated`, `schedule_id`, `schedule_sha256`, `blockers` and `limits`.
Only the baseline names a line to move to.

```bash
./bin/audit query runtime --bundle ./audit-results --runtime python --environment ci
```

`--project`, `--runtime` and `--environment` filter the rows. There is no `--scope`: lifecycle does
not depend on scope, and the header names the bundle's scope instead. An unknown project exits 2
with `unknown_project`. The rows are derived again from `raw/run.json` before they are printed,
and a bundle whose saved lifecycle does not reproduce `findings.json` exits 3.

### `plan`

The planned pull requests of [`remediation-plan.json`](reference/records.md#remediation-plan), the file from which the
[plan page](guides/remediation-plan.md) is drawn. A program that prepares them reads one at a time, and needs neither the whole file nor the page.

```bash
./bin/audit query plan --bundle ./audit-results
./bin/audit query plan --bundle ./audit-results --project frontend --unit common
```

The first call lists each project with its planned pull requests in their order, and what stays open. The second gives one planned pull
request with its steps, in the order of the plan. A step can need one that comes after it, which `needs` names. So a unit is applied
as a whole, and a single step does not always hold alone. Every line has `kind`, and `dir` and `ecosystem` of its project:

| `kind` | Printed | Value |
|---|---|---|
| `project` | In the list | `plan_sha256`, the SHA-256 of the file, which a [record of the work](reference/records.md#the-record-of-the-work) names. `shape`, `open`, and `no_plan` when the project has no order |
| `unit` | In both | One planned pull request. `parent` is the one that it is stacked on, in the project that `parent_project` names if it is another one. `steps` has the IDs of its steps |
| `stays_open` | In the list | Affected packages that no step repairs, with the reason and the way on |
| `runtime` | With `--unit` | The runtime that the unit changes, if it changes one |
| `step` | With `--unit` | One change, with its edits and commands |

The values stand as they are in the file. `audit query schema remediation-plan` prints the schema with every field. This is a unit of juice-shop:

```json
{"kind":"unit","dir":"frontend","ecosystem":"npm","unit":{"id":"forced:common:pkg:frontend:override:ws","kind":"forced","place":"common","parent":"common","steps":["pkg:frontend:override:ws"],"marks":["forced_version"]}}
```

An ID is unique only in its project. If several projects have the unit, each is printed, so use `--project` to get one. When one
folder holds two projects, such as npm and Composer, `ecosystem` tells them apart. An unknown ID exits 2 with `unknown_unit`.

Projects that take their runtime from one file [can share its pull request](guides/remediation-plan.md#several-directories-or-no-plan).
The list prints it once, with the other projects in `shared_with`. With `--project`, also for one of these others, it is printed
after the project's own units, and `dir` and `ecosystem` name the project that has it.

**With `--bundle`, each call first proves the plan** as [`validate`](#remediation-plan-record) does. If it is not proven, nothing of it is printed, and the call exits 3:

| `error` | What to do |
|---|---|
| `plan_absent` | Run `audit report --out <run folder>`, which writes the plan |
| `plan_not_proven` | `plan` holds the line of `validate`, also for a `notice`. Run `audit report --out <run folder>`. If the query still refuses, make a new audit in a new folder. That is so when a [record of the work](reference/records.md#the-record-of-the-work) names a plan of older rules, because `report` then leaves the plan alone |
| `missing`, with `raw/run.json` | The folder has no evidence to prove the plan from. Make a new audit |

The query says nothing about the state of the work, and other files of the folder can be damaged although it answers. Run `validate` to check them all.

#### The plan in your project

Without `--bundle`, the query reads the plan that [`audit plan save`](guides/remediation-plan.md#keep-the-plan-in-your-project) put into the project. It works
in a fresh clone, where the run folder is not.

```bash
./bin/audit query plan --target "$TARGET"
```

The first line says that this plan was not proven again, and names the run that it came from. The other lines are those of the run:

```json
{"kind":"source","proven":false,"run":"0198f2a0-5c1e-7a3b-8c4d-000000000001"}
```

`save` proved the plan before it wrote it. The query then checks the form of the plan, and that it has the SHA-256 that `remediation-work.json` names. So a
plan that somebody changed is refused, with exit 3. A plan without a pull request has no work file, so its bytes are not compared with anything.

| `error` | What to do |
|---|---|
| `plan_absent` | Run `audit plan save --bundle <run folder> --target <project>` |
| `plan_not_usable` | `message` says which file is wrong and why. Correct `remediation-work.json`, or take the plan from Git or from `audit plan save` again. When another version of Zazzles saved it, run Audit again and save the new plan, or use that version. A plan that cannot be read, such as a file without permission, also stops `save`: move it away first |
| `plans_folder`, with exit 2 | The settings or `--plans` name a folder that cannot be used |

### `schema <kind>`

The embedded JSON Schema, byte for byte: `findings`, `remediation`, `run`, `candidate-inputs`,
`dependency`, `usage`, `inventory`, `comparison`, `comparison-objective`, `comparison-context`, `evidence`,
`comparison-evidence`, `runtime-evidence`, the measured-release record of `--runtime-evidence`
(`zazzles.audit.runtime-observation/v1`), or `remediation-plan`, the
[plan record](reference/records.md#remediation-plan).

### `validate`

One line per file: `file`, `schema`, `mode` (`current` or `legacy`) and `result` (`valid`,
`valid-legacy`, `invalid` or `absent`), with `error` naming the JSON pointer of the first broken
rule. It checks `raw/run.json`, `findings.json`, `remediation.json`, the decompressed candidate
inputs, every `usage.json`, every `inventory.json` and every line of `dependencies.jsonl`; an invalid
record line also has `line`. An `inventory.json` must also follow
[its own rules](reference/manifest.md#project-passes-and-raw-evidence), such as the order of its lists
and that every edge names a listed package, and its modules must equal the project's `workspaces`.
Beyond the schema, a record line is invalid with a `reason` when it exceeds the
4,096-byte base allowance or the 64 KiB limit for lines with complete workspace member lists, both without the support dates (`record_over_cap`), repeats the ID of an earlier line (`duplicate_id`) or is not valid
UTF-8 (`invalid_utf8`); `deps` and `dep` exit 3 on such a file. A file listed in `raw/run.json` must match its recorded digest. When any file is invalid the
command exits 3 and prints its report on standard error instead of standard output, so automated readers must check the exit code before parsing output.

`evidence.json` is not bound by `raw/run.json`; `validate` rebuilds it and prints a line only when
there is something to say. A file from another evidence algorithm is valid with notice
`evidence_algorithm_differs`. A file whose findings digest differs from the current
`findings.json` is valid with notice `evidence_stale`, as after an older build refreshed the
folder. A file with the same algorithm and findings digest whose bytes differ from the rebuild is
invalid with reason `evidence_mismatch`. An absent file is valid.

`validate` checks the inline schedule even when findings are absent. When findings exist, it
checks their lifecycle references and derives `findings.runtimes` again from the inline
`runtime_lifecycle` and `runtime_schedules` objects of `raw/run.json`. Invalid references mark
the findings file invalid. Failed schedule checks or a lifecycle mismatch mark `raw/run.json`
invalid with reason `runtime_lifecycle_mismatch`. Both failures exit 3.

For an older lifecycle algorithm, validation requires the raw and findings objects to agree on
the algorithm, schedule ID and digest, and assessment instant. `audit ingest --raw --reevaluate`
derives the findings with this build's rules.

#### Remediation plan record

`validate` builds [`remediation-plan.json`](reference/records.md#remediation-plan) again from the
folder's files and compares the bytes. With exit 0, no line means that the record is proven or
absent. It does not check the [page](guides/remediation-plan.md) drawn from the record. With exit 3, read which file failed: when another file fails, such as `dependencies.jsonl`,
`validate` can stop before the record and print nothing about it. The record is then not checked.

A line about the record starts with `"file":"remediation-plan.json"`, the schema and
`"mode":"current"`. For example, one target changed by hand in a record that the running build wrote:

```json
{"file":"remediation-plan.json","schema":"zazzles.audit.remediation-plan/v1","mode":"current","result":"invalid","reason":"plan_mismatch","error":"remediation-plan.json differs from what this build writes from the same evidence"}
```

An `invalid` line exits 3, with the whole report on standard error.

| `reason` | What it means |
|---|---|
| `plan_invalid` | The file is damaged, over 16 MiB, has a key twice in one object, breaks the schema or is not a regular file. `error` says which |
| `plan_version_unsupported` | It has another version of the schema, such as `v2` |
| `plan_other_run` | The record names another [audit run](guides/saved-audits.md#which-run-is-it) than `findings.json`, or only one of the two names a run. No command leaves such a folder, so somebody put the file there |
| `plan_mismatch` | This build writes other bytes from the same evidence. It does not say that somebody changed the file |
| `plan_not_rebuilt` | The record could not be built again. `error` says why |

A `notice` keeps `"result":"valid"` and does not change the exit code, but the record is not
proven. Each has `"fix":"audit report writes it again"`. The change above, in a record that another
build wrote, gives the notice `plan_other_build` and not `plan_mismatch`.

| `notice` | What it means |
|---|---|
| `plan_stale` | The record was made from other evidence than the folder holds now. Any changed value of `findings.json` counts, except the time at its top |
| `plan_other_build` | Another build wrote it, and this build writes other bytes. `written_by` names that build |
| `plan_algorithm_differs` | Other planning rules made it |

```json
{"file":"remediation-plan.json","schema":"zazzles.audit.remediation-plan/v1","mode":"current","result":"valid","notice":"plan_stale","fix":"audit report writes it again"}
```

To repair it, run `audit report --out <run folder>`. It changes the folder, so copy it first if
you must keep the original. `report` writes the record new, except in these cases:

- The name belongs to a symbolic link, a directory or anything else that is not a regular file. `report` refuses the folder and exits 3. Remove that entry first.
- `raw/run.json` is missing, or a saved file that the record is made from fails its digest. `report` leaves the record and its page and prints `plan: remediation-plan.json was not checked against the evidence: <reason>`. Without `raw/`, `validate` prints only `{"error":"missing","file":"raw/run.json"}` and exits 3.
- The record cannot be built (`plan_not_rebuilt`). `report` removes it and its page, prints `plan: not written: <reason>` and exits 3.

`--format table` has fixed columns. It shows a record with a notice as `valid` and leaves the
notice out, as it does for `evidence.json`. Use the default format to see a notice.
`audit compare` and `evidence --link` do not check the plan record.

Without the page, `report.html` says why it has no link to a plan. The recommendations are in `remediation.json`. `digest.md` then has an ordered
table where Audit counts installed copies ([where to read it](reference/records.md#remediation-plan)).

## Older run folders

Check the reported [validation mode](findings-schema.md#schemas-and-encoding) for older bundles. A folder
without `dependencies.jsonl` gets its records built in memory with the builder the writing
commands use, and one without copy IDs gets them from its saved lockfile graph; with `raw/`
missing, copy IDs fall back to the locator. With a different evaluator,
`release` exits 3 with `{"error":"evaluator_mismatch","saved":4,"current":5}`;
`audit ingest --raw <folder> --reevaluate --out <new>` evaluates it again.

## Reading limits and errors

Every file is read inside its supplied run folder, within the size limit the audit's own readers apply,
and checked against the digest `raw/run.json` records. A symbolic link, a file over its limit or
a digest mismatch is an error, not a partial answer. Compressed candidate inputs are counted
before they are held, so a stream that expands past 256 MiB is refused without buffering it.

| Code | Meaning |
| ---: | --- |
| 0 | Answered, including an empty result |
| 2 | Usage error, unknown subcommand, unknown ID, name or project, or an ambiguous name |
| 3 | Unreadable run folder, digest mismatch, a file invalid in its validation mode, missing candidate inputs for `release`, an evaluator mismatch for `release`, an `evidence --link` folder that fails `validate`, `evidence_limit`, or a [plan](#plan) that is absent, not proven or not usable |

Except for the per-file [validation report](#validate), errors are one JSON object on standard error, such as `{"error":"unknown_id","id":"c-0000000000"}`,
and nothing is printed on standard output with exit 2 or 3. Table output removes control
characters and terminal sequences from every cell.

## Compare two saved audits

<a id="capture-context"></a>
<a id="objective"></a>
<a id="output"></a>
<a id="consumer-checks"></a>
<a id="comparison-evidence"></a>
<a id="limits-and-errors"></a>

Use `audit run --comparison-context` to [capture context](reference/compare.md#capture-context)
during both runs. Capture the baseline before changing dependencies.
[`audit compare`](reference/compare.md#compare-the-results) reads the saved folders offline.
It cannot add missing context after the fact.

[Set an objective](reference/compare.md#objective) · [Read the output](reference/compare.md#output) ·
[Check the result](reference/compare.md#consumer-checks) · [Interpret the evidence](reference/compare.md#comparison-evidence) ·
[Limits and errors](reference/compare.md#limits-and-errors)
