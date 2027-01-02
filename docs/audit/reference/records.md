# Dependency records and evidence

[Dependency Audit](../README.md) · [Data formats](../findings-schema.md)

[Digest and dependency records](#digest-and-dependency-records) · [Remediation plan](#remediation-plan) · [Run evidence](#run-evidence) · [Comparison evidence](#comparison-evidence) · [Usage evidence](#usage-evidence)

## Digest and dependency records

`digest.md` (format `zazzles.audit.digest/v1`) and `dependencies.jsonl` are built from
`findings.json`, `remediation.json`, the saved lockfile, the saved candidate inputs and the saved support
dates, so `ingest --raw` reproduces both byte for byte. `digest.md` also depends on the page of the plan: it has no
table for a project whose [steps stand there](#remediation-plan), and has their two warnings that the page does not have. `dependencies.jsonl` holds one compact object
per line, each valid against
[`zazzles.audit.dependency.v1.schema.json`](../schema/zazzles.audit.dependency.v1.schema.json).
A record has a 4,096-byte budget for fields other than the workspace member lists and the support dates.
`other_members`, `clears.members`, `leaves.members` and `group.members` can extend the
whole line to 64 KiB, and the support dates can add at most 8 KiB. The file uses this order: per project in directory order, the table rows by `order`, then `package`
records by ID, then `residual-group` records by ID.

Records describe installed copies, which npm, pnpm and Yarn graphs give. A Yarn copy is one
locked resolution, located as `name@version`. A Yarn record has its action, as an npm or pnpm
record does, with `commands` for the project's Yarn line where a recorded run of real Yarn
confirmed the template, and `command_reason` otherwise; digest.md names the line
([Yarn commands](rules/planning.md#yarn-commands)).
A Composer, Python, Maven or Gradle project has no copy rows: the digest marks its copies not computed and
counts its advisories instead ([what is open](../guides/results.md#what-was-found-and-what-is-open)). The plan of a Composer or Python project is in
`remediation.json`, as `candidates[].plan` when recommendations were computed and as
`candidates[].groups` for flat Python requirements.

| Kind | ID | Kind-specific object |
| --- | --- | --- |
| `dependency` | `dep:<manifest path>:<name>` | the fields sit at the top level: `name`, `declared`, `declared_in`, `installed`, `installed_deprecated`, `own_copy_affected`, `opaque`, `support`, `usage`, `target`, `code_change`, `alternatives`, `residual`, `joint_clears`, `fallback` |
| `runtime` | `rt:<dir>:<runtime>` | `runtime`: `name`, `current`, `current_status`, `recommended`, `recommended_eol`, `recommended_reason`, `impact`, `impact_more` |
| `set` | `set:<dir>:refresh`, `:parent`, `:override` | `set`: `members`, `members_more`, `packages`, `locations` |
| `package` | `pkg:<dir>:<set>:<name>` | `package`: `name`, `from`, `to` (the one target, when every location has it) or `moves` (`from`, `to`, `locations`, at most 20, `moves_more`), `locations`, `predicted_status`, `controllers`, `controllers_more`, `set_id`, `own_moves`, `own_moves_more`, `releases` |
| `residual-group` | `res:<dir>:shared:<package>`, `res:<dir>:vendored:<owner>`, `res:<dir>:unattributed`, `res:<dir>:selection:<package>` | `group`: `by`, `controllers`, `controllers_more`, `owner`, `packages`, `packages_more`, `by_reason`, `worst_band`, `route`, `refs`, `more`, `members` |

No ID holds a version. Check `kind` before reading action or ordering fields.
Every record requires `schema`, `kind`, `id`, `project`, `scope` and `affected`.
Any kind can also carry `advisories`, `notes` and `ecosystem_detail`.

| Kind | Additional fields |
|---|---|
| `dependency`, `runtime`, `set` | `order`, `action`, `standalone_clears`, `clears`, `leaves`, `open_after` and `basis`, plus the kind-specific fields above |
| `package` | `action`, `clears`, `basis` and `package` |
| `residual-group` | Only `group`. These records describe copies left open and have no action or position in the plan. |

`package.releases` says what each different target release needs of the runtime. An entry has
`version`, `runtime` (the requirement by runtime name, left out when the release states none) and
`runtime_status`, with the words of `target.runtime_status`: `met_by_current`, `needs_recommended`,
`exceeds_recommended` or `unknown`. A release whose requirement Audit did not read has no entry.
In `target`, `runtime_status` is `unknown` for such a release. A release that was read and states no
requirement has `met_by_current` in both.

`package.own_moves` says of an override which of its moves also move a dependency of the project itself: `from`, `to` and `change`,
at most 20. It is absent when there is none. `action.declaration` is the project's own declaration, when it
covers versions that are forced: `section`, `before`, `after` and `covers`. Without `after`, no command writes it. See
[override commands](rules/planning.md#override-commands).

Action records can also include `other_members` when a workspace selection applies.

| Field | Contents |
|---|---|
| `project` | `dir`, `ecosystem`, `tool`, `manifest` |
| `affected` | `copies`, `by_band`, `prod`, `dev`, `unknown`, `shared` |
| `advisories` | `ids`, `more`, `kev`, `epss_max` |
| `action` | `class`, `target`, `change`, `manifest_edit`, `commands`, `commands_more`, `command_reason`, `declaration`, `cwd`, `requires`, `with`, `edits`, `edits_more`, `recommendation` |
| `clears` | `copies`, `by_band`, `via`, `refs`, `more`, `members`, `unconfirmed`, `unconfirmed_more` |
| `leaves` | `copies`, `by_band`, `by_reason`, `groups`, `groups_more`, `refs`, `more`, `members` |
| `basis` | `plan`, `step` or `usage` |
| `support` | `installed`, and `target` when the record has one; each entry of `alternatives` has its own `support`. A dependency that a `set` updates has no `target`. Neither has a `remove-unused` one, though its `fallback` can propose a version. `projects[].support.packages[].proposed` in `findings.json` has the dates of both. The fields are those of the [support dates](../findings-schema.md#support-dates) in `findings.json`. Without `support`, the bundle did not record the dates |

### Reading shortened records

Check `more` or `*_more` for omitted list entries. Workspace member lists remain complete.
Audit can shorten `usage.mentions` and `usage.surfaces[*].where` **without an omission
count**. Treat these locations as samples. Use each surface's `count` and `files` for
totals and consult the [saved usage evidence](#usage-evidence) for the captured samples.

For refresh and parent sets, Audit splits the update command into commands of at
most 20 names each in member order. If the set record exceeds its byte budget,
Audit drops commands from the end of `action.commands`. For override sets, it keeps
the closing lockfile command last. `action.commands_more` counts the omitted
commands. Each member `package` record carries its own commands. Where `digest.md` has a table, it
prints the full set command.

If a record still exceeds its byte budget, Audit removes one item at a time from
the end of a list. The order depends on the record kind.

| Kind | Order of cuts |
|---|---|
| `dependency` | `ecosystem_detail.vendored_owners`, `residual[].packages`, `residual[].refs`, `leaves.refs`, `joint_clears.refs`, then `clears.refs`. For residual packages and references, start with the longest list. Fold the last residual entry into `other` as for the eight-entry cap. Once folded, trim `usage.mentions`, then the last `usage.surfaces[*].where` location on the last surface in `Used` order. |
| `package` | `package.releases` as a whole and without a count, then `clears.refs`, `ecosystem_detail.locations`, `package.controllers`, then `package.moves` |
| `set` | `clears.refs`, then `set.members` |
| `runtime` | `runtime.impact` |
| `residual-group` | `group.packages`, then `group.controllers` |

Every copy stays counted. If a record still does not fit, Audit
[omits both files](manifest.md#digest-availability) and records
`digest_record_over_cap` in `limits`.

### Residuals and joint recommendations

A residual `route` is `class`,
`package`, `target` and `change`, and each `residual[]` entry records `scope` from its own left
copies by the rule rows use; reason codes match `^[a-z0-9_]+$` and never hold package
text. The members of a picked joint recommendation keep their rows; `action.with` names the
other members, and `joint_clears` (`copies`, `by_band`, `refs` at most 20 in copy ID order,
`more`) appears only on the member last in canonical order, counting the copies only the
combination clears, which are part of its `clears`. That record carries the note
`joint_clears_counted_here` and the earlier members `joint_clears_counted_at_last`. A vendored
group left open is a `residual-group` with `group.by: vendored-owner`, ID
`res:<dir>:vendored:<owner name>` and `group.owner`; its `route` is `override` of the owner, a
`major` or `parent-led` move of the controller, `replace` of the controller or `none`. The
record of the controller a group's route names carries `vendored_owner_no_later_release` or
`vendored_owner_kept`, and every dependency reaching an open group lists
`ecosystem_detail.vendored_owners` (`owner`, `version`, `copies`, at most 20, with
`vendored_owners_more`), which the byte fit cuts first. See the [vendored copy rules](rules/planning.md#vendored-copies)
and [dependency record schema](../schema/zazzles.audit.dependency.v1.schema.json).

`clears.unconfirmed` lists at most 3 packages to check before the count is trusted, each with `package`,
`reason` and `check`, the same in words. The record then has the note `clears_unconfirmed`. See
[copies that come back](rules/planning.md#copies-that-come-back). The reason `forced_copy_can_stay` stands on every version forced with
npm: the last command of the package's record [checks it](rules/planning.md#override-commands).

`ecosystem_detail.undated_dependencies` lists at most 3 new packages the action installs whose publish time is
unknown (`undated_dependencies_more` counts the others). The record then has the note `dependency_undated`. See
[release age](rules/candidates.md#release-age).

`clears.members`, `leaves.members` and `group.members` list the workspace members that
reach the copies counted by those objects. The lists cover all counted copies, including
copies omitted from the bounded reference lists. A selected action record can also carry
`other_members`, the project-relative directories outside the selected closure that the
action reaches.

## Remediation plan

`remediation-plan.json` (schema `zazzles.audit.remediation-plan/v1`,
[file](../schema/zazzles.audit.remediation-plan.v1.schema.json)) is the remediation plan of the
repository in one file, with a part for each project. It stands at the top of the run folder,
beside `findings.json`. A program reads its planned pull requests one at a time with [`audit query plan`](../query.md#plan), which proves the file first. `run`, `ingest` (also `--raw`), `enrich` and `report` write it. `enrich`
on a folder without `raw/` writes none and removes an older one.

The same commands draw [`remediation-plan.html`](../guides/remediation-plan.md) from it, the
plan as a page. The remediation Agent takes its pull requests from the record, and does not read the page. The page begins with a copy of the [record of the work](#the-record-of-the-work) that has every
planned pull request, and into which you can [write states](../guides/remediation-plan.md#write-the-states-into-the-page). [Two files behind the page](../guides/remediation-plan.md#two-files-behind-the-page) says how the two work together.

| File | What it says about the plan |
|---|---|
| `report.html` | One sentence links the page, and names the projects that have steps there when others have none. It has no plan and no recommendation itself, for no project. The record says in `no_plan` why a project has no steps. Without a page, or when the saved page is not known to be of these findings, the sentence says why there is no link |
| `digest.md`, `summary.md` | One sentence names the page and `audit query plan`, and the projects that have steps there when others have none. They have no plan for these projects. A project without steps on a page that is known to be of these findings keeps its table, if Audit counts its installed copies. For a Composer or Python project without steps they say that there is no step-by-step plan |

A folder that an earlier build wrote can have a digest with a table for a project that has steps on the page, or one that says that a
Composer or Python project has none. Use the page or the record. `audit report --out <run folder>` writes the two files again.

| Part | Contents |
|---|---|
| `algorithm` | The number of the rules that made the record. It is now 8 |
| `run` | What the page says about the run: the fields are [below](#run-and-beside) |
| `identity` | What it was made from: `target`, `revision`, `evaluator`, the `build` that wrote it, `inputs` and `facts_sha256` |
| `identity.audit_run` | The run that collected the data: its `id`, `generated_at` and `worktree` as in [`run`](../findings-schema.md#run-provenance), and `data_sha256`. Left out for a run of an earlier build |
| `identity.audit_run.data_sha256` | The [hash of the audit data](#the-hash-of-the-audit-data) |
| `identity.facts_sha256` | The digest of what was taken from `findings.json`, `raw/run.json` and, for the packages that a release names as its peers, `raw/remediation-inputs.json.gz`. It shows other evidence when the `inputs` are unchanged |
| `projects[]` | `dir`, `ecosystem`, `affected` and, when there is one, the plan: `shape`, `steps` with their edits, `runtimes`, `units` (planned pull requests), `ends` and `parts` with their counts |
| `runtimes[]` | In a project: the change of a runtime, with its `line`, `target_line` and `line_status`. `upgrade` says [why](rules/runtime.md#runtime-target): `ended`, `within_limit` or `needed_by_step`. `line_eol` and `target_eol` are the ends of the two lines, and `newest` is the newest supported line with its `end`, when that is not the target. A record of an older build has none of these four. `stated_file` is the file that states the version. Left out when it is not known, and for a measured release, which comes from no file |
| `units[]` | `parent` is the planned pull request that this one is stacked on. Without it, it is independent |
| `units[].parent_project` | The `dir` and `ecosystem` of the project that has the `parent`. Left out when it is the unit's own project |
| `units[].shared_with` | The other projects that the pull request of a runtime is for, because one `stated_file` states the version of all of them. Only the first project has the unit, and the others do not repeat it. Left out when no other project shares it |
| `steps[].order_unknown` | The steps of which Audit does not know whether this one needs them. It is then stacked on one of them [as a precaution](../how-it-works.md#the-dependency-remediation-plan). Left out when there is none, and in records of an older build |
| `source` | Where the steps come from: `rows` (the records of `dependencies.jsonl`), `plan_actions` (the saved plan in `remediation.json`), `planner` (a planner that gives steps itself; no command uses it yet) or `none` (no steps were made) |
| `beside` | In a project: what the page shows beside the plan. Its fields are [below](#run-and-beside). No planning rule reads it |
| `versions_state_lines` | Whether version numbers in this ecosystem say which releases are compatible. For Python it is `false` |
| `option_a` | How Option A, the plan that stays inside today's version lines, was found: `derived` from the plan, `evaluated` on its own, or `not_stated`. Left out without a plan |
| `written_by_both` | The values in files that both options write, each differently |
| `no_plan` | In a project without an ordered plan: the `reason`, what it is `about` and where to `look` |
| `open` | A value that is not known: the field, why, and where to look |

It is made from `findings.json`, `raw/run.json`, `raw/remediation-inputs.json.gz`, `remediation.json` and `dependencies.jsonl`.
`identity.inputs` names the last two with their digests, when the run has them.

```bash
jq -c '.projects[] | {dir, source, no_plan: .no_plan.reason}' <run folder>/remediation-plan.json
```

```json
{"dir":".","source":"none","no_plan":"pins_without_order"}
{"dir":"frontend","source":"rows","no_plan":null}
```

### The record of the work

`remediation-work.json` (schema `zazzles.remediation.plan-work/v3`, [file](../schema/zazzles.remediation.plan-work.v3.schema.json),
[example](../../samples/dependency-audit/vuln-yarn-classic/after-the-work/remediation-work.json)) says what became of each planned pull request. It
stands beside `remediation-plan.json`. [`audit plan save`](../guides/remediation-plan.md#keep-the-plan-in-your-project) begins one without entries in the project, and
[carries the entries over](../guides/remediation-plan.md#when-work-on-an-earlier-plan-has-begun) to a new plan. Audit also reads a file of `v2`, which is the same without `earlier`.
The remediation Agent writes the entries there. So can you or your own tool. Audit never checks them against the pull requests. `audit plan draw`, and `audit report`
in a run folder, draw [the page after the work](../guides/remediation-plan.md#after-the-work) from it. `audit query plan` uses it to see that the
saved plan was not changed.

```json
{"schema": "zazzles.remediation.plan-work/v3",
 "plan_sha256": "<SHA-256 of remediation-plan.json>",
 "read_at": "2026-12-29T10:59:00Z",
 "projects": [{"dir": ".", "ecosystem": "npm", "requests": [
   {"unit": "tests", "state": "merged", "url": "https://git.example/app/pull/123", "tests": "passed", "note": ""},
   {"unit": "option_b", "state": "not_made", "url": "not created yet", "tests": "not_run",
    "note": "The application does not start with this version."}]}]}
```

| Field | Contents |
|---|---|
| `plan_sha256` | The SHA-256 of the plan file that the work follows, as 64 lowercase hex digits |
| `read_at` | When the states were read, in UTC. Empty only in the page of a plan |
| `projects[]` | `dir` and `ecosystem` as in the plan. Leave a project out while nothing of it was begun. One that the plan does not have can stand there with an empty list `requests` and with `earlier` |
| `requests[].unit` | The `id` of the planned pull request in the plan's `units`. Leave it out while it was not begun, or write it as `planned` |
| `requests[].state` | `planned`, `open`, `ready`, `merged`, `closed` or `not_made` |
| `requests[].url` | The address of the real pull request: plain HTTPS: only ASCII characters without a space (write `%20`), and no user, query or fragment. Empty when it has a `number` and you do not want a link. `not created yet` with `planned` and `not_made` |
| `requests[].number` | Optional. The number of the real pull request, from 1 to 999999999. It wins over the address. Without it, Audit takes the number at the end of `url` |
| `requests[].tests` | `passed`, `failed` or `not_run`. With `ready` only `passed`, with `planned` and `not_made` only `not_run` |
| `requests[].note` | One line of at most 500 characters, or empty. With `not_made` it says why: the work failed, it is held, or there was nothing to do |
| `earlier[]` | Optional. What became of pull requests of earlier plans that this plan does not have, the newest first. `audit plan save` writes it. An entry has the fields of `requests[]`, and `title` is the one of the old page. When you write the pull request into `requests` again, the page leaves its entry here out, and the next `save` removes it |
| `earlier[].reason` | `done`: it was merged or not made, and the plan did not ask for it any more. `save` leaves it here also when a later plan asks for the same, apart from the tests. `replaced`: the plan has other steps under its `unit`. `duplicate`: another pull request has or gets its place in the plan. `not_needed`: the plan does not have it. `no_order`: Audit has no order for the project now, so nobody knows |
| `earlier[].does` | The SHA-256 that names what the pull request does: its kind, its steps with package, files and target versions, and the change of a runtime. By it `save` finds a pull request that a later plan has again. Leave it as it is |
| `earlier[].stated_file` | Optional. The file whose runtime version the pull request changes. Two upgrades in different files are not the same. Leave it as it is |
| `about`, `requests[].name`, `title` | Optional, for who reads the file. Audit writes them into the page and decides nothing from them |

**The list in the page is this record**, with an entry for each planned pull request. Audit fills it from the plan, or from
`remediation-work.json` when that file is there.

Audit refuses a file over 1 MiB, an unknown or repeated key, a unit in `requests` that the plan does not have, a project that the plan does not have without `earlier`, two entries for
one unit. A unit with `shared_with` has one entry, in the project that has the unit. Audit refuses an entry for it in another project, and names the right one.
Two units can have one real pull request, such as two updates that only work together. Then their `url`, `state`, `tests` and number
are exactly the same, and Audit refuses anything else. Two addresses are also one when only capitals or a slash at the end differ.
The message names a wrong key by its place: `projects/0/requests/3/note` is the note of the fourth entry of the first project.

#### Write it by hand

```bash
shasum -a 256 remediation-plan.json
jq '.projects[] | {dir, ecosystem, units: [.units[] | {id, steps}]}' remediation-plan.json
```

The first command gives the hash and the second one the names of the planned pull requests. When you change the states later, change
`read_at` too.

### Run and beside

A record can have these two optional objects. When the saved data does not have a value, it is
`null`. A list is empty instead. Fields marked "left out" are not written when there is nothing to say.

| Field of `run` | Contents |
|---|---|
| `assessed_at` | When the evidence for the recommendations was assessed. `null` when the run had none |
| `audit_version` | The version of Audit that made the run. The build that wrote the record is `identity.build` |
| `scope` | The scope of the run: `all`, `prod` or `dev` |
| `sources` | The advisory sources, each with its `name` and `statuses`: the states saved for the run's advisories, each once. The list is empty when none is saved |
| `limits` | The limits of the run, in Audit's words |

| Field of `beside` | Contents |
|---|---|
| `severity` | What is open today (`at` is `today`) and at each end, counted by severity, in the unit of `affected`. Empty without affected dependencies |
| `stays_open` | What stays open and why, with its packages, advisories, what would go on and the ends at which it is open. Empty without a plan |
| `stays_open[].no_fix` | That no release of the package has a fix, when `reason` says something else. The code is `no_clearing_release` or `no_clearing_release_deprecated`. Left out when `reason` says it, when `packages` is cut, or when Audit has no such answer for one of the packages |
| `stays_open[].release` | What the best release would change: how many of the package's advisories (`of`) it `removes`, and the ones that name it (`named_by`). `today` says that the advisory names the version of today too, `undecided` that its text does not settle it. Left out when no release removes one, or when it is not known |
| `exploited` | The advisories on the known-exploited list and their state at each end. `list` is `read` only when the saved data proves it for every advisory of the project: each CVE that is named for the advisory was looked up in a catalog that was read, or the run asks the list and the advisory's OSV record, which was read, names no CVE. Else it is `not_read`: also when the list answered for some advisories, when the run does not ask it, and for a project without an advisory |
| `limits` | Whether the planner reached a limit: `complete` or `partial`, with `reasons`. `null` when nothing was evaluated |
| `judged_on` | The runtime on which the plan was worked out, and whether the project states it today (`yes`, `no` or `not_known`). `null` when no runtime was looked at |
| `support` | For each runtime: today's line and the target or, without a planned change, the line for later (`suggested`), with the end of support, the files that name it and the schedule that was read |
| `support[].stated_by` | What states the version of today, taken from `stated_by` in `remediation.json`: the `file`, and the `version` when it says more than the line. `others` has up to ten other declarations that do not fit that version, each with `file` and `text`: they name other lines, or a range that does not allow it. `others_more` counts the rest. Without a `file`, the release was measured. Left out when nothing states a version, and in records of an older build |
| `support[].lower_bound` | `true` when `today` is only the lowest line that the project allows, so it is not known which version runs. Left out otherwise |
| `support[].version_files` | When the version of today is not known because version files name different lines: each `file` with its `text`. Left out otherwise |
| `support[].not_usable` | When it is not known which version the project uses: each `file` whose `text` names no version line, such as `php:8-apache` or `latest`. Left out when there is none |
| `support[].upgrade_months` | The support of today's line ends within a year, and the plan has no upgrade yet: how many months before the end Audit adds it. Left out in every other case |
| `release_age` | The minimum age of a release: whether it was applied, its minutes and source, the releases that were passed over and whether new packages went unchecked. For a set of versions it is the minimum that the search used. It holds for the packages that the files list. `passed_over` is empty, also when the search passed over a release as too young |
| `targets` | Each release that a step writes, with its `published` time and registry `url`, or `null` |
| `fit` | The planner's facts on versions that a library did not ask for |
| `pins` | Only without an order of steps: a pinned package, its version today and a release with a fix |
| `pins_open` | With the reason `pins_without_order`: each affected package that is not in `pins`. `release` is the best release that Audit names, or `null`; `advisories` are those that it is not known to fix, or all of them without a release; the codes of `reason` are below. Left out when `pins` has every package |
| `pin_needs` | With the reason `pins_without_order`: for each release that fixes a pin, the other pins that must move with it (`moves`). It is taken from `requires_moves` in [`findings.json`](../findings-schema.md#pins-that-have-to-move). `today` of a move is `null` when its line has no exact version. `open` says why an answer is not complete. Left out when Audit did not ask PyPI |
| `set` | What the search for [one set of versions](../findings-schema.md#one-set-of-versions-for-the-pins) gave. Without `reason` a set was found: it is the plan, and `moves` has one entry for each step, with what it moves for (`because`), whether the first number of its version changes (`large`), the files that have `hashes` of today's version, and `open`, the reason why it is not known whether the new version has advisories of its own. `runtime` and `line` name the runtime of the search. `apart` has each `package` with different versions in several `files`, because of which these files are not installed together. With a `reason` there is no order; `none` says that a complete search found that no set exists. `left_out` has the fixes that are not in it, with the `advisories` of today's version, `open` when nobody knows whether they fit, and `later` when the fix can fit after the change of the runtime in the same plan. When files are not installed together, its `files` keep today's version, and others can get the release. `release` is empty for files that nothing asks to change. It also has `not_checked` the parts because of which the package manager can refuse the whole set. With `needs_read` Audit read what the part needs and used it, and only the build is open. Without it Audit does not know what the part needs. `needs_can_differ` says that the needs come from the source archive, and that a build can find others. Left out when Audit did not search |
| `asked_by` | For each step with `forced: yes`, the libraries that ask for another version, and the `range` that each asks for. A member of your workspace is not named here. `place` and `step` name the step. Left out when no step has such a library |
| `undecided` | The planned releases for which an advisory leaves open whether it names them. The counts take them for fixed. Left out when there is none |
| `following` | For the reader: how packages that no step names can move too, where the package manager refuses the change otherwise. Left out when nobody has to say it |
| `checks` | What was checked (`done`) and what was not (`not_done`) |

The `reason.code` of an entry in `pins_open` is the first one that fits:

| Code | Meaning |
|---|---|
| `fix_too_young` | A release that fixes more is younger than the minimum age. `release` can be `null`. No project has this reason today |
| `no_fix_found` | Audit found no release with a fix. `release` is `null` |
| `fix_incomplete` | `release` is not known to fix those in `advisories`. Another release may fix them |
| `fix_not_confirmed` | Audit names `release` as the fix and could not confirm it |

Beside a found set, `stays_open` has these codes or the reason of the search. `does_not_fit` says that a complete search found that
the fix does not fit, and `not_in_set` that the set does not move the package. `no_clear_release` says that a published advisory names
each release that could be taken, and `advisories_not_known` that the set has the fix and nobody knows whether
it has advisories of its own. A package counts as fixed when the set moves it, and its new release was compared
with the published advisories and none names it.

When the values of `beside` do not fit the plan, such as counts that do not add up, the project keeps
its plan and has no `beside`. Its `open` then has the reason `beside_not_balanced`. When the numbers do not add up, the counts
of what is cleared are `null` too, at each end, place and step, with the reason `count_not_worked_out`.

In a project that counts packages, a package with several copies, also in several lockfiles, counts once. It is cleared only when no copy of it
stays open. A vulnerable package that the evaluation did not reach is in `stays_open`, with a code of
[`plan.remaining[].reason`](candidate-data.md).

A `no_plan.reason` is one of these. It is not an error of the run.

| Reason | Meaning |
|---|---|
| `project_not_audited` | Audit did not audit the project |
| `nothing_affected` | Nothing in the project is affected, and no upgrade of its runtime is due |
| `recommendations_not_computed` | The run has no recommendations, as without `--remediation-facts` |
| `evaluation_unsupported` | Recommendations were asked for, and Audit cannot make them for this project |
| `digest_unbalanced` | The [dependency records were not written](manifest.md#digest-availability) |
| `pins_without_order` | Pinned requirements have to move, and no set of versions for them was found. `beside.set` says why |
| `no_step_found` | The evaluation gave no step |
| `evidence_incomplete` | There is no step, and the saved reasons say what is missing |
| `plan_not_placed` | Audit could not put the steps in order. `about` names the check: `input`, `runtime`, `units`, `needs` or `balance` |

For `plan_not_placed`, the writing command also prints
`plan: project <dir>: not placed: <check>` on standard error. The exit code does not change,
and the other projects keep their plans. Writing the record again gives the same result. The
reports still show what they have for that project, so work from them, and
[report the line](https://github.com/zazzcode/zazzles/issues) with the `look` text as an issue,
without private names or paths.

When no record can be made at all, the command prints `plan: not written: <reason>`,
publishes everything else, without the page, and ends with exit 3. If the reason starts with a file name and a
colon, such as `findings.json:`, that file could not be read back after it was written. Check the
disk and its permissions, then run the command again. Any other reason, such as a project given
twice or a record over its 16 MiB limit, comes back on each run: report it as an issue.

When the record or the page was made and the disk refuses the file, nothing is published. The command prints `audit: operation failed: <reason>` and ends with exit 3, and an
older folder stays as it was.

When the record is written and the page cannot be drawn, the command publishes everything else,
prints `plan page: not written: <reason>` and ends with exit 3.

Two limits come from Audit itself:

- The file that an edit names for a project's own override is the one Audit saved. For a pnpm override in `pnpm-workspace.yaml` that is `package.json` today ([issue 893](https://github.com/zazzcode/zazzles/issues/893)).
- A bundle written by an older build can be refused by the replay ([issue 889](https://github.com/zazzcode/zazzles/issues/889)).

### The hash of the audit data

`data_sha256` is the SHA-256 of `findings.json` without its top `generated_at`: the other top members, sorted by name, as
compact JSON. Everything below the top level keeps its order and the spelling of its texts and numbers. `findings.json` names the digest of
`remediation.json`, so the hash covers that file too. `identity.inputs` names the digest of `dependencies.jsonl`.

- It stays equal after a replay of unchanged data and after `report`. It changes after `enrich`.
- It has the ID and the time of the run in it. Two runs of one commit have two hashes, so do not compare runs with it.
- It finds a change. It is no signature: a person who can write the folder can change the data and the hash.

### Can I trust a copy?

Check that the file is there, then run [`validate`](../query.md#validate). It does not check the page.

```bash
audit query validate --bundle <run folder>
```

- **Exit 0 and no line for `remediation-plan.json`.** The record is proven. This build made it again from the folder's files and got the same record. Only the build that the record names may be another one. An absent file also prints no line.
- **A line with a `notice`.** The record is not proven. A notice does not change the exit code, so read the line.
- **A line for it with `"result":"invalid"`.** Do not use the record. The exit code is 3.
- **Exit 3 and no line for it.** Treat the record as not checked. Another file failed, such as `findings.json`, `remediation.json` or `dependencies.jsonl`, and `validate` can stop there. The output names that file. Without `raw/`, nobody can check the record.

The proof says that the record follows from the saved rows and candidates. It is not a signature.
`audit ingest --raw` shows that those follow from the raw evidence. See the
[reasons and notices](../query.md#remediation-plan-record).

## Run evidence

For automation, use [`audit query evidence`](../query.md#evidence) to rebuild the
object. Check its own `complete` flag even if [`query summary`](../query.md#summary)
reports complete copy counts. Source failures or excluded locks can still matter.

`evidence.json` (schema `zazzles.audit.evidence/v1`, `kind` `run`, `algorithm`
`audit-evidence-1`) states, in one compact file, what is exposed in which unit and scope, which
sources support it and in what state, and where sources disagree. `run`, `ingest`, `enrich` and
`report` build it from the folder's own files and nothing else, so a moved folder rebuilds to
the same bytes; `report.html` and `summary.md` render the same values. `raw/run.json` does not
bind it; [`audit query validate`](../query.md#validate) rebuilds it to check it.

| Key | Meaning |
| --- | --- |
| `bundle` | `target_revision`, `generated_at`, `mode`, `audit_version`, `findings_sha256` and `remediation_sha256` (null without a companion) |
| `complete` | False when an actionable condition remains: a null count, native total or overlap fact other than `record_scope_not_tracked` or `scope_not_audited`, a source state that is not final, an excluded member lock, a cut, or a limit other than the informational `single_detector`, `response_not_captured:<source>` and `scope_not_audited:<scope>` |
| `limits` | Closed codes: `copies_not_computed:<dir>`, `locations_record_precision:<dir>`, `locations_cap`, `section_cut:<name>`, `single_detector`, `osv_ranges_absent`, `response_not_captured:<source>`, `excluded_lock:<owner>:<member>`, `scope_not_audited:<scope>`, `legacy_bundle:<missing input>` |
| `exposure` | `units` with their definitions, `association_precision` per project, `scopes`, `native`, `overlap`, `not_covered` and `excluded_locks` |
| `locations` | `rows`: each affected or unknown-status copy with `roots` and `parents` (five each, with totals), `advisories` and `origin` (`lockfile` or `native_report`); `locations_omitted` beyond 2,000 rows and `cut` |
| `sources` | One row per project, pass scope and source (the detector, `osv`, `nvd`, `kev`, `epss`): `role`, `state`, `reason`, `tool_version`, `acquired`, `feed`, `response_sha256`, `response_granularity`, `gaps` and `next_step` |
| `disagreements` | Open rows per installed tuple where saved sources do not support one claim, with `claims`, `alias_basis`, `reason` and `next_step`; `disagreements_cut` |
| `graph` | `inconsistent_edges`, `unchecked_edges` and `gaps` counts by reason, and `cut` |
| `evidence_needs` | What Audit does not observe: `installation`, `graph_validation`, `tests`, `hosted_checks`, `installed_inventory`, and `deployment_context` when a member lock was excluded; `status` `not_observed_by_audit`, `owner` `framework` |

**Units.** `affected_copies` (affected installed locations, npm and pnpm, and Yarn in a bundle
with a Yarn project, whose unit definition then names it),
`advisory_associations` (advisory and affected copy pairs, or record pairs at record precision),
`affected_records` (package name and version with an advisory), `distinct_advisories` (primary
IDs) and `native_records` (the native tool's own total). `scopes.all`, `prod`, `dev` and
`unknown` hold one count per unit except `native_records`: `{value, reason,
projects_covered, projects_total}`. No figure adds two units. A count a covered project cannot
supply is null with `copies_not_computed`, `detector_not_complete`, `record_scope_not_tracked`
(records in the unknown scope) or `scope_not_audited` (every other scope of a `--scope prod`
run). `native[]` gives each project's tool, version, pass scope, unit and value: npm's
`vulnerable_packages` with `reconciliation` (`advisory_entries`, `derived_entries`, and
`native_total_mismatch` when their sum differs from the total), pnpm's `advisories` with
`native_unit_unreconciled`, and null with `native_total_absent` for other tools. `overlap` holds
four facts that relate units without adding them.

**Source states.** `matches`, `no_matches`, `missing_input` (`provide_input`, `install_tool` or
`enable_source`), `failed` (`rerun_source`), `stale` (`recapture`) and `partial`
(`rerun_source`). Failure text maps to a reason by a fixed table of prefixes; unmatched text is
`unclassified_failure`. `acquired` is `{from, to, basis}`, with `to` the folder's
`generated_at` as an upper bound and basis `upper_bound_bundle_written`, `cache_window`, or
`answers_fetched` for the publishers; it is null for supplied output. `feed` names the feed's `identity` and its `snapshot` (the KEV catalog
version, the newest NVD modification, or a frozen fixture's digest), or `live_source`.
Enrichment rows have `response_sha256` null with `response_not_captured`.

**Disagreement reasons.** `range_excludes_reported_version`, `range_invalid_interval`,
`range_unsupported_syntax`, `advisory_absent_from_source`, `alias_unlinked` and
`fix_version_disagrees`. An advisory of a package's publisher has the claim source `publisher`, and
its range is not held against the detector's. Each claim has `source`, `advisory`, `aliases`, `range`, `range_state`
(`valid`, `invalid_interval`, `unsupported_syntax`, `absent`) and `claim` (`affected`,
`not_affected`, `unknown`). Inconsistent edges have reason `range_unsatisfied` or
`declared_not_locked`; unchecked edges count `override`, `alias_spec`, `local_spec`,
`vcs_or_tarball_spec`, `bundled`, `excluded` and `unparseable_range`.

**Excluded member locks.** `exposure.excluded_locks[]` names each workspace member lock Audit
did not audit, beside the totals it never changes: `owner`, `member`, target-relative `path`,
`size` and `sha256` (null for an older folder), `declared_not_locked` (null for an older
folder), `reason` `member_lock_not_audited`, `deployment_gap` `open` and `next_step`
`audit_member_separately`.

Rows sort by project, then section key, then ID. The file is capped at 2 MiB: `locations`,
then `disagreements`, then `graph` rows are cut from the end, each cut counted and named by a
`section_cut` limit; the header and `exposure` are never cut. When the sections that are never
cut exceed the cap alone, no `evidence.json` is written, `report.html` and `summary.md` state
"Evidence not written: `evidence_limit`", and `audit query evidence` exits 3 with
`evidence_limit`. Exported text is sanitized, and local absolute paths are replaced.

## Comparison evidence

`audit compare --format evidence` prints one compact object (schema
`zazzles.audit.comparison-evidence/v1`, `algorithm` `audit-comparison-evidence-1`) built from
the comparator's own rows and tallies, both saved lock inventories and each folder's run
evidence. `--format html` renders the same object. One schema file holds three documents,
discriminated by `kind`:

| `kind` | Document |
| --- | --- |
| `pair` | `comparisons[]` holds one comparison, role `pair` |
| `chain` | `comparisons[]` holds `parent_step`, `immediate` and `full_stack`, each its own comparison; no field adds counts across them. A `full_stack` clear can rest on both steps after a [runtime change](compare.md#comparison-evidence) |
| `tracking` | A lookup: `query`, `alias_coverage` (`complete` or `incomplete`) and, per comparison, `role`, `comparison_id`, `status`, `binding`, `clearance_claim`, the matching `advisories` (each with `matched_by`: `id`, `alias` or `library`), `libraries`, `units` and the `rows` of matched `new` advisories |

`complete` is true when both sides' run evidence is complete and no actionable `limits` code
applies. The sides' informational codes (`single_detector`, `response_not_captured:<source>`,
`scope_not_audited:<scope>`) are listed but leave it complete; `side_evidence_unavailable:<side>`,
`units_cap`, `section_cut:<name>` and every other code make it false.

| Comparison key | Meaning |
| --- | --- |
| `role`, `comparison_id`, `status`, `status_reasons`, `binding` | Copied from the comparator |
| `sides` | `before` and `after`: `side_id`, `target_revision`, `baseline_revision`, `lineage_present`, `generated_at`, `feed_fixture`, `locks[]`, `receipts[]` (one per project and pass scope, never merged), `scopes` and `excluded_locks` from the run evidence, `sources_by_state`, `open_qualifications` (run-evidence disagreement IDs whose reason is `range_*`) and `evidence_reason` |
| `graph_delta[]` | Per project, `advisory_units` (`basis` `lineage`, `precision` `copy` or `record`: `added`, `replaced`, `removed`, `unchanged`, `moved`, `changed`, `ambiguous`) and `whole_lock` (`basis` `placement`: `added`, `removed`, `replaced`, `unchanged`, `moved`, `parent_changed`); each category a `count` with up to eight `examples`, or a null table with its reason |
| `movement_counts`, `movement_counts_unit` | The comparator's movement tallies, per `package_name` |
| `associations` | Transitions `cleared`, `remaining`, `new` and `inconclusive`, `whole` and `selected` (null with `selected_reason` when descriptive) |
| `basis_counts` | Clears by `+frozen_source`, `+common_predicate`, `+before_predicate`, `route_removed` and `record_removed` |
| `units[]` | Per baseline-affected unit: `before_unit`, `after_units`, `match_basis`, `unit_result`, `advisories[]` (`id`, `key`, `aliases`, `outcome`, `basis`, `row_id`, `successor_only`) and `runtime_floor` (`candidate_engines`, `declared_runtime`, `observed_runtime`, `compatibility` `not_inferred`) or `runtime_floor_reason`; `units_omitted` past 5,000 and `units_cut` |
| `inconclusive[]`, `inconclusive_rows_total` | Rows by mapped reason: `count`, `non_additive`, `row_ids` (up to 50), `evidence_needed` and `next_step` |
| `source_disagreement` | For identical locks: `rows[]` with `same_lock_claims_differ`, `sources_differ`, `recovery` (`replay_on_frozen_snapshot` naming the frozen side, or `preserve_both_observations`) and `linked_disagreements` |
| `clearance_claim` | `value` (`complete_for_scope`, `partial`, `none` or `no_baseline_association`), `scope`, `reasons` and `statement` |
| `evidence_needs` | The after side's run-evidence needs |
| `tracking` | `advisories[]`, `libraries[]`, `advisories_cut`, `libraries_cut` and `aliases_enriched` per side |

Each `tracking.advisories[]` entry has `project`, `key` (the comparator's advisory key, never
parsed), `ecosystem`, `package`, `ids` (both sides' tool IDs), `aliases` (display and lookup
only), `band_before`, `band_after`, `scope_before`, `scope_after`, `units_before`,
`units_after`, `units_unknown_before` and `units_unknown_after` (`units_basis` `row_units`),
`outcomes` (row counts by outcome, `outcomes_basis` `comparator_rows`), `rows_total`,
`basis_counts`, `status` (`new`, `partially_remediated`, `open`, `unverified` or `remediated`),
`strength` (`frozen_source`, `two_sided_predicate`, `removal` or `live_feed_range`; null without
a clear), `reasons`, `row_ids` (up to 50) and `row_ids_omitted`. Each `tracking.libraries[]`
entry has `project`, `ecosystem`, `package`, `versions_before`, `versions_after`, the four unit
counts, `advisories[]` (`key`, `status`, `strength`), `status` and `strength`.

The object and a lookup are capped at 4 MiB each. Example keys and row-ID lists are cut first,
then `source_disagreement.rows`, `units` and tracking entries, each counted; tallies, deltas and
claims are never cut, and a lookup reads the uncut tracking.

## Usage evidence

`run` scans the files of each npm, pnpm and Yarn project with affected copies (`--usage-scan=auto`,
the default) and captures the result as `raw/projects/<n>/usage.json`, referenced by the
project's `usage_evidence` entry in `raw/run.json` and described by
[`zazzles.audit.usage.v1.schema.json`](../schema/zazzles.audit.usage.v1.schema.json). It holds
`schema`, `confidence` (always `hint`), `complete`, `limit` (`file_limit`, `byte_limit`,
`file_size`, `unreadable` or `symlink`, only when incomplete), `files` (text files read), `skipped`,
`categories` (the reference categories evaluated: `import`, `loader`, `bin`, `argument`,
`path`, `config-key`, `mention`) and `dependencies`, keyed by the name of each declared direct
dependency that starts an affected copy's path. Each entry has a `status` (`referenced`,
`not-found` or `inconclusive`), `surfaces` for a referenced one (keyed by `code`, `scripts`,
`ci`, `config`, `markup`, `other`, each with `count` matched lines, `files` distinct files, up
to three `where` locations as `path:line` in path order, and the matched `categories`),
`guards` for an inconclusive one, and `mentions` (up to three `path:line` locations) with the
guard `mention_only`, and, for a dependency declared in a manifest below the project root,
`members`: for each declaring manifest directory (repository-relative, `.` for the repository
root) the `where` samples of each surface in that manifest's order, written only where that
order differs from `where`. A dependency record shows the samples of its own manifest's
directory; `count` and `files` stay project-wide. Guard codes: `scan_incomplete`, `mention_only`, `bin_unknown`,
`dynamic_load`, `peer_provider`, `convention_loaded`, `types_package`, `has_install_script`,
`workspace_sibling`, `opaque_declaration`, `category_unscanned`. No file content is stored.
`ingest --raw` restores the file, so the digest replays without the target; a stored
`not-found` from an incomplete scan, with fewer than seven categories or with guards is read as
`inconclusive` with `scan_incomplete` or `category_unscanned`; `ingest` of
supplied tool files and `--usage-scan=off` write none, and every record then says
`not-assessed`.

A dependency record's `usage` copies the status, adds `confidence: hint`, and keeps up to three
`where` locations for the first surface in the `Used` order and up to one for each further surface;
`count` and `files` keep the totals. A `not-found` dependency is a `remove-unused` row with
`basis: usage`, no target, the remove command when its template is confirmed, `code_change`
`unlikely` with reason `removal`, and `fallback`, the action (`class`, `target`, `change`,
`commands`, `command_reason`) the class ladder gives without the removal rule; `fallback`
changes no count. An `inconclusive` dependency keeps its other class, with the note
`usage_inconclusive`, its `guards` and the flag `usage?`; a `referenced` one matched only on
`ci` or `scripts` carries the note `referenced_by_tooling_only`. A `not-found` one whose install script no saved
file records carries the note `install_script_unknown`. A removal clears an affected
copy when every one of its `paths` starts at a removed declaration, and no copy of a project
whose paths were cut by `route_limit`. A copy that a removed dependency's own upgrade would
have cleared, but that a kept declaration still reaches, stays open with the reason
`own_action_removed`.
