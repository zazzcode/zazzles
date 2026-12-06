# Parent group investigation

Write `.zazzles/runs/<run-id>/investigations/<group-id>/report.md`. Work only on copies inside that
directory, with install scripts disabled. Leave the target tree unchanged.

## Group

| Group | Controlling package | Declared in | Declaring range | Installed | Scope |
| --- | --- | --- | --- | --- | --- |

## Installed paths

| Finding | Path | Version | Immediate parent and its range | Bundle owner | State |
| --- | --- | --- | --- | --- | --- |

List every installed copy of each vulnerable package in the group, including copies that are
already clear and copies owned by another group.

## Candidates

| Package and version | Evidence examined | Result | Reason |
| --- | --- | --- | --- |

Use `clears`, `rejected` or `not examined` as the result. For a pin or range, cite the published
manifest of that release. For a bundle, cite the published artifact's contents. For a preview,
cite the command, the saved lockfile diff and the paths it changed. List releases between the
installed version and the selected one, so the selected one is shown to be the first that clears.

Save registry metadata for each exact selected version, not only its neighbors: engines, peers,
publish date and deprecation status. Name a retained artifact by a path in the run directory. Never
point at a session scratch path as if it were retained; record its digest and say it is not retained.

A report written by the planner sets Evidence to `previewed`, never `verified`; separate
confirmation is a named pending step in the plan.

## Recommendation

State the mechanism, the exact change and command, the paths it clears, the paths predicted to
remain with their owners, collateral lockfile changes seen in the preview, the size of the change
to the controlling package, and the parent-level operation that should be tested. When nothing
clears, say whether the evidence shows that no clearing release exists or that the search is
incomplete, and name the smallest next step.

## Limits

Record metadata that could not be read, previews that could not run and compatibility questions
left for the specification.

## Path report for a teaching-scenario retirement

The path list that `playbooks/teaching-scenario-retirement.md` calls for lives here. Record every
search term. Terms include statements that carry no version or ID: generic pin and policy wording
(pinned, pins, deliberately, by design, must stay, never upgrade, "exits nonzero is correct") and
the repository's own phrasing, found by reading its rule and security documents. A statement that
the list is complete is backed by a second, generic search whose unassigned hits are zero or each
marked not-a-statement. When an item introduces a new value into a repository vocabulary (a
status, an enum or a label), the files that define, validate or display that vocabulary go on the
item's path list. A dated historical note that mentions a pin is `verify-no-change (historical)`.
