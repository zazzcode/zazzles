# Parent group investigation

Write `.zazzles/runs/<run-id>/evidence/investigations/<group-id>/report.md`. Work only on copies inside that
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
cite the command, saved lockfile diff and changed paths. For a named Audit route, link its recorded
trials and metadata and preserve the search limits, including an unproven minimum. When a fallback
search claims a minimum, list the releases checked between the installed and selected versions.

Link the selected release's captured engines, peers, publication date and deprecation evidence.
Retrieve only missing metadata that the route needs. Name a retained artifact by a path in the run directory. Never
point at a session scratch path as if it were retained; record its digest and say it is not retained.

A report written by the planner sets Evidence to `previewed`, never `verified`; separate
confirmation is a named pending step in the plan.

## Recommendation

State the recommended mechanism, what it changes and clears, residual paths and owners,
collateral lockfile changes, change size and the parent-level operation to test. Link the exact
command and output receipt under Exact preview evidence in `guides/gate-evidence.md`. When nothing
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
