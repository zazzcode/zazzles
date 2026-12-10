# Audit digest detail

Load this file from `guides/audit-digest.md` only for the case it names. Field names are those of
the record schema `zazzles.audit.dependency/v1`, printed by `audit query schema dependency`.

## Runtime move

Before planning a runtime move, record what each runtime-selecting file says: version file,
`engines`, container base images, CI versions. The move is needed only as far as (a) a planned
target's `runtime` requirement (the record's `target.runtime`, `runtime_status: needs_recommended`)
is not met by the runtime the project actually runs, or (b) a selecting file is on an end-of-life
line. The phase changes only the declarations that are wrong, to the lowest supported line that
satisfies every planned target and that the project's other files already use where one does. When
only a declared floor (such as `engines`) is stale, it is raised to state what the project runs, and
nothing else moves. A wider move, to the audit's recommended line everywhere, is recorded under
decisions as not taken, with the reason. When the audit's `current` runtime differs from what the
selecting files say, record an Audit gap line.

## Predicted copy not moved

When a row's dry run shows its predicted copy not moved (the lockfile keeps a version every selector
still admits, or an override decides the version), add the lockfile refresh of the child as a
`derived by planner` step of that row's phase, prove it in the dry run and record an Audit gap line.
For `parent-led` this is the usual case when the digest's command runs and the child stays.

## Set members that do not move

A set row's count predicts the set applied at its position. Before the plan relies on it, ask
`audit query release <name> <target>` for each member; the dry run shows which members moved. A member
that does not move there (`range_excludes`, or the lockfile keeps it) is ledgered on its own line to
the phase whose row moves its parent, with an Audit gap line.

## Override members

Before applying an override to a child, check whether a lockfile refresh of the parent that holds the
child removes or moves the affected copy (`audit query why <child>`, then the parent's declaring
range, once earlier phases have moved the declaring packages). If the dry run shows it does, plan the
refresh, keep the override as the fallback and record an Audit gap line.

## A deprecated peer target

When the peer's admissible target is itself deprecated or on an unsupported line, apply the smallest
peer move that satisfies the range, and record the deprecation and the supported route not taken under
decisions, never silently. The rule that wins is the smallest move that satisfies the declared peer range, but only when no major is crossed or the posture is `frozen`; in a crossing under `living`, `guides/target-line.md` decides. When it wins, it wins even onto a deprecated release; a supported line outside that range is the route not taken, and the record says so when it would also remove an override. It is a refactor-size candidate only when it needs code or config edits.

## A left-open copy that changes identity

A left-open group whose route is `becomes_locked_copy` stops being listed once a phase moves it. Its
ledger line goes to the phase after which the per-phase dry-run audit no longer lists the group, so
every phase's open after equals the audit taken after it, and the line names the phase that clears
the successor copy.

## Joint moves

Members of a picked joint recommendation keep their own rows, classes, targets and commands. `action.with`
names the other members; `joint:#n` points from an earlier member to the last member in canonical
order and from that member to the first. Put all members in one phase, in row order. The copies only
the combination clears are in `joint_clears` of the last member (notes `joint_clears_counted_here` on
it and `joint_clears_counted_at_last` on the others) and in no member's `Alone`. The phase's `Open
after` is read at the last member, not before it. The companion names the pick as `plan.joint`; the digest already carries it as `action.with`, so
the planner never opens the companion for it.

## Holds and selectors

A left-open line whose reason is a hold names why the audit could not judge the copy on the combined
graph. Each is a re-check condition, not a route; no step exists, so the copies stay left open.

| Hold | Meaning and what the planner writes |
| --- | --- |
| `consolidated_graph_unknown` | The combined graph could not be built (unknown route, ambiguous provider). Left open; re-check after the phases that touch the controller, in the final audit |
| `consolidated_conflict` | Two picks move one location differently. Left open with the conflicting rows named; the planner does not choose between them |
| `consolidated_limit` | An evaluation allowance was spent. Left open; the re-check condition is a later audit with a larger allowance |
| `consolidated_identity_ambiguous` | A copy could not be told apart from another. Left open; list the locators from `audit query copy` |

A step with `remaining_selectors` never clears alone: another selector still excludes every clearing
release. Do not plan the step as clearing. Plan the row the digest gives and keep the copy left open
with the selectors as the re-check condition, or list the selector's own parent move as a refactor.

## Vendored copies

A copy inside another package's archive cannot move alone. A `residual-group` record (`group.by:
vendored-owner`, id `res:<dir>:vendored:<owner>`) names the owner and its route (`override` of the
owner, a `major` or `parent-led` move of the controller, `replace` or `none`). The controller's
record carries `vendored_owner_no_later_release` or `vendored_owner_kept`. Apply the route's
controller row if it has a command; the copies stay left open until the final audit shows them clear.
Reason `vendored_owner_update_unverified` (step `owner-upgrade`) and `vendored_owner_override_unverified`
(step `owner-override`) mean the audit did not read the new owner's archive (`--inspect-artifacts`
off): apply the move, read the new owner's packaged manifest as data in the dry run and record it as
`derived by planner`, and keep the copies left open with "audit with `--inspect-artifacts`" as the
re-check condition. Never write an override or refresh into a vendored copy.

## Projected alternatives and notes

`alternatives` list other targets: `within-line`, `minimum` and `full-coverage`, each with copies it
clears, copies it leaves and its worst band. The row's target is the default. Use another alternative
only when the row's own target is blocked, and record the choice under decisions; a lower `minimum`
is never taken for being lower. A
`projected_tree` note means the target's clearance rests on a projected dependency tree: the dry run
must confirm the installed versions. `introduces_affected` means the target brings an affected
version in: do not apply it without the alternative.

| Note | What the planner does |
| --- | --- |
| `partial_replace` | The class is `replace`, but a release clears some copies: apply what clears, the rest is left open |
| `usage_inconclusive` | Run the check the usage guard names before the row |
| `referenced_by_tooling_only` | Referenced only by scripts or CI: removal still needs the project's own tooling run |
| `no_within_line_candidate`, `no_within_line_evaluated` | No release inside the installed line clears: the row crosses a line, so `code-change` applies |
| `alternative_leaves_unknown` | An alternative's leftover is unknown: do not choose it |
| `residual_steps_dropped` | Some next steps were cut by size: `audit query residual` shows the rest |
| `projected_tree`, `introduces_affected` | See above |
| `joint_clears_counted_here`, `joint_clears_counted_at_last` | See joint moves |
| `vendored_owner_no_later_release`, `vendored_owner_kept` | See vendored copies |

## Release age

Run conditions print `release_age_policy`: the declared and effective minimum age in minutes and its
source. Record it in the plan's `## Run` section. The package manager reads a project's own setting
from the files its ecosystem file names (Release age), and the dry-run clone carries them, so no
install passes it on the command. When the project declares none and the audit applied its own floor,
check each target's publish time from the record against the floor, and add no flag. A fix that is too new is `upgrade-blocked` with `release_too_new` and its publish time: the
copy is left open with the date the release becomes eligible as its re-check condition. Never lower
the policy or add `minimumReleaseAgeExclude` to get a target through.

## Usage fallback

A `remove-unused` row's `fallback` holds the route the row would have had (`class`, `target`,
`change`, `commands`). It changes no count. Use it only when the planner's own search finds a
reference; then the row takes the fallback's class and phase, and `Clears` is no longer the digest's
number: recompute from the record and say so under decisions.
