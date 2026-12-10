# Read the audit digest

Every planning session reads this guide. The audit has already done the path walking, target
research and routing; the planner turns its rows into phases and re-derives none of it. Without a
`digest.md` in the bundle, use the fallback in `process/02-triage.md`.

## Open the bundle

1. Run `audit query validate --bundle <folder>`. Exit 3 means a file is invalid: stop and report the
   line it names.
2. Read `digest.md` whole. Its Verdict gives the totals and the decision set; Run conditions say what
   limits trust (skipped sources, partial copies, usage scan, release age, runtime).
3. Open `dependencies.jsonl` records only for the decision set (`audit query deps --decision --bundle <folder>`) and for a
   row a phase needs, one at a time with `audit query dep <ID> --bundle <folder>`; it prints the record
   line followed by one line per copy and a trailer line; read the first line as the record. Use `copy`, `why`,
   `residual` and `release` for a single question. Never load `findings.json`, `remediation.json` or
   `raw/` whole. Every other row is complete in `digest.md`.
4. A fact the digest lacks is derived by the narrowest check that gives it and recorded as
   `derived by planner` with its evidence file. A target that looks wrong stays as the digest says;
   record an Audit gap (the row, what is wrong, what was checked). Fix nothing silently.

## Count and order

The unit is the affected copy. The table is in apply order: `Clears` and `Open` hold only in that
order; `Alone` holds in any order; `Leaves` is what stays open after every row. A `Clears` of `in #n`
means set row `n` clears the copies. Predict each phase from these columns and the dry run.

A row whose `Clears` is `0` (a number, not `in #n`) is `not applied: cleared by row n` (0 copies, no
phase) only when the dry-run audit after row n's phase shows its copies gone; otherwise the row is
applied in its place. A set row's count is a prediction: see Set members that do not move.

## Commands

Take a command from the row's entry under `### Commands and notes` and copy it exactly. These
`command_reason` values explain a missing command:

| Value | What the planner does |
| --- | --- |
| `template_unverified` | The command shape is not confirmed for this tool version: take the command for the same change from `ecosystems/npm.md` or `ecosystems/pnpm.md` (lockfile refresh of named packages, direct bump, workspace-member bump, override, removal), fill in the row's packages, target and member, and let the dry run prove it |
| `template_not_implemented` | Same, from the ecosystem file |
| `no_command_for_class` | No command exists for the class (runtime or `none`); edit the declaring file or leave open |
| `opaque_declaration` | A git, url or path declaration: edit the manifest by hand, record the edit with before and after text |
| `command_conflicts_earlier_row` | An earlier row moves the same copy: use the earlier row's command and the set row's lockfile step, keep the later row as the check |

A row that says `No package-manager command` and `Its copies are cleared by row n` has no command:
its phase is the row that clears it.

## Action classes

| Class | What the planner does |
| --- | --- |
| `runtime-prerequisite` | Phase 01 when present, as far as Runtime move in the detail file says, one edit per declaration with before and after text. Rows carrying `needs:#n` depend on it. Check `runtime.impact` in the record |
| `remove-unused` | A removal phase, before every upgrade. Search the whole repository, including scripts, CI and config, for the name and save the result; clean means apply, a hit means use the record's `fallback` route and record the decision. No question to a person |
| `refresh-in-range` | The refresh set row `set:<dir>:refresh`: the members that can move at the set's position are one phase and one command; member rows say `in #n`. Check that the lockfile diff touches only the named packages |
| `bump` | A direct move inside the installed line. Bumps with the same checks may share a phase when each can be undone alone |
| `major` | A direct move across a breaking line. With `code-change` the row gets its own phase and the refactor rule of `process/03-plan.md`; without it, treat as a bump. Cheapest route first (below), then `guides/target-line.md` |
| `parent-led` | Move the declared parent so the child clears. After the command, check the child's installed version with `audit query why` data or the lockfile; a child that stays is Predicted copy not moved in the detail file |
| `override` | The override set pins children past their parents' ranges. Decide it by the override rule of `process/03-plan.md` and apply it after parent-led rows |
| `replace` | No release clears the copy. Try the cheapest route first (below). Read only the Planning card of `playbooks/no-upgrade-replacement.md`; the refactor rule applies |
| `none` | Nothing clears the copy. It is a left-open line |

## Flags

| Flag | What the planner does |
| --- | --- |
| `code-change` | A breaking boundary is crossed and the dependency is referenced. List the files from `Used` and the record's `usage`; enumerate every edit with before and after text, or list the refactor under owner input |
| `deprecated-target` | The target release is deprecated. Record an Audit gap and do not apply the row |
| `deprecated-installed` | The installed release is deprecated. Say so in the phase goal; it does not change the row |
| `step` | The row's action came from a next step. Treat it like any row of its class, and look at the record's `basis` |
| `joint:#n`, `needs:#n` | `needs:#n` makes the row depend on the phase of row `n`. `joint:#n` links members of one combined move: see the detail file |
| `peers` | The target leaves a peer unmet. Check the record's `compatibility` list and plan the peer move in the same phase, or list it as a refactor (deprecated peer target: see Detail file) |
| `opaque` | The declaration is a git, url or path source; see `opaque_declaration` |
| `usage?` | The usage scan was inconclusive; read the guards in the record and run the check the guard names before any removal |
| `exploited` | A known-exploited advisory: the copies are cleared or have a named route, never left open |

## Cheapest route first

When a `major` or `replace` row's record has `own_copy_affected: false`, every copy it clears is
below the declared dependency. Before planning the breaking move, ask for each cleared copy:
`audit query copy <ref>` (are all `dependents` ranges unpinned, and do they admit a version outside
the advisory's `affected` range?) and `audit query release <name> <version>` (does an in-range refresh
report `clears`?). The audit does not verify such a refresh when it already holds an evidenced
breaking route, so the digest can show a major where a refresh of the transitive package suffices.
If both answers are yes, plan the lockfile refresh of that package as the route, in the refresh
phase. Prove it in the dry run: the installed version after the command is outside every affected
range, and the dry-run audit shows the copy cleared. Ledger the row to that phase, record it under
decisions as `derived by planner` and as an Audit gap line, and keep the breaking move only as the
stated fallback in `## If a step fails` or the left-open route. If the dry run does not clear the
copy, plan the row as the digest says. The same question applies to an override
set's children (see Override members).

## Left open

Every line under `## Left open` is a left-open line of the plan with its copies, worst band, reason
code and route or re-check condition. Critical, high and exploited copies need a route that a phase
applies; a moderate or low copy may stay with the evidence that it is not reached. Take reached or
not from the `usage` of the controlling rows, never from a guess. A `none` route is not
the end. In order: (a) check whether a row of this plan moves the destination copy (for
`becomes_locked_copy`, the locked copy the changed release reuses: `audit query copy`, then look for
it in the refresh, parent or override set); if so the dry-run audit decides, and when it shows the
copy cleared the ledger gives the line to that phase with an Audit gap line; (b) else read the
controlling record's `alternatives` (for example a `full-coverage` target) and plan that route: by
the refactor rule a small refactor phase or a sized question under owner input; (c) else an override
of the copy itself, if `audit query release` shows a release outside the affected range, applied as
a reviewed override; (d) only then left open, and a critical or high copy left open is stated in the
Summary's Left open with what was tried. A left-open line's reason is its re-check condition.

## Usage hint

`Used` is a hint about references, not reachability. `referenced` lists files; `no` means none was
found and makes a `remove-unused` row; `?` means inconclusive. An incomplete scan reports no `no`.

## Detail file

Read `guides/audit-digest-detail.md` when the digest has a `runtime-prerequisite` row, a row carries
`joint:#n`, a left-open line names a hold, a vendored owner or `remaining_selectors`, a record has
`alternatives` or a note, a set member or an override child may not move, a peer target is deprecated, a left-open group becomes a locked copy, the run conditions show a release-age wait (`release_age_policy`,
`release_too_new`), or a row's dry run shows its predicted copy not moved.
