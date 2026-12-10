# Run closeout

## Result

| Question | Answer |
| --- | --- |
| Objective and success condition | `<as recorded when setting scope>` |
| Objective verdict | `met`, `partial` or `unmet` |
| Inventory coverage | `<records with a disposition>` of `<original records>`, `<open>` open |
| Verified work items | `<item IDs that met their acceptance criteria>` |
| Draft PRs | `<links by item, approved local branches, and pending delivery decisions>` |

State in one sentence why the verdict is what it is. A run whose approved items all passed and
whose objective is not met says so here.

| Surface | Start | Final | Coverage |
| --- | --- | --- | --- |
| Application dependencies, production | | | |
| Application dependencies, development | | | |
| Runtime lifecycle | | | |
| Service lifecycle | | | |
| Container image and operating system | | | |

Use `coverage unknown` for a surface the audit did not report.

## Evidence

Record the starting and final revisions and lockfile SHA-256, tool versions, the two native audit
commands and the enriched audit command with exit results and output locations, and the baseline
harness checksum with the checks repeated on the final head.

## Counts

| Measure and unit | Start | Final |
| --- | --- | --- |

Give each measure its unit: package and version records, installed paths, distinct advisories,
advisory occurrences, or native vulnerable package entries. Keep native and enriched severity in
separate rows.

## Dispositions

| Record | Scope | Worst severity | Disposition | Remaining paths and controlling parents | Evidence | Owner and next action |
| --- | --- | --- | --- | --- | --- | --- |

One row for every original record and every newly introduced finding. Use `fixed`,
`partially fixed`, `blocked with evidence`, `open`, `deferred by scope` or `newly introduced`.

## Held and superseded items

| Item | Prerequisites | Owner |
| --- | --- | --- |

List held items and superseded items with what superseded them. They are a delivery category, not
a finding disposition.

## Carry-forward

| Weakness | Location | Item and route that changed it | Evidence | For the code scan |
| --- | --- | --- | --- | --- |

Copy each item's **Incidental security effects** into `.zazzles/runs/<run-id>/carry-forward.md`.
The code scan verifies each entry on the combined candidate and excludes it when fixed. Write
`none` when no route changed application-level security behavior. Name the rows left for the code scan (`carry-forward.md`).

## Residual families

| Advisory family | Versions and paths still installed | Controlling parent | Candidates examined | Not examined | Owning item or missing decision |
| --- | --- | --- | --- | --- | --- |

## Time

| Phase or item | Start | End | Notes |
| --- | --- | --- | --- |

Record planning, investigation, baseline, each work item and closeout. Report time to first
draft, time per wave and time to verified clearance; agent runs per track; review findings per PR,
split into body-only and code or lockfile; superseded or reworked items with their cause; and the
hosted CI green rate per draft. Summarize
`templates/phase-timing.md` evidence here, including owner or environment waits and whether
the verified clearance milestone has been reached independently of the closeout date.

## Decisions and authority

List who decided each checkpoint, the delegation grant if any, and every plan change decision. List every
decision that starts `Later line not taken:` with its measured size.

## Framework feedback

| Round | Material plan review finding | Class |
| --- | --- | --- |
| `<n>` | `<the finding in one line>` | `<mechanical or judgment>` |

Or the line `No material plan review finding.`

## Review

Record the closeout review report, each finding's disposition and any disagreement sent to the
committer.
