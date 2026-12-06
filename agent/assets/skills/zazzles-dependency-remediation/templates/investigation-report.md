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

## Recommendation

State the recommended mechanism, what it changes and clears, residual paths and owners,
collateral lockfile changes, change size and the parent-level operation to test. Link the exact
command and output receipt under Exact preview evidence in `templates/plan-phase.md`. When nothing
clears, say whether the evidence shows that no clearing release exists or that the search is
incomplete, and name the smallest next step.

## Limits

Record metadata that could not be read, previews that could not run and compatibility questions
left for the specification.
